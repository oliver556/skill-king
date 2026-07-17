package skills

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oliver556/skill-king/internal/domain"
	modernsqlite "modernc.org/sqlite"
)

const (
	maxCCSwitchSettingsSize int64 = 1 << 20
	maxCCSwitchDatabaseSize int64 = 64 << 20
	ccSwitchQueryTimeout          = 2 * time.Second
)

type ccSwitchProvenanceAdapter struct {
	homeDir string
}

type ccSwitchSettings struct {
	SkillStorageLocation string `json:"skillStorageLocation"`
}

type ccSwitchSkillRow struct {
	owner      sql.NullString
	repository sql.NullString
	revision   sql.NullString
	readmeURL  sql.NullString
}

type ccSwitchReadonlySnapshot struct {
	database *sql.DB
	tempDir  string
}

type sqliteBackuper interface {
	NewBackup(string) (*modernsqlite.Backup, error)
}

func newCCSwitchProvenanceAdapter(homeDir string) *ccSwitchProvenanceAdapter {
	return &ccSwitchProvenanceAdapter{homeDir: homeDir}
}

func (adapter *ccSwitchProvenanceAdapter) Resolve(
	root string,
	_ ParsedSkill,
) (domain.SkillProvenance, bool, []domain.SkillDiagnostic) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return domain.SkillProvenance{}, false, nil
	}
	realRoot, err = filepath.Abs(realRoot)
	if err != nil {
		return domain.SkillProvenance{}, false, nil
	}

	ccSwitchRoot := filepath.Join(adapter.homeDir, ".cc-switch")
	storageRoots, settingsDiagnostics := ccSwitchStorageRoots(adapter.homeDir, ccSwitchRoot)
	directory, matched := ccSwitchRelativeDirectory(storageRoots, realRoot)
	if !matched {
		return domain.SkillProvenance{}, false, nil
	}
	if len(settingsDiagnostics) > 0 {
		return domain.SkillProvenance{}, false, settingsDiagnostics
	}

	databasePath := filepath.Join(ccSwitchRoot, "cc-switch.db")
	snapshot, err := openCCSwitchReadonlySnapshot(databasePath, ccSwitchRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.SkillProvenance{}, false, nil
		}
		return domain.SkillProvenance{}, false, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			databasePath,
			err,
		)}
	}

	ctx, cancel := context.WithTimeout(context.Background(), ccSwitchQueryTimeout)
	candidates, diagnostics := queryCCSwitchProvenance(ctx, snapshot.database, databasePath, directory)
	cancel()
	if err := snapshot.Close(); err != nil {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_unreadable",
			databasePath,
			err,
		))
	}
	if len(diagnostics) > 0 {
		return domain.SkillProvenance{}, false, diagnostics
	}
	return combineAdapterEvidence(realRoot, candidates, diagnostics)
}

func ccSwitchStorageRoots(homeDir, ccSwitchRoot string) ([]string, []domain.SkillDiagnostic) {
	defaultRoot := filepath.Join(ccSwitchRoot, "skills")
	roots := []string{defaultRoot}
	settingsPath := filepath.Join(ccSwitchRoot, "settings.json")
	raw, err := readBoundedRegularFile(settingsPath, maxCCSwitchSettingsSize, ccSwitchRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return roots, nil
		}
		return roots, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			settingsPath,
			err,
		)}
	}

	var settings ccSwitchSettings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return roots, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			settingsPath,
			err,
		)}
	}
	configuredRoot, ok := ccSwitchConfiguredStorageRoot(homeDir, ccSwitchRoot, settings.SkillStorageLocation)
	if !ok {
		return roots, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			settingsPath,
			fmt.Errorf("CC Switch skillStorageLocation is invalid"),
		)}
	}
	if configuredRoot != defaultRoot {
		roots = append(roots, configuredRoot)
	}
	return roots, nil
}

func ccSwitchConfiguredStorageRoot(homeDir, ccSwitchRoot, location string) (string, bool) {
	location = strings.TrimSpace(location)
	switch strings.ToLower(location) {
	case "", "cc_switch":
		return filepath.Join(ccSwitchRoot, "skills"), true
	case "claude":
		return filepath.Join(homeDir, ".claude", "skills"), true
	}
	if !filepath.IsAbs(location) {
		return "", false
	}
	return filepath.Clean(location), true
}

