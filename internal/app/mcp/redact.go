// REQ-012: MCP 全链路脱敏引擎（Env / Args / URL / Headers / Diff）
package mcp

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const RedactedMask = "••••••••"

var (
	secretPlaceholderRe = regexp.MustCompile(`^\$\{secret:[A-Z][A-Z0-9_]{1,63}\}$`)
	sensitiveFlagRe     = regexp.MustCompile(`(?i)^--?[a-z0-9._-]*(token|key|secret|pass(?:word|wd)?|auth|credential|bearer|cookie|jwt|pat|private)[a-z0-9._-]*$`)
	shortSecretFlagSet  = map[string]bool{"-t": true, "-k": true, "-p": true}
	sensitiveAssignRe   = regexp.MustCompile(`(?i)^(--?[a-z0-9._-]*(?:token|key|secret|pass(?:word|wd)?|auth|credential|bearer|cookie|jwt|pat|private)[a-z0-9._-]*[=:]|[A-Z0-9_]*(?:TOKEN|KEY|SECRET|PASSWORD|PASSWD|AUTH|COOKIE|CREDENTIAL|BEARER)=)(.+)$`)
	bearerPrefixRe      = regexp.MustCompile(`(?i)^(bearer\s+)(.+)$`)
	highEntropyPrefixRe = regexp.MustCompile(`^(sk-|sk-ant-|ghp_|gho_|github_pat_|xoxb-|xoxp-|AIza|AKIA|eyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,})`)
	sensitiveHeaderRe   = regexp.MustCompile(`(?i)(authorization|api[-_]?key|token|secret|cookie|auth|pass)`)
	sensitiveQueryKeyRe = regexp.MustCompile(`(?i)(token|api[-_]?key|apikey|key|secret|auth|access[-_]?token|pass(?:word|wd)?|sig(?:nature)?|bearer|jwt)`)
	jsonSecretLineRe    = regexp.MustCompile(`(?i)("(?:[A-Za-z0-9._-]*(?:token|key|secret|pass(?:word|wd)?|auth|cookie|credential|bearer|authorization)[A-Za-z0-9._-]*)"\s*:\s*")([^"]+)(")`)
	tomlSecretLineRe    = regexp.MustCompile(`(?i)((?:^|[+\-\s])(?:[A-Za-z0-9._-]*(?:token|key|secret|pass(?:word|wd)?|auth|cookie|credential|bearer|authorization)[A-Za-z0-9._-]*)\s*=\s*")([^"]+)(")`)
	diffArgTokenRe      = regexp.MustCompile(`(?i)(--[a-z0-9._-]*(?:token|key|secret|pass(?:word|wd)?|auth|credential|bearer|cookie)[a-z0-9._-]*(?:\s+|=|"\s*,\s*"))([^"\s,]+)`)
)

func isSecretPlaceholder(v string) bool {
	return secretPlaceholderRe.MatchString(strings.TrimSpace(v))
}

func RedactEnv(env map[string]string) (map[string]string, int) {
	if len(env) == 0 {
		return nil, 0
	}
	masked := make(map[string]string, len(env))
	count := 0
	for k, v := range env {
		if isSecretPlaceholder(v) {
			masked[k] = v
		} else {
			masked[k] = RedactedMask
			count++
		}
	}
	return masked, count
}

func RedactHeaders(headers map[string]string) (map[string]string, int) {
	if len(headers) == 0 {
		return nil, 0
	}
	masked := make(map[string]string, len(headers))
	count := 0
	for k, v := range headers {
		if isSecretPlaceholder(v) {
			masked[k] = v
			continue
		}
		if sensitiveHeaderRe.MatchString(k) || highEntropyPrefixRe.MatchString(v) {
			if m := bearerPrefixRe.FindStringSubmatch(v); len(m) == 3 {
				masked[k] = m[1] + RedactedMask
			} else {
				masked[k] = RedactedMask
			}
			count++
			continue
		}
		masked[k] = v
	}
	return masked, count
}

func RedactArgs(args []string) ([]string, int) {
	if len(args) == 0 {
		return nil, 0
	}
	out := make([]string, len(args))
	copy(out, args)
	count := 0

	for i := 0; i < len(out); i++ {
		arg := out[i]
		if isSecretPlaceholder(arg) {
			continue
		}
		// 1) --flag=value / --flag:value / ENV_TOKEN=value
		if m := sensitiveAssignRe.FindStringSubmatch(arg); len(m) == 3 {
			val := m[2]
			if !isSecretPlaceholder(val) && val != RedactedMask {
				out[i] = m[1] + RedactedMask
				count++
			}
			continue
		}
		// 2) "Bearer <token>" single arg
		if m := bearerPrefixRe.FindStringSubmatch(arg); len(m) == 3 {
			if !isSecretPlaceholder(m[2]) && m[2] != RedactedMask {
				out[i] = m[1] + RedactedMask
				count++
			}
			continue
		}
		// 3) Two-arg sensitive flag: --server-token <val>, --api-key <val>, Bearer <val>
		lower := strings.ToLower(strings.TrimSpace(arg))
		if (sensitiveFlagRe.MatchString(arg) || shortSecretFlagSet[lower] || lower == "bearer") && i+1 < len(out) {
			next := out[i+1]
			if next != "" && !strings.HasPrefix(next, "-") && !isSecretPlaceholder(next) {
				if next != RedactedMask {
					out[i+1] = RedactedMask
					count++
				}
				i++
				continue
			}
		}
		// 4) Embedded URL inside arg
		if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
			if redactedURL, changed := RedactURL(arg); changed {
				out[i] = redactedURL
				count++
				continue
			}
		}
		// 5) High-entropy secret prefix fallback
		if highEntropyPrefixRe.MatchString(arg) {
			out[i] = RedactedMask
			count++
		}
	}
	return out, count
}

func RedactURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || isSecretPlaceholder(raw) {
		return raw, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return raw, false
	}
	changed := false
	if u.User != nil {
		if pw, hasPw := u.User.Password(); hasPw && pw != "" && !isSecretPlaceholder(pw) {
			u.User = url.UserPassword(u.User.Username(), RedactedMask)
			changed = true
		}
	}
	if u.RawQuery != "" {
		q := u.Query()
		keys := make([]string, 0, len(q))
		for k := range q {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			vals := q[k]
			for _, v := range vals {
				if sensitiveQueryKeyRe.MatchString(k) && v != "" && !isSecretPlaceholder(v) {
					parts = append(parts, url.QueryEscape(k)+"="+RedactedMask)
					changed = true
				} else {
					parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
				}
			}
		}
		if changed {
			u.RawQuery = strings.Join(parts, "&")
		}
	}
	if !changed {
		return raw, false
	}
	// Restore unescaped RedactedMask in userinfo/query for readability.
	out := strings.ReplaceAll(u.String(), url.UserPassword("x", RedactedMask).String()[2:], RedactedMask)
	return out, true
}

// RedactDiffText redacts sensitive values inside unified diff previews so no secret ever appears in plan diffs or logs.
func RedactDiffText(diff string) string {
	if diff == "" {
		return ""
	}
	lines := strings.Split(diff, "\n")
	inEnvSection := false
	prevWasSensitiveArgFlag := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimLeft(line, "+- "))
		if strings.HasPrefix(trimmed, "\"env\"") || strings.HasPrefix(trimmed, "\"environment\"") || strings.HasPrefix(trimmed, "\"headers\"") {
			inEnvSection = true
		} else if strings.HasPrefix(trimmed, "[mcp_servers.") && (strings.HasSuffix(trimmed, ".env]") || strings.HasSuffix(trimmed, ".http_headers]")) {
			inEnvSection = true
		} else if trimmed == "}" || trimmed == "}," || (strings.HasPrefix(trimmed, "[") && !strings.HasSuffix(trimmed, ".env]") && !strings.HasSuffix(trimmed, ".http_headers]")) {
			inEnvSection = false
		}

		// Handle multi-line JSON array args where flag is on line N and secret value is on line N+1:
		//   +  "--api-key",
		//   +  "secret_value"
		if prevWasSensitiveArgFlag {
			if sub := jsonArrayStringElemRe.FindStringSubmatch(line); len(sub) == 4 {
				if !isSecretPlaceholder(sub[2]) && !strings.HasPrefix(sub[2], "-") {
					line = sub[1] + RedactedMask + sub[3]
				}
			}
			prevWasSensitiveArgFlag = false
		} else if sub := jsonArrayStringElemRe.FindStringSubmatch(line); len(sub) == 4 {
			elem := strings.TrimSpace(sub[2])
			lowerElem := strings.ToLower(elem)
			if sensitiveFlagRe.MatchString(elem) || shortSecretFlagSet[lowerElem] || lowerElem == "bearer" {
				prevWasSensitiveArgFlag = true
			} else if highEntropyPrefixRe.MatchString(elem) && !isSecretPlaceholder(elem) {
				line = sub[1] + RedactedMask + sub[3]
			}
		}

		// Redact all key/value assignments inside env/environment/headers sections.
		if inEnvSection {
			line = redactGenericKVLine(line)
		}

		// Redact explicit sensitive JSON/TOML keys anywhere in diff.
		line = jsonSecretLineRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := jsonSecretLineRe.FindStringSubmatch(m)
			if len(sub) != 4 || isSecretPlaceholder(sub[2]) {
				return m
			}
			if bm := bearerPrefixRe.FindStringSubmatch(sub[2]); len(bm) == 3 {
				return sub[1] + bm[1] + RedactedMask + sub[3]
			}
			return sub[1] + RedactedMask + sub[3]
		})
		line = tomlSecretLineRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := tomlSecretLineRe.FindStringSubmatch(m)
			if len(sub) != 4 || isSecretPlaceholder(sub[2]) {
				return m
			}
			return sub[1] + RedactedMask + sub[3]
		})
		line = diffArgTokenRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := diffArgTokenRe.FindStringSubmatch(m)
			if len(sub) != 3 || isSecretPlaceholder(sub[2]) {
				return m
			}
			return sub[1] + RedactedMask
		})
		line = redactEmbeddedURLsInLine(line)
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

var (
	genericJSONKVRe       = regexp.MustCompile(`^([+\-\s]*"[^"]+"\s*:\s*")([^"]+)(".*)$`)
	genericTOMLKVRe       = regexp.MustCompile(`^([+\-\s]*[A-Za-z0-9._"-]+\s*=\s*")([^"]+)(".*)$`)
	jsonArrayStringElemRe = regexp.MustCompile(`^([+\-\s]*")([^"]+)("[,]?\s*)$`)
	inlineURLRe           = regexp.MustCompile(`https?://[^\s"']+`)
)

func redactGenericKVLine(line string) string {
	if sub := genericJSONKVRe.FindStringSubmatch(line); len(sub) == 4 {
		if !isSecretPlaceholder(sub[2]) {
			return sub[1] + RedactedMask + sub[3]
		}
	}
	if sub := genericTOMLKVRe.FindStringSubmatch(line); len(sub) == 4 {
		if !isSecretPlaceholder(sub[2]) {
			return sub[1] + RedactedMask + sub[3]
		}
	}
	return line
}

func redactEmbeddedURLsInLine(line string) string {
	return inlineURLRe.ReplaceAllStringFunc(line, func(raw string) string {
		if redacted, changed := RedactURL(raw); changed {
			return redacted
		}
		return raw
	})
}
