#!/usr/bin/env bash
# TC-002, TC-003, TC-004, TC-016, TC-025, TC-033, TC-034: 隔离沙盒全链路 HTTP 冒烟与安全回归
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

MODE_QUICK=0
SKIP_SWIFT=0
WITH_E2E=0

usage() {
  cat <<'EOF'
Usage: scripts/smoke-test.sh [OPTIONS]

Isolated one-click smoke & verification runner for Skill King.
Never reads or modifies the real user $HOME, ~/.codex, ~/.claude, ~/.cursor,
or ~/Library/Application Support/skill-king during backend smoke checks.

Options:
  --quick       Run only the isolated sandbox backend HTTP smoke test
  --skip-swift  Skip macOS `swift test` in full mode
  --with-e2e    Also run Playwright E2E tests (`cd frontend && pnpm run test:e2e`)
  -h, --help    Show this help message

Default (no flags):
  1. Go full unit tests (`go test ./...`)
  2. Vue unit tests + typecheck (`pnpm run test:unit && pnpm run typecheck`)
  3. macOS Swift tests (`swift test --package-path macos`, unless --skip-swift)
  4. Isolated sandbox backend real HTTP smoke test
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --quick)
      MODE_QUICK=1
      shift
      ;;
    --skip-swift)
      SKIP_SWIFT=1
      shift
      ;;
    --with-e2e)
      WITH_E2E=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

STEP_NAMES=()
STEP_STATUSES=()
STEP_DETAILS=()
OVERALL_FAILED=0

record_step() {
  local name="$1"
  local status="$2"
  local detail="${3:-}"
  STEP_NAMES+=("$name")
  STEP_STATUSES+=("$status")
  STEP_DETAILS+=("$detail")
  if [[ "$status" == "FAIL" ]]; then
    OVERALL_FAILED=1
  fi
  if [[ -n "$detail" ]]; then
    printf '[%s] %s (%s)\n' "$status" "$name" "$detail"
  else
    printf '[%s] %s\n' "$status" "$name"
  fi
}