func ccSwitchRelativeDirectory(storageRoots []string, realSkillRoot string) (string, bool) {
	for _, storageRoot := range storageRoots {
		realStorageRoot, err := filepath.EvalSymlinks(storageRoot)
		if err != nil {
			continue
		}
		relativePath, err := filepath.Rel(realStorageRoot, realSkillRoot)
		if err != nil || relativePath == "." || relativePath == ".." ||
			strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
			continue
		}
		return filepath.ToSlash(relativePath), true
	}
	return "", false
}

func openCCSwitchReadonlySnapshot(
	databasePath string,
	boundary string,
) (*ccSwitchReadonlySnapshot, error) {
	expectedInfo, err := validateCCSwitchDatabasePath(databasePath, boundary)
	if err != nil {
		return nil, err
	}
	sourceDatabase, err := openSQLiteReadonlyDatabase(databasePath)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), ccSwitchQueryTimeout)
	sourceConnection, err := sourceDatabase.Conn(ctx)
	cancel()
	if err != nil {
		_ = sourceDatabase.Close()
		return nil, err
	}
	closeSource := func() error {
		return errors.Join(sourceConnection.Close(), sourceDatabase.Close())
	}
	if err := validateCCSwitchDatabasePathIdentity(databasePath, boundary, expectedInfo); err != nil {
		return nil, errors.Join(err, closeSource())
	}
	ctx, cancel = context.WithTimeout(context.Background(), ccSwitchQueryTimeout)
	logicalSize, err := ccSwitchDatabaseLogicalSize(ctx, sourceConnection)
	cancel()
	if err != nil {
		return nil, errors.Join(err, closeSource())
	}
	if logicalSize > maxCCSwitchDatabaseSize {
		return nil, errors.Join(
			fmt.Errorf("database snapshot exceeds %d byte size limit", maxCCSwitchDatabaseSize),
			closeSource(),
		)
	}

	tempDir, err := os.MkdirTemp("", "skill-king cc-switch snapshot-")
	if err != nil {
		return nil, errors.Join(err, closeSource())
	}
	cleanup := func() error {
		return os.RemoveAll(tempDir)
	}
	snapshotPath := filepath.Join(tempDir, "cc-switch snapshot.db")
	snapshotURL := url.URL{Scheme: "file", Path: snapshotPath}
	if err := sourceConnection.Raw(func(driverConnection any) error {
		backuper, ok := driverConnection.(sqliteBackuper)
		if !ok {
			return fmt.Errorf("SQLite connection does not support online backup")
		}
		backup, err := backuper.NewBackup(snapshotURL.String())
		if err != nil {
			return err
		}
		for more := true; more; {
			more, err = backup.Step(-1)
			if err != nil {
				return errors.Join(err, backup.Finish())
			}
		}
		return backup.Finish()
	}); err != nil {
		return nil, errors.Join(err, closeSource(), cleanup())
	}
	if err := closeSource(); err != nil {
		return nil, errors.Join(err, cleanup())
	}
	snapshotInfo, err := os.Stat(snapshotPath)
	if err != nil {
		return nil, errors.Join(err, cleanup())
	}
	if snapshotInfo.Size() > maxCCSwitchDatabaseSize {
		return nil, errors.Join(
			fmt.Errorf("database snapshot exceeds %d byte size limit", maxCCSwitchDatabaseSize),
			cleanup(),
		)
	}
	if err := os.Chmod(snapshotPath, 0o400); err != nil {
		return nil, errors.Join(err, cleanup())
	}
	snapshotDatabase, err := openSQLiteImmutableDatabase(snapshotPath)
	if err != nil {
		return nil, errors.Join(err, cleanup())
	}
	return &ccSwitchReadonlySnapshot{database: snapshotDatabase, tempDir: tempDir}, nil
}

func openSQLiteReadonlyDatabase(path string) (*sql.DB, error) {
	return openSQLiteDatabase(path, false)
}

func openSQLiteImmutableDatabase(path string) (*sql.DB, error) {
	return openSQLiteDatabase(path, true)
}

