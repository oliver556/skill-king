package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/oliver556/skill-king/internal/domain"
)

var (
	ErrPlanNotFound       = errors.New("plan not found")
	ErrPlanAlreadyExists  = errors.New("plan already exists")
	ErrPlanStatusMismatch = errors.New("plan status mismatch")
)

var planUpdateMu sync.Mutex

type PlanStore struct {
	planDir string
}

func NewPlanStore(planDir string) *PlanStore {
	return &PlanStore{planDir: planDir}
}

func (s *PlanStore) Save(plan domain.Plan) error {
	path, err := s.planPath(plan.ID)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("encode plan %q: %w", plan.ID, err)
	}
	if err := os.MkdirAll(s.planDir, 0o755); err != nil {
		return fmt.Errorf("create plan directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%w: %s", ErrPlanAlreadyExists, plan.ID)
	}
	if err != nil {
		return fmt.Errorf("create plan %q: %w", plan.ID, err)
	}
	keep := false
	defer func() {
		_ = file.Close()
		if !keep {
			_ = os.Remove(path)
		}
	}()

	if _, err := file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write plan %q: %w", plan.ID, err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync plan %q: %w", plan.ID, err)
	}
	if err := file.Chmod(0o644); err != nil {
		return fmt.Errorf("chmod plan %q: %w", plan.ID, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close plan %q: %w", plan.ID, err)
	}
	keep = true
	return nil
}

func (s *PlanStore) Load(id string) (domain.Plan, error) {
	path, err := s.planPath(id)
	if err != nil {
		return domain.Plan{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.Plan{}, fmt.Errorf("%w: %s", ErrPlanNotFound, id)
	}
	if err != nil {
		return domain.Plan{}, fmt.Errorf("read plan %q: %w", id, err)
	}

	var plan domain.Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return domain.Plan{}, fmt.Errorf("decode plan %q: %w", id, err)
	}
	return plan, nil
}

func (s *PlanStore) Update(plan domain.Plan, expectedStatus domain.PlanStatus) error {
	path, err := s.planPath(plan.ID)
	if err != nil {
		return err
	}

	planUpdateMu.Lock()
	defer planUpdateMu.Unlock()

	current, err := s.Load(plan.ID)
	if err != nil {
		return err
	}
	if current.ID != plan.ID {
		return fmt.Errorf("stored plan ID %q does not match update ID %q", current.ID, plan.ID)
	}
	if current.Status != expectedStatus {
		return fmt.Errorf(
			"%w: plan %q has status %q, expected %q",
			ErrPlanStatusMismatch,
			plan.ID,
			current.Status,
			expectedStatus,
		)
	}

	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("encode plan %q: %w", plan.ID, err)
	}
	if err := AtomicWriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("update plan %q: %w", plan.ID, err)
	}
	return nil
}

func (s *PlanStore) planPath(id string) (string, error) {
	isEmptyOrDot := id == "" || id == "." || id == ".."
	hasPathSyntax := filepath.IsAbs(id) || strings.ContainsAny(id, `/\`)
	hasNUL := strings.ContainsRune(id, 0)
	if isEmptyOrDot || hasPathSyntax || hasNUL {
		return "", fmt.Errorf("invalid plan ID %q", id)
	}
	return filepath.Join(s.planDir, id+".json"), nil
}
