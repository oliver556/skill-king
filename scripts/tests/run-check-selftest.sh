#!/usr/bin/env bash
# Skill King 定制版 scripts/check.sh 自测套件（零外部依赖，纯临时沙盒执行）
# 兼容 macOS 默认 bash 3.2 与 Linux bash，不污染仓库与真实 $HOME。

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
CHECK_SH="$REPO_ROOT/scripts/check.sh"

if [ ! -f "$CHECK_SH" ]; then
  echo "错误：未找到 $CHECK_SH" >&2
  exit 1
fi

TMP_ROOT="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_ROOT"
}
trap cleanup EXIT

TOTAL_CASES=0
PASSED_CASES=0
FAILED_CASES=0

# 构造一个最小的合法多端测试项目
make_valid_multi_repo() {
  local dir="$1"
  mkdir -p \
    "$dir/docs/changes" \
    "$dir/docs/archive" \
    "$dir/internal/app/skills" \
    "$dir/internal/httpserver/openapi" \
    "$dir/frontend/src/api" \
    "$dir/frontend/src/features/skills/__tests__" \
    "$dir/macos/Sources/Core/Sidecar" \
    "$dir/macos/Tests/SkillKingTests" \
    "$dir/api" \
    "$dir/scripts"

  cat > "$dir/docs/01-prd.md" <<'EOF'
# Demo PRD

| ID | 需求描述 | 优先级 | 验收标准 | 状态 |
|---|---|---|---|---|
| REQ-001 | 扫描 Skill | P0 | Given 本地目录 When 扫描 Then 返回列表 | 有效 |
| REQ-002 | macOS 原生壳 | P0 | Given 启动 App When 握手 Then 鉴权成功 | 有效 |
| REQ-003 | 旧需求 | P1 | 已替换 | 已废弃（CR-001） |
EOF

  cat > "$dir/docs/traceability.md" <<'EOF'
# 追溯矩阵

| REQ | PRD 章节 | 设计页面 | 接口 / 代码模块 | TC | 状态 | 最近 CR |
|---|---|---|---|---|---|---|
| REQ-001 | 01-prd §3 | P-01 | `internal/app/skills/service.go:ScanSkills`, `frontend/src/features/skills/panel.ts:loadSkills` | TC-001 | 已完成 | - |
| REQ-002 | 01-prd §3 | P-02 | `macos/Sources/Core/Sidecar/SidecarSupervisor.swift:SidecarSupervisor` | TC-002, TC-003 | 已完成 | - |
| REQ-003 | 01-prd §3 | - | ~~`internal/app/skills/legacy.go`~~ | - | 已废弃（CR-001） | CR-001 |
EOF

  cat > "$dir/docs/05-test-plan.md" <<'EOF'
# 测试计划

| TC 编号 | 关联 REQ | 类型 | 前置条件 | 操作步骤 | 预期结果 | 执行结果 |
|---|---|---|---|---|---|---|
| TC-001 | REQ-001 | 自动化 | 沙盒目录 | 运行单测 | 返回 Skill 列表 | 通过 |
| TC-002 | REQ-002 | 自动化 | macOS 沙盒 | 运行 Swift 测试 | 握手成功 | 通过 |
| TC-003 | REQ-002 | 手工 | macOS 真机 | Finder 启动 | UI 渲染正常 | 通过 |
EOF

  cat > "$dir/docs/changes/CR-001.md" <<'EOF'
# CR-001 示例变更

> 版本：v1.0 ｜ 状态：已完成 ｜ 负责人：小李总
EOF

  cat > "$dir/internal/app/skills/service.go" <<'EOF'
package skills

// REQ-001: 扫描 Skill
func ScanSkills() {}
EOF

  cat > "$dir/internal/app/skills/service_test.go" <<'EOF'
package skills

import "testing"

// TC-001
func TestScanSkills(t *testing.T) {}
EOF

  cat > "$dir/frontend/src/features/skills/panel.ts" <<'EOF'
// REQ-001
export function loadSkills() { return []; }
EOF

  cat > "$dir/frontend/src/features/skills/__tests__/panel.spec.ts" <<'EOF'
// TC-001
export const ok = true;
EOF

  cat > "$dir/macos/Sources/Core/Sidecar/SidecarSupervisor.swift" <<'EOF'
// REQ-002
final class SidecarSupervisor {}
EOF

  cat > "$dir/macos/Tests/SkillKingTests/SidecarSupervisorTests.swift" <<'EOF'
// TC-002
final class SidecarSupervisorTests {}
EOF

  cat > "$dir/api/openapi.yaml" <<'EOF'
openapi: 3.1.0
info:
  title: Demo
  version: 0.1.0
paths:
  /health:
    get:
      operationId: getHealth
      responses:
        "200":
          description: ok
components:
  schemas:
    HealthResponse:
      type: object
EOF

  cat > "$dir/internal/httpserver/openapi/types.gen.go" <<'EOF'
package openapi

type HealthResponse struct {
    Ok bool `json:"ok"`
}
EOF

  cat > "$dir/frontend/src/api/generated.ts" <<'EOF'
export interface paths {
    "/health": {
        get: operations["getHealth"];
    };
}
export interface components {
    schemas: {
        HealthResponse: { ok: boolean };
    };
}
export interface operations {
    getHealth: {};
}
EOF

  cat > "$dir/docs/archive/README.md" <<'EOF'
# 归档索引
EOF

  cat > "$dir/docs/archive/old-spec.md" <<'EOF'
# 历史归档
EOF

  cat > "$dir/README.md" <<'EOF'
# Demo
EOF

  cat > "$dir/DOCS.md" <<'EOF'
# 文档导航

- [README](README.md)
- [PRD](docs/01-prd.md)
- [Trace](docs/traceability.md)
- [Test Plan](docs/05-test-plan.md)
- [CR-001](docs/changes/CR-001.md)
- [Archive](docs/archive/README.md)
EOF
}