func openSQLiteDatabase(path string, immutable bool) (*sql.DB, error) {
	databaseURL := url.URL{Scheme: "file", Path: path}
	query := databaseURL.Query()
	if immutable {
		query.Set("immutable", "1")
	}
	query.Set("mode", "ro")
	databaseURL.RawQuery = query.Encode()
	database, err := sql.Open("sqlite", databaseURL.String())
	if err != nil {
		return nil, err
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), ccSwitchQueryTimeout)
	defer cancel()
	if err := database.PingContext(ctx); err != nil {
		_ = database.Close()
		return nil, err
	}
	return database, nil
}

func ccSwitchDatabaseLogicalSize(ctx context.Context, connection *sql.Conn) (int64, error) {
	var pageCount int64
	if err := connection.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pageCount); err != nil {
		return 0, err
	}
	var pageSize int64
	if err := connection.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize); err != nil {
		return 0, err
	}
	if pageCount < 0 || pageSize <= 0 || pageCount > maxCCSwitchDatabaseSize/pageSize {
		return maxCCSwitchDatabaseSize + 1, nil
	}
	return pageCount * pageSize, nil
}

func validateCCSwitchDatabasePath(databasePath, boundary string) (os.FileInfo, error) {
	canonicalBoundary, err := canonicalizeRegularFileBoundary(boundary)
	if err != nil {
		return nil, err
	}
	pathInfo, err := os.Lstat(databasePath)
	if err != nil {
		return nil, err
	}
	if !pathInfo.Mode().IsRegular() {
		return nil, fmt.Errorf("CC Switch database must be a regular file")
	}
	if pathInfo.Size() > maxCCSwitchDatabaseSize {
		return nil, fmt.Errorf("database exceeds %d byte size limit", maxCCSwitchDatabaseSize)
	}
	realPath, err := filepath.EvalSymlinks(databasePath)
	if err != nil {
		return nil, err
	}
	if !pathWithinRoot(canonicalBoundary, realPath) {
		return nil, fmt.Errorf("CC Switch database resolves outside allowed boundary")
	}
	targetInfo, err := os.Stat(realPath)
	if err != nil {
		return nil, err
	}
	if err := validateSameFileIdentity(pathInfo, targetInfo); err != nil {
		return nil, err
	}
	return targetInfo, nil
}

func validateCCSwitchDatabasePathIdentity(
	databasePath string,
	boundary string,
	expectedInfo os.FileInfo,
) error {
	currentInfo, err := validateCCSwitchDatabasePath(databasePath, boundary)
	if err != nil {
		return err
	}
	return validateSameFileIdentity(expectedInfo, currentInfo)
}

func (snapshot *ccSwitchReadonlySnapshot) Close() error {
	if snapshot == nil {
		return nil
	}
	if snapshot.database == nil {
		return os.RemoveAll(snapshot.tempDir)
	}
	err := errors.Join(snapshot.database.Close(), os.RemoveAll(snapshot.tempDir))
	snapshot.database = nil
	snapshot.tempDir = ""
	return err
}

func queryCCSwitchProvenance(
	ctx context.Context,
	database *sql.DB,
	evidencePath string,
	directory string,
) ([]domain.SkillProvenance, []domain.SkillDiagnostic) {

	rows, err := database.QueryContext(ctx, `
SELECT repo_owner, repo_name, repo_branch, readme_url
FROM skills
WHERE directory = ?
ORDER BY id
LIMIT 2`, directory)
	if err != nil {
		return nil, []domain.SkillDiagnostic{provenanceDiagnostic(
			"source_evidence_unreadable",
			evidencePath,
			err,
		)}
	}

	var matchedRows []ccSwitchSkillRow
	var diagnostics []domain.SkillDiagnostic
	for rows.Next() {
		var row ccSwitchSkillRow
		if err := rows.Scan(&row.owner, &row.repository, &row.revision, &row.readmeURL); err != nil {
			diagnostics = append(diagnostics, provenanceDiagnostic(
				"source_evidence_unreadable",
				evidencePath,
				err,
			))
			continue
		}
		matchedRows = append(matchedRows, row)
	}
	if err := rows.Err(); err != nil {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_unreadable",
			evidencePath,
			err,
		))
	}
	if err := rows.Close(); err != nil {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_unreadable",
			evidencePath,
			err,
		))
	}

	var candidates []domain.SkillProvenance
	for _, row := range matchedRows {
		candidate, diagnostic := ccSwitchRowProvenance(row, evidencePath)
		if diagnostic != nil {
			diagnostics = append(diagnostics, *diagnostic)
			continue
		}
		candidates = append(candidates, candidate)
	}
	if len(matchedRows) > 1 {
		diagnostics = append(diagnostics, provenanceDiagnostic(
			"source_evidence_conflict",
			evidencePath,
			fmt.Errorf("CC Switch contains multiple skills rows for directory %q", directory),
		))
		return nil, diagnostics
	}
	if len(diagnostics) > 0 {
		return nil, diagnostics
	}
	return candidates, diagnostics
}