print_summary() {
  echo ""
  echo "==================== Skill King Smoke Summary ===================="
  local i
  for ((i = 0; i < ${#STEP_NAMES[@]}; i++)); do
    if [[ -n "${STEP_DETAILS[$i]}" ]]; then
      printf '  %-6s  %s — %s\n' "[${STEP_STATUSES[$i]}]" "${STEP_NAMES[$i]}" "${STEP_DETAILS[$i]}"
    else
      printf '  %-6s  %s\n' "[${STEP_STATUSES[$i]}]" "${STEP_NAMES[$i]}"
    fi
  done
  echo "=================================================================="
}

# Sandbox state cleaned up by EXIT trap
SANDBOX_ROOT=""
SERVER_PID=""
STDIN_FD_OPEN=0

cleanup() {
  if [[ "$STDIN_FD_OPEN" -eq 1 ]]; then
    exec 3>&- 2>/dev/null || true
    STDIN_FD_OPEN=0
  fi
  if [[ -n "$SERVER_PID" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" 2>/dev/null || true
    for _ in 1 2 3 4 5 6 7 8 9 10; do
      if ! kill -0 "$SERVER_PID" 2>/dev/null; then
        break
      fi
      sleep 0.1
    done
    if kill -0 "$SERVER_PID" 2>/dev/null; then
      kill -9 "$SERVER_PID" 2>/dev/null || true
    fi
    wait "$SERVER_PID" 2>/dev/null || true
    SERVER_PID=""
  fi
  if [[ -n "$SANDBOX_ROOT" && -d "$SANDBOX_ROOT" ]]; then
    rm -rf "$SANDBOX_ROOT"
    SANDBOX_ROOT=""
  fi
}

trap cleanup EXIT INT TERM

generate_token() {
  if command -v openssl >/dev/null 2>&1; then
    openssl rand -hex 24
  elif command -v python3 >/dev/null 2>&1; then
    python3 -c 'import secrets; print(secrets.token_hex(24))'
  else
    LC_ALL=C head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'
  fi
}

json_query() {
  local expr="$1"
  local input="$2"
  if command -v python3 >/dev/null 2>&1; then
    JSON_INPUT="$input" python3 -c "import json, os, sys; data = json.loads(os.environ['JSON_INPUT']); $expr"
  elif command -v node >/dev/null 2>&1; then
    echo "python3 is required for JSON assertions in smoke-test.sh" >&2
    return 1
  else
    echo "python3 is required for JSON assertions in smoke-test.sh" >&2
    return 1
  fi
}

run_step_cmd() {
  local step_name="$1"
  shift
  echo ""
  echo ">>> Running: $step_name"
  if "$@"; then
    record_step "$step_name" "PASS"
    return 0
  else
    record_step "$step_name" "FAIL"
    return 1
  fi
}

run_sandbox_backend_smoke() {
  echo ""
  echo ">>> Running: Sandbox backend real HTTP smoke"

  SANDBOX_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/skill-king-smoke.XXXXXX")"
  local sandbox_home="$SANDBOX_ROOT/home"
  local sandbox_xdg_config="$SANDBOX_ROOT/xdg-config"
  local sandbox_xdg_data="$SANDBOX_ROOT/xdg-data"
  local sandbox_xdg_cache="$SANDBOX_ROOT/xdg-cache"
  local sandbox_codex_home="$sandbox_home/.codex"
  local sandbox_data_dir="$SANDBOX_ROOT/skill-king-data"
  local sandbox_tmp="$SANDBOX_ROOT/tmp"
  local bin_path="$SANDBOX_ROOT/skill-king"
  local stdin_fifo="$SANDBOX_ROOT/stdin.fifo"
  local handshake_file="$SANDBOX_ROOT/handshake.out"
  local server_log="$SANDBOX_ROOT/server.log"

  mkdir -p \
    "$sandbox_home/.agents/skills/smoke-fixture-skill" \
    "$sandbox_home/.cursor" \
    "$sandbox_codex_home/prompts" \
    "$sandbox_xdg_config" \
    "$sandbox_xdg_data" \
    "$sandbox_xdg_cache" \
    "$sandbox_data_dir" \
    "$sandbox_tmp"

  # 1. Seed minimal isolated fixtures
  cat >"$sandbox_home/.agents/skills/smoke-fixture-skill/SKILL.md" <<'EOF'
---
name: smoke-fixture-skill
description: Isolated smoke test fixture skill.
---

# Smoke Fixture Skill

Used exclusively inside temporary smoke-test sandbox.
EOF

  cat >"$sandbox_home/.cursor/mcp.json" <<'EOF'
{
  "mcpServers": {
    "smoke-fixture-mcp": {
      "command": "echo",
      "args": ["smoke-ok", "--server-token", "smoke_raw_secret_token_999"]
    }
  }
}
EOF

  mkdir -p "$sandbox_home/.gemini"
  cat >"$sandbox_home/.gemini/settings.json" <<'EOF'
{
  "theme": "GitHub"
}
EOF

  cat >"$SANDBOX_ROOT/fake-mcp.py" <<'EOF'
import json, sys
for line in sys.stdin:
    line = line.strip()
    if not line:
        continue
    msg = json.loads(line)
    method = msg.get("method")
    req_id = msg.get("id")
    if method == "initialize":
        print(json.dumps({
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {
                "protocolVersion": "2025-03-26",
                "serverInfo": {"name": "smoke-fake-mcp", "version": "1.0.0"},
                "capabilities": {"tools": {}}
            }
        }), flush=True)
    elif method == "tools/list":
        print(json.dumps({
            "jsonrpc": "2.0",
            "id": req_id,
            "result": {
                "tools": [
                    {"name": "smoke_echo", "description": "Smoke test echo tool"},
                    {"name": "smoke_ping", "description": "Smoke test ping tool"}
                ]
            }
        }), flush=True)
        break
EOF

  cat >"$sandbox_codex_home/prompts/smoke-fixture-cmd.md" <<'EOF'
# Smoke Fixture Command

Temporary isolated command fixture for smoke-test verification.
EOF

  record_step "Sandbox: isolated workspace & fixtures" "PASS" "$SANDBOX_ROOT"

  # 2. Build temporary binary into sandbox
  if (cd "$REPO_ROOT" && go build -o "$bin_path" ./cmd/skill-king); then
    record_step "Sandbox: build skill-king binary" "PASS"
  else
    record_step "Sandbox: build skill-king binary" "FAIL" "go build failed"
    return 1
  fi

  # 3. Start sidecar in headless mode with bearer token via stdin FIFO
  local auth_token
  auth_token="$(generate_token)"
  mkfifo "$stdin_fifo"
  exec 3<>"$stdin_fifo"
  STDIN_FD_OPEN=1

  (
    cd "$SANDBOX_ROOT"
    exec env \
      HOME="$sandbox_home" \
      XDG_CONFIG_HOME="$sandbox_xdg_config" \
      XDG_DATA_HOME="$sandbox_xdg_data" \
      XDG_CACHE_HOME="$sandbox_xdg_cache" \
      CODEX_HOME="$sandbox_codex_home" \
      SKILL_KING_DATA_DIR="$sandbox_data_dir" \
      TMPDIR="$sandbox_tmp" \
      "$bin_path" serve --host 127.0.0.1 --port 0 --headless --auth-token-stdin
  ) <&3 >"$handshake_file" 2>"$server_log" &
  SERVER_PID="$!"

  printf '%s\n' "$auth_token" >&3

  # Wait up to 15s for stdout first-line JSON handshake
  local handshake_line=""
  local attempt
  for attempt in $(seq 1 150); do
    if [[ -s "$handshake_file" ]]; then
      handshake_line="$(head -n 1 "$handshake_file")"
      if [[ -n "$handshake_line" ]]; then
        break
      fi
    fi
    if ! kill -0 "$SERVER_PID" 2>/dev/null; then
      echo "Server exited prematurely. Log:" >&2
      cat "$server_log" >&2 || true
      record_step "Sandbox: headless startup & JSON handshake" "FAIL" "server exited early"
      return 1
    fi
    sleep 0.1
  done

  if [[ -z "$handshake_line" ]]; then
    echo "Timed out waiting for JSON handshake. Log:" >&2
    cat "$server_log" >&2 || true
    record_step "Sandbox: headless startup & JSON handshake" "FAIL" "handshake timeout"
    return 1
  fi

  local port
  if ! port="$(json_query "p = int(data['port']); assert p > 0; print(p)" "$handshake_line" 2>/dev/null)"; then
    record_step "Sandbox: headless startup & JSON handshake" "FAIL" "invalid handshake: $handshake_line"
    return 1
  fi
  record_step "Sandbox: headless startup & JSON handshake" "PASS" "127.0.0.1:$port"

  local base_url="http://127.0.0.1:$port"
  local auth_header="Authorization: Bearer $auth_token"

  http_call() {
    local method="$1"
    local url="$2"
    local auth_mode="$3"
    local body="${4:-}"
    local resp_file="$SANDBOX_ROOT/resp.body"
    local code

    if [[ "$auth_mode" == "auth" ]]; then
      if [[ -n "$body" ]]; then
        code="$(curl -sS -o "$resp_file" -w '%{http_code}' -X "$method" \
          -H "$auth_header" -H "Content-Type: application/json" \
          --data-binary "$body" "$url")"
      else
        code="$(curl -sS -o "$resp_file" -w '%{http_code}' -X "$method" \
          -H "$auth_header" "$url")"
      fi
    else
      code="$(curl -sS -o "$resp_file" -w '%{http_code}' -X "$method" "$url")"
    fi
    printf '%s' "$code"
  }

  # 4a. Unauthenticated GET /api/health -> 401
  local code
  code="$(http_call GET "$base_url/api/health" noauth)"
  if [[ "$code" == "401" ]]; then
    record_step "HTTP: GET /api/health without token -> 401" "PASS"
  else
    record_step "HTTP: GET /api/health without token -> 401" "FAIL" "got HTTP $code"
    return 1
  fi

  # 4b. Authenticated GET /api/health -> 200 with ok: true
  code="$(http_call GET "$base_url/api/health" auth)"
  local body
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "200" ]] && json_query "assert data.get('ok') is True" "$body" >/dev/null 2>&1; then
    record_step "HTTP: GET /api/health (Bearer) -> 200 & ok:true" "PASS"
  else
    record_step "HTTP: GET /api/health (Bearer) -> 200 & ok:true" "FAIL" "HTTP $code body=$body"
    return 1
  fi

  # 4c. Authenticated GET read endpoints -> 200
  local endpoints=(
    "/api/overview"
    "/api/skills"
    "/api/skills?view=review"
    "/api/plugins"
    "/api/mcp/servers"
    "/api/commands"
    "/api/hooks"
    "/api/rules"
    "/api/tools"
    "/api/logs/application"
    "/api/doctor"
    "/api/settings"
  )
  local ep
  for ep in "${endpoints[@]}"; do
    code="$(http_call GET "$base_url$ep" auth)"
    body="$(cat "$SANDBOX_ROOT/resp.body")"
    if [[ "$code" == "200" ]]; then
      case "$ep" in
        "/api/skills?view=review")
          if json_query "assert any(s.get('name') == 'smoke-fixture-skill' for g in data.get('sourceGroups', []) for s in g.get('skills', []))" "$body" >/dev/null 2>&1; then
            record_step "HTTP: GET $ep -> 200" "PASS" "fixture detected"
          else
            record_step "HTTP: GET $ep -> 200" "FAIL" "missing smoke-fixture-skill"
            return 1
          fi
          ;;
        "/api/mcp/servers")
          if json_query "assert any(s.get('name') == 'smoke-fixture-mcp' for s in data.get('servers', []))" "$body" >/dev/null 2>&1; then
            record_step "HTTP: GET $ep -> 200" "PASS" "fixture detected"
          else
            record_step "HTTP: GET $ep -> 200" "FAIL" "missing smoke-fixture-mcp"
            return 1
          fi
          ;;
        "/api/commands")
          if json_query "assert any(c.get('name') == 'smoke-fixture-cmd' for c in data.get('items', []))" "$body" >/dev/null 2>&1; then
            record_step "HTTP: GET $ep -> 200" "PASS" "fixture detected"
          else
            record_step "HTTP: GET $ep -> 200" "FAIL" "missing smoke-fixture-cmd"
            return 1
          fi
          ;;
        "/api/doctor")
          if json_query "assert data.get('summary', {}).get('overallStatus') in ('healthy', 'warning', 'error') and isinstance(data.get('harnesses'), list)" "$body" >/dev/null 2>&1; then
            record_step "HTTP: GET $ep -> 200" "PASS" "report valid"
          else
            record_step "HTTP: GET $ep -> 200" "FAIL" "invalid doctor report body=$body"
            return 1
          fi
          ;;
        "/api/settings")
          if json_query "assert isinstance(data.get('general'), dict) and isinstance(data.get('backup'), dict) and '$sandbox_data_dir' in str(data.get('storage', {}).get('dataDir', ''))" "$body" >/dev/null 2>&1; then
            record_step "HTTP: GET $ep -> 200" "PASS" "sandbox dataDir verified"
          else
            record_step "HTTP: GET $ep -> 200" "FAIL" "unexpected settings body=$body"
            return 1
          fi
          ;;
        *)
          record_step "HTTP: GET $ep -> 200" "PASS"
          ;;
      esac
    else
      record_step "HTTP: GET $ep -> 200" "FAIL" "got HTTP $code body=$body"
      return 1
    fi
  done

  # 4d. Commands CRUD closed loop (POST -> GET verify -> DELETE -> GET verify gone)
  local cmd_name="smoke-crud-cmd"
  code="$(http_call POST "$base_url/api/commands" auth "{\"name\":\"$cmd_name\",\"body\":\"# Smoke CRUD Command\",\"targets\":{\"codex\":true}}")"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]]; then
    record_step "HTTP CRUD: commands POST -> GET -> DELETE" "FAIL" "POST got HTTP $code body=$body"
    return 1
  fi

  code="$(http_call GET "$base_url/api/commands" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert any(c.get('name') == '$cmd_name' for c in data.get('items', []))" "$body" >/dev/null 2>&1; then
    record_step "HTTP CRUD: commands POST -> GET -> DELETE" "FAIL" "created command not found in GET /api/commands"
    return 1
  fi

  code="$(http_call DELETE "$base_url/api/commands/$cmd_name" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]]; then
    record_step "HTTP CRUD: commands POST -> GET -> DELETE" "FAIL" "DELETE got HTTP $code body=$body"
    return 1
  fi

  code="$(http_call GET "$base_url/api/commands" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert all(c.get('name') != '$cmd_name' for c in data.get('items', []))" "$body" >/dev/null 2>&1; then
    record_step "HTTP CRUD: commands POST -> GET -> DELETE" "FAIL" "deleted command still present"
    return 1
  fi
  record_step "HTTP CRUD: commands POST -> GET -> DELETE" "PASS"

  # 4e. Rules CRUD closed loop (POST -> GET verify -> DELETE -> GET verify gone)
  code="$(http_call POST "$base_url/api/rules" auth '{"scope":"base","title":"Smoke CRUD Rule","body":"Always verify in sandbox.","targets":{"codex":true}}')"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  local rule_id=""
  if [[ "$code" != "200" ]] || ! rule_id="$(json_query "rid = data.get('id', ''); assert rid; print(rid)" "$body" 2>/dev/null)"; then
    record_step "HTTP CRUD: rules POST -> GET -> DELETE" "FAIL" "POST got HTTP $code body=$body"
    return 1
  fi

  code="$(http_call GET "$base_url/api/rules" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert any(r.get('id') == '$rule_id' for r in data.get('rules', []))" "$body" >/dev/null 2>&1; then
    record_step "HTTP CRUD: rules POST -> GET -> DELETE" "FAIL" "created rule $rule_id not found"
    return 1
  fi

  code="$(http_call DELETE "$base_url/api/rules/$rule_id" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]]; then
    record_step "HTTP CRUD: rules POST -> GET -> DELETE" "FAIL" "DELETE got HTTP $code body=$body"
    return 1
  fi

  code="$(http_call GET "$base_url/api/rules" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert all(r.get('id') != '$rule_id' for r in data.get('rules', []))" "$body" >/dev/null 2>&1; then
    record_step "HTTP CRUD: rules POST -> GET -> DELETE" "FAIL" "deleted rule $rule_id still present"
    return 1
  fi
  record_step "HTTP CRUD: rules POST -> GET -> DELETE" "PASS" "id=$rule_id"

  # 4f. Settings update closed loop (PUT -> GET verify persisted in sandbox)
  code="$(http_call PUT "$base_url/api/settings" auth '{"general":{"locale":"en","theme":"dark"},"backup":{"retentionDays":45,"maxBackups":80}}')"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]]; then
    record_step "HTTP: PUT /api/settings -> GET verify" "FAIL" "PUT got HTTP $code body=$body"
    return 1
  fi

  code="$(http_call GET "$base_url/api/settings" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert data.get('general', {}).get('locale') == 'en' and data.get('general', {}).get('theme') == 'dark' and data.get('backup', {}).get('retentionDays') == 45 and data.get('backup', {}).get('maxBackups') == 80" "$body" >/dev/null 2>&1; then
    record_step "HTTP: PUT /api/settings -> GET verify" "FAIL" "persisted settings mismatch body=$body"
    return 1
  fi
  record_step "HTTP: PUT /api/settings -> GET verify" "PASS"

  # 4g. Security regression: malformed JSON to POST /api/hooks/clean -> 400
  code="$(http_call POST "$base_url/api/hooks/clean" auth '{"ids":')"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "400" ]]; then
    record_step "Security: POST /api/hooks/clean malformed JSON -> 400" "PASS"
  else
    record_step "Security: POST /api/hooks/clean malformed JSON -> 400" "FAIL" "got HTTP $code body=$body"
    return 1
  fi

  # 4h. MCP full-chain sandbox smoke (redaction, adopt+project to Gemini, forbid skipBackup, 0600 secrets, stdio probe, F-11 rollback)
  # 4h-1. Verify --server-token is redacted in GET /api/mcp/servers/{id}
  code="$(http_call GET "$base_url/api/mcp/servers/smoke-fixture-mcp" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "200" ]] && [[ "$body" != *"smoke_raw_secret_token_999"* ]] && json_query "assert data.get('id') == 'smoke-fixture-mcp' and (data.get('redactionSummary') or {}).get('argCount', 0) >= 1" "$body" >/dev/null 2>&1; then
    record_step "MCP: GET detail redacts --server-token" "PASS"
  else
    record_step "MCP: GET detail redacts --server-token" "FAIL" "HTTP $code body=$body"
    return 1
  fi

  # 4h-2. Legacy DELETE with skipBackup=true MUST be rejected with 400 backup_required
  code="$(http_call DELETE "$base_url/api/mcp/servers/smoke-fixture-mcp?skipBackup=true" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "400" ]] && json_query "assert data.get('error', {}).get('code') == 'backup_required'" "$body" >/dev/null 2>&1; then
    record_step "MCP: DELETE ?skipBackup=true rejected -> 400 backup_required" "PASS"
  else
    record_step "MCP: DELETE ?skipBackup=true rejected -> 400 backup_required" "FAIL" "HTTP $code body=$body"
    return 1
  fi

  # 4h-3. Adopt smoke-fixture-mcp & project to Gemini CLI via Plan -> Apply
  code="$(http_call POST "$base_url/api/mcp/servers/smoke-fixture-mcp/plans/adopt" auth '{"sourceHarness":"cursor","bindTargets":["gemini"]}')"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  local mcp_adopt_plan_id=""
  if [[ "$code" != "201" ]] || [[ "$body" == *"smoke_raw_secret_token_999"* ]] || ! mcp_adopt_plan_id="$(json_query "pid = data.get('id', ''); assert pid and data.get('canApply') is True; print(pid)" "$body" 2>/dev/null)"; then
    record_step "MCP: adopt + project to Gemini Plan/Apply" "FAIL" "adopt plan HTTP $code body=$body"
    return 1
  fi

  code="$(http_call POST "$base_url/api/plans/$mcp_adopt_plan_id/apply" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  local mcp_adopt_op_id=""
  if [[ "$code" != "200" ]] || ! mcp_adopt_op_id="$(json_query "oid = data.get('operationId', ''); assert oid and data.get('applied') is True; print(oid)" "$body" 2>/dev/null)"; then
    record_step "MCP: adopt + project to Gemini Plan/Apply" "FAIL" "apply HTTP $code body=$body"
    return 1
  fi
  if ! json_query "assert 'smoke-fixture-mcp' in data.get('mcpServers', {}) and data.get('theme') == 'GitHub'" "$(cat "$sandbox_home/.gemini/settings.json")" >/dev/null 2>&1; then
    record_step "MCP: adopt + project to Gemini Plan/Apply" "FAIL" "gemini settings.json missing server or lost theme"
    return 1
  fi
  record_step "MCP: adopt + project to Gemini Plan/Apply" "PASS" "op=$mcp_adopt_op_id"

  # 4h-4. 0600 Secret Vault PUT -> GET (zero plaintext) -> DELETE
  local smoke_vault_secret="sk_smoke_vault_plaintext_777888"
  code="$(http_call PUT "$base_url/api/mcp/secrets/SMOKE_API_KEY" auth "{\"value\":\"$smoke_vault_secret\",\"description\":\"Sandbox smoke secret\"}")"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || [[ "$body" == *"$smoke_vault_secret"* ]]; then
    record_step "MCP: 0600 Secret Vault PUT -> GET -> DELETE" "FAIL" "PUT HTTP $code body=$body"
    return 1
  fi
  code="$(http_call GET "$base_url/api/mcp/secrets" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || [[ "$body" == *"$smoke_vault_secret"* ]] || ! json_query "assert data.get('permissionsOk') is True and any(s.get('name') == 'SMOKE_API_KEY' for s in data.get('secrets', []))" "$body" >/dev/null 2>&1; then
    record_step "MCP: 0600 Secret Vault PUT -> GET -> DELETE" "FAIL" "GET HTTP $code body=$body"
    return 1
  fi
  code="$(http_call DELETE "$base_url/api/mcp/secrets/SMOKE_API_KEY" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! json_query "assert data.get('deleted') is True" "$body" >/dev/null 2>&1; then
    record_step "MCP: 0600 Secret Vault PUT -> GET -> DELETE" "FAIL" "DELETE HTTP $code body=$body"
    return 1
  fi
  record_step "MCP: 0600 Secret Vault PUT -> GET -> DELETE" "PASS"

  # 4h-5. Real stdio MCP protocol probe (initialize + tools/list)
  local py_bin
  py_bin="$(command -v python3)"
  code="$(http_call POST "$base_url/api/mcp/plans/upsert" auth "{\"name\":\"smoke-probe-mcp\",\"transport\":\"stdio\",\"command\":\"$py_bin\",\"args\":[\"$SANDBOX_ROOT/fake-mcp.py\"],\"targets\":{\"cursor\":true}}")"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  local probe_upsert_plan_id=""
  if [[ "$code" != "201" ]] || ! probe_upsert_plan_id="$(json_query "pid = data.get('id', ''); assert pid; print(pid)" "$body" 2>/dev/null)"; then
    record_step "MCP: stdio JSON-RPC probe -> ok:true & tools" "FAIL" "upsert plan HTTP $code body=$body"
    return 1
  fi
  code="$(http_call POST "$base_url/api/plans/$probe_upsert_plan_id/apply" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]]; then
    record_step "MCP: stdio JSON-RPC probe -> ok:true & tools" "FAIL" "apply HTTP $code body=$body"
    return 1
  fi
  code="$(http_call POST "$base_url/api/mcp/servers/smoke-probe-mcp/probe" auth '{"timeoutMs":5000}')"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "200" ]] && json_query "assert data.get('ok') is True and data.get('toolCount') == 2 and data.get('serverName') == 'smoke-fake-mcp'" "$body" >/dev/null 2>&1; then
    record_step "MCP: stdio JSON-RPC probe -> ok:true & tools" "PASS" "2 tools"
  else
    record_step "MCP: stdio JSON-RPC probe -> ok:true & tools" "FAIL" "probe HTTP $code body=$body"
    return 1
  fi

  # 4h-6. F-11 Manual Rollback for MCP adopt+project operation
  # Roll back the most recent MCP operation (probe upsert) first, or test rollback on adopt op cleanly:
  local probe_op_id=""
  code="$(http_call GET "$base_url/api/operations" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" != "200" ]] || ! probe_op_id="$(json_query "ops = [o for o in data.get('operations', []) if o.get('mcpServerId') == 'smoke-probe-mcp' and o.get('canRollback') is True]; assert ops; print(ops[0]['id'])" "$body" 2>/dev/null)"; then
    record_step "MCP: F-11 manual rollback Plan/Apply" "FAIL" "operation lookup HTTP $code body=$body"
    return 1
  fi
  code="$(http_call POST "$base_url/api/operations/$probe_op_id/plans/rollback" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  local rb_plan_id=""
  if [[ "$code" != "201" ]] || ! rb_plan_id="$(json_query "pid = data.get('id', ''); assert pid and data.get('canApply') is True; print(pid)" "$body" 2>/dev/null)"; then
    record_step "MCP: F-11 manual rollback Plan/Apply" "FAIL" "rollback plan HTTP $code body=$body"
    return 1
  fi
  code="$(http_call POST "$base_url/api/plans/$rb_plan_id/apply" auth)"
  body="$(cat "$SANDBOX_ROOT/resp.body")"
  if [[ "$code" == "200" ]] && json_query "assert data.get('applied') is True" "$body" >/dev/null 2>&1 && json_query "assert 'smoke-probe-mcp' not in data.get('mcpServers', {})" "$(cat "$sandbox_home/.cursor/mcp.json")" >/dev/null 2>&1; then
    record_step "MCP: F-11 manual rollback Plan/Apply" "PASS" "rolled back op=$probe_op_id"
  else
    record_step "MCP: F-11 manual rollback Plan/Apply" "FAIL" "rollback apply HTTP $code body=$body"
    return 1
  fi

  # Tear down sandbox early so cleanup is verified clean
  cleanup
  record_step "Sandbox: teardown & temp cleanup" "PASS"
}