run_case() {
  local name="$1"
  local expected_rc="$2"
  shift 2

  TOTAL_CASES=$((TOTAL_CASES + 1))
  local out_file="$TMP_ROOT/case_${TOTAL_CASES}.out"
  local actual_rc=0

  # 用 -- 分隔 check.sh 参数与期望关键词
  local cmd_args=()
  while [ "$#" -gt 0 ]; do
    if [ "$1" = "--" ]; then
      shift
      break
    fi
    cmd_args+=("$1")
    shift
  done

  set +e
  /bin/bash "$CHECK_SH" "${cmd_args[@]}" >"$out_file" 2>&1
  actual_rc=$?
  set -e

  local ok=1
  local reasons=""

  if [ "$actual_rc" -ne "$expected_rc" ]; then
    ok=0
    reasons="${reasons}\n       - 退出码不符：期望 ${expected_rc}，实际 ${actual_rc}"
  fi

  local kw
  for kw in "$@"; do
    if ! grep -Fq "$kw" "$out_file"; then
      ok=0
      reasons="${reasons}\n       - 输出缺少关键文本：${kw}"
    fi
  done

  if [ "$ok" -eq 1 ]; then
    echo "[PASS] 用例 ${TOTAL_CASES}：${name}（exit=${actual_rc}）"
    PASSED_CASES=$((PASSED_CASES + 1))
  else
    echo "[FAIL] 用例 ${TOTAL_CASES}：${name}"
    printf '%b\n' "$reasons"
    echo "       --- 实际输出 ---"
    sed 's/^/       | /' "$out_file"
    FAILED_CASES=$((FAILED_CASES + 1))
  fi
}

echo "=========================================="
echo "Skill King check.sh 自测套件"
echo "被测脚本：$CHECK_SH"
echo "=========================================="

# 用例 1：多端完整合法仓库全 8 项通过（无 git 时检查 4 SKIP）
D1="$TMP_ROOT/01-valid-multi"
make_valid_multi_repo "$D1"
run_case "多端完整仓库全链路通过（含 OpenAPI 与 DOCS.md）" 0 "$D1" -- \
  "[PASS] 检查 1" "[PASS] 检查 2" "[PASS] 检查 3" "[SKIP] 检查 4" \
  "[PASS] 检查 5" "[PASS] 检查 6" "[PASS] 检查 7" "[PASS] 检查 8" \
  "一致性校验全部通过"