func ccSwitchRowProvenance(
	row ccSwitchSkillRow,
	databasePath string,
) (domain.SkillProvenance, *domain.SkillDiagnostic) {
	reference := "https://github.com/" + strings.TrimSpace(row.owner.String) + "/" +
		strings.TrimSpace(row.repository.String)
	candidate, ok := provenanceFromGitHubReference(
		reference,
		domain.ProvenanceKindGitHub,
		domain.SourceEvidenceManagerMetadata,
	)
	if !row.owner.Valid || !row.repository.Valid || !ok {
		diagnostic := provenanceDiagnostic(
			"source_evidence_unreadable",
			databasePath,
			fmt.Errorf("CC Switch repository metadata is invalid"),
		)
		return domain.SkillProvenance{}, &diagnostic
	}
	candidate.Revision = strings.TrimSpace(row.revision.String)

	if row.readmeURL.Valid && strings.TrimSpace(row.readmeURL.String) != "" {
		sourcePath, code, err := ccSwitchReadmeSourcePath(row.readmeURL.String, candidate, candidate.Revision)
		if err != nil {
			diagnostic := provenanceDiagnostic(code, databasePath, err)
			return domain.SkillProvenance{}, &diagnostic
		}
		candidate.SourcePath = sourcePath
	}
	return candidate, nil
}

func ccSwitchReadmeSourcePath(
	readmeURL string,
	repository domain.SkillProvenance,
	revision string,
) (string, string, error) {
	parsed, err := url.Parse(strings.TrimSpace(readmeURL))
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") ||
		!strings.EqualFold(parsed.Hostname(), "github.com") || parsed.User != nil ||
		parsed.Port() != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", "source_evidence_unreadable", fmt.Errorf("CC Switch readme URL is invalid")
	}
	parts := splitRepositoryPath(parsed.Path)
	if len(parts) < 5 || !strings.EqualFold(parts[2], "blob") {
		return "", "source_evidence_unreadable", fmt.Errorf("CC Switch readme URL is not a GitHub blob URL")
	}
	readmeRepositoryID := "github:" + parts[0] + "/" + trimGitSuffix(parts[1])
	if !strings.EqualFold(readmeRepositoryID, repository.RepositoryID) {
		return "", "source_evidence_conflict", fmt.Errorf(
			"CC Switch repository metadata conflicts with readme URL repository",
		)
	}

	blobPath := strings.TrimPrefix(parsed.EscapedPath(), "/"+url.PathEscape(parts[0])+"/"+url.PathEscape(parts[1])+"/blob/")
	revisionPrefix := url.PathEscape(revision) + "/"
	if revision == "" || !strings.HasPrefix(blobPath, revisionPrefix) {
		return "", "source_evidence_conflict", fmt.Errorf(
			"CC Switch repository revision conflicts with readme URL revision",
		)
	}
	sourceFile := strings.TrimPrefix(blobPath, revisionPrefix)
	decodedSourceFile, err := url.PathUnescape(sourceFile)
	if err != nil || !strings.HasSuffix(decodedSourceFile, "/SKILL.md") {
		return "", "source_evidence_unreadable", fmt.Errorf("CC Switch readme URL does not identify SKILL.md")
	}
	sourcePath := strings.TrimSuffix(decodedSourceFile, "/SKILL.md")
	if sourcePath == "" || !validProvenanceSourcePath(sourcePath) {
		return "", "source_evidence_unreadable", fmt.Errorf("CC Switch readme URL contains an invalid source path")
	}
	return sourcePath, "", nil
}