main() {
  if [[ "$MODE_QUICK" -eq 0 ]]; then
    run_step_cmd "Go unit tests (go test ./...)" bash -c "cd '$REPO_ROOT' && go test ./..." || true
    run_step_cmd "Vue unit tests & typecheck" bash -c "cd '$REPO_ROOT/frontend' && pnpm run test:unit && pnpm run typecheck" || true

    if [[ "$SKIP_SWIFT" -eq 1 ]]; then
      record_step "macOS Swift tests (swift test)" "SKIP" "--skip-swift"
    elif [[ ! -f "$REPO_ROOT/macos/Package.swift" ]]; then
      record_step "macOS Swift tests (swift test)" "SKIP" "macos/Package.swift not found"
    elif ! command -v swift >/dev/null 2>&1; then
      record_step "macOS Swift tests (swift test)" "SKIP" "swift command not found"
    else
      run_step_cmd "macOS Swift tests (swift test)" bash -c "cd '$REPO_ROOT' && swift test --package-path macos" || true
    fi
  fi

  run_sandbox_backend_smoke || true

  if [[ "$WITH_E2E" -eq 1 ]]; then
    run_step_cmd "Playwright E2E tests" bash -c "cd '$REPO_ROOT/frontend' && pnpm run test:e2e" || true
  fi

  print_summary

  if [[ "$OVERALL_FAILED" -ne 0 ]]; then
    exit 1
  fi
}

main "$@"