# 用例 2：缺 TC 覆盖（REQ-002 未关联 TC）
D2="$TMP_ROOT/02-missing-tc"
make_valid_multi_repo "$D2"
sed 's/| REQ-002 .*$/| REQ-002 | 01-prd §3 | P-02 | `macos\/Sources\/Core\/Sidecar\/SidecarSupervisor.swift:SidecarSupervisor` | - | 已完成 | - |/' "$D2/docs/traceability.md" > "$D2/docs/traceability.md.tmp"
mv "$D2/docs/traceability.md.tmp" "$D2/docs/traceability.md"
run_case "有效 REQ 未关联 TC 报错" 1 "$D2" -- "[FAIL] 检查 1" "REQ-002"

# 用例 3：TC 引用已废弃 REQ 报错
D3="$TMP_ROOT/03-tc-deprecated"
make_valid_multi_repo "$D3"
printf '| TC-004 | REQ-003 | 手工 | - | 检查 | 通过 | 通过 |\n' >> "$D3/docs/05-test-plan.md"
run_case "TC 引用已废弃需求报错" 1 "$D3" -- "[FAIL] 检查 2" "TC-004 引用了已废弃的需求 REQ-003"

# 用例 4：CR 状态非法报错
D4="$TMP_ROOT/04-bad-cr"
make_valid_multi_repo "$D4"
printf '# CR-002\n\n> 版本：v1.0 ｜ 状态：进行中\n' > "$D4/docs/changes/CR-002.md"
printf -- '- [CR-002](docs/changes/CR-002.md)\n' >> "$D4/DOCS.md"
run_case "CR 状态非法报错" 1 "$D4" -- "[FAIL] 检查 3" "CR-002.md 状态字段非法"

# 用例 5：多端代码路径与符号缺失报错
D5="$TMP_ROOT/05-missing-symbol"
make_valid_multi_repo "$D5"
sed 's/SidecarSupervisor.swift:SidecarSupervisor/SidecarSupervisor.swift:NonExistentType/' "$D5/docs/traceability.md" > "$D5/docs/traceability.md.tmp"
mv "$D5/docs/traceability.md.tmp" "$D5/docs/traceability.md"
run_case "多端代码符号缺失报错" 1 "$D5" -- "[FAIL] 检查 5" "NonExistentType"

# 用例 6：自动化测试缺少 TC 标识报错
D6="$TMP_ROOT/06-missing-auto-tc"
make_valid_multi_repo "$D6"
rm -f "$D6/macos/Tests/SkillKingTests/SidecarSupervisorTests.swift"
run_case "多端自动化测试缺少 TC-002 报错" 1 "$D6" -- "[FAIL] 检查 6" "TC-002"

# 用例 7：代码标注引用废弃 REQ 报 WARN（不失败）
D7="$TMP_ROOT/07-src-req-warn"
make_valid_multi_repo "$D7"
printf '\n// REQ-003 legacy\n' >> "$D7/internal/app/skills/service.go"
run_case "代码标注引用废弃 REQ 仅报 WARN 且通过" 0 "$D7" -- "[PASS] 检查 7" "[WARN]" "REQ-003"

# 用例 8：代码标注引用不存在的 REQ 报错
D8="$TMP_ROOT/08-src-req-unknown"
make_valid_multi_repo "$D8"
printf '\n// REQ-999 unknown\n' >> "$D8/frontend/src/features/skills/panel.ts"
run_case "代码标注引用不存在 REQ-999 报错" 1 "$D8" -- "[FAIL] 检查 7" "REQ-999"

# 用例 9：--since 基线豁免历史提交，且拦截基线后不合规提交
D9="$TMP_ROOT/09-git-since"
make_valid_multi_repo "$D9"
git -C "$D9" init -q
git -C "$D9" config user.name "Selftest"
git -C "$D9" config user.email "selftest@example.com"
git -C "$D9" add -A
git -C "$D9" commit -q -m "legacy commit without convention"
BASE_HASH="$(git -C "$D9" rev-parse --short HEAD)"
printf '\n' >> "$D9/README.md"
git -C "$D9" add -A
git -C "$D9" commit -q -m "feat(REQ-001): 规范落地后的合规提交"

run_case "--since 豁免历史提交，合规提交通过" 0 --since "$BASE_HASH" "$D9" -- \
  "[PASS] 检查 4" "基线 ${BASE_HASH}..HEAD"

printf 'bad\n' >> "$D9/README.md"
git -C "$D9" add -A
git -C "$D9" commit -q -m "bad commit after baseline"
run_case "--since 拦截基线后的不合规提交" 1 --since "$BASE_HASH" "$D9" -- \
  "[FAIL] 检查 4" "bad commit after baseline"

# 用例 10：.check-since 自动生效
D10="$TMP_ROOT/10-check-since-file"
make_valid_multi_repo "$D10"
git -C "$D10" init -q
git -C "$D10" config user.name "Selftest"
git -C "$D10" config user.email "selftest@example.com"
git -C "$D10" add -A
git -C "$D10" commit -q -m "old style commit"
BASE_HASH10="$(git -C "$D10" rev-parse --short HEAD)"
printf '%s\n' "$BASE_HASH10" > "$D10/.check-since"
git -C "$D10" add .check-since
git -C "$D10" commit -q -m "chore: 写入 .check-since 基线"
run_case ".check-since 文件自动启用基线豁免" 0 "$D10" -- \
  "[PASS] 检查 4" "基线 ${BASE_HASH10}..HEAD"

# 用例 11：OpenAPI 契约漂移（新增路径与 Schema 未同步生成物）报错
D11="$TMP_ROOT/11-openapi-drift"
make_valid_multi_repo "$D11"
cat > "$D11/api/openapi.yaml" <<'EOF'
openapi: 3.1.0
info:
  title: Demo
  version: 0.1.0
paths:
  /health:
    get:
      operationId: getHealth
      responses:
        "200":
          description: ok
  /rules:
    get:
      operationId: listRules
      responses:
        "200":
          description: ok
components:
  schemas:
    HealthResponse:
      type: object
    RulesSnapshot:
      type: object
EOF
run_case "OpenAPI 路径与 Schema 未同步生成物报错" 1 "$D11" -- \
  "[FAIL] 检查 8" "/rules" "RulesSnapshot"

# 用例 12：DOCS.md 死链与漏登报错
D12="$TMP_ROOT/12-docs-links"
make_valid_multi_repo "$D12"
printf -- '- [Missing](docs/does-not-exist.md)\n' >> "$D12/DOCS.md"
printf '# Unlisted Doc\n' > "$D12/docs/unlisted.md"
run_case "DOCS.md 死链与 docs/ 漏登同时检出" 1 "$D12" -- \
  "[FAIL] 检查 8" "DOCS.md 死链" "docs/does-not-exist.md" "DOCS.md 漏登" "docs/unlisted.md"

# 用例 13：通用单目录 src/ + tests/ 且无 OpenAPI/DOCS.md 时兼容通过（检查 8 SKIP）
D13="$TMP_ROOT/13-generic-compat"
mkdir -p "$D13/docs" "$D13/src" "$D13/tests"
cat > "$D13/docs/01-prd.md" <<'EOF'
| ID | 需求描述 | 优先级 | 验收标准 | 状态 |
|---|---|---|---|---|
| REQ-001 | 示例 | P0 | Given A When B Then C | 有效 |
EOF
cat > "$D13/docs/traceability.md" <<'EOF'
| REQ | PRD 章节 | 设计页面 | 代码 | TC | 状态 |
|---|---|---|---|---|---|
| REQ-001 | §3 | P-01 | `src/app.py:run` | TC-001 | 完成 |
EOF
cat > "$D13/docs/05-test-plan.md" <<'EOF'
| TC 编号 | 关联 REQ | 类型 | 前置条件 | 步骤 | 预期 | 执行结果 |
|---|---|---|---|---|---|---|
| TC-001 | REQ-001 | 自动化 | 无 | 运行 | 成功 | 通过 |
EOF
printf '# REQ-001\ndef run(): pass\n' > "$D13/src/app.py"
printf '# TC-001\ndef test_TC_001(): pass\n' > "$D13/tests/test_app.py"
run_case "兼容通用单目录 src/ + tests/ 且检查 8 自动 SKIP" 0 "$D13" -- \
  "[PASS] 检查 1" "[PASS] 检查 5" "[PASS] 检查 6" "[PASS] 检查 7" "[SKIP] 检查 8"

echo "------------------------------------------"
echo "自测汇总：共 ${TOTAL_CASES} 个用例，通过 ${PASSED_CASES} 个，失败 ${FAILED_CASES} 个。"

if [ "$FAILED_CASES" -gt 0 ]; then
  echo "结果：❌ check.sh 自测存在失败项。"
  exit 1
else
  echo "结果：✅ check.sh 自测全部通过。"
  exit 0
fi
