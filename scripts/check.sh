#!/usr/bin/env bash
# Skill King 定制版大厂规范一致性校验脚本（可直接放入 CI）
# 用法：scripts/check.sh [-n <N>] [--since <REV>] [--verify-openapi-gen] [-r <DIR>] [项目根目录]
# 兼容 macOS 默认 bash 3.2 与 Linux bash，核心校验零外部依赖。

set -euo pipefail

MAX_COMMITS=20
SINCE_REV=""
SINCE_EXPLICIT=0
VERIFY_OPENAPI_GEN=0
PROJECT_ROOT="."

usage() {
  cat <<'EOF'
用法：
  scripts/check.sh [-n <N>] [--since <REV>] [--verify-openapi-gen] [-r <DIR>] [项目根目录]

选项：
  -n, --commits <N>       未启用 --since 时校验最近 N 个非合并提交（默认：20）
  --since <REV>           仅校验 <REV>..HEAD 范围内的非合并提交（豁免历史提交）；
                          未指定时若项目根存在 .check-since，自动读取其中的基线提交
  --verify-openapi-gen    若本机存在生成器工具，额外执行 OpenAPI 实时生成比对
  -r, --root <DIR>        指定项目根目录（默认：当前目录）
  -h, --help              显示本帮助信息

校验项（所有 Markdown 表格均按表头名称定位列，不依赖列顺序）：
  1. PRD 追溯：docs/01-prd.md 中每个有效 REQ 均出现在 docs/traceability.md 且至少关联 1 个有效 TC
  2. 用例反向：docs/05-test-plan.md 中每个有效 TC 引用的 REQ 均在 PRD 中存在且有效
  3. 变更状态：docs/changes/CR-*.md 的状态字段合法（待确认 / 已同意 / 已完成 / 已拒绝）
  4. 提交规范：基线之后（或最近 N 个）非合并提交均带 REQ/CR/BUG/ADR 编号，或为 chore/docs 类型
  5. 代码追溯：traceability.md 中“代码”列引用的多端源码路径（及可选符号）必须存在
  6. 测试追溯：05-test-plan.md 中每个有效 TC 在多端测试中有对应 TC-xxx 标识或标明“手工”
  7. 代码标注：多端源码中出现的 REQ 编号必须为 PRD 有效需求（引用废弃需求时报 WARN）
  8. 专属检查：OpenAPI 契约与 Go/TS 生成物一致性 + DOCS.md 死链与漏登检查

退出码：
  0  全部检查通过（含 SKIP / WARN）
  1  存在至少一项失败
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    -n|--commits)
      if [ "$#" -lt 2 ]; then
        echo "错误：$1 需要指定正整数参数" >&2
        exit 1
      fi
      MAX_COMMITS="$2"
      shift 2
      ;;
    --since)
      if [ "$#" -lt 2 ]; then
        echo "错误：$1 需要指定 Git 提交或引用" >&2
        exit 1
      fi
      SINCE_REV="$2"
      SINCE_EXPLICIT=1
      shift 2
      ;;
    --verify-openapi-gen)
      VERIFY_OPENAPI_GEN=1
      shift
      ;;
    -r|--root)
      if [ "$#" -lt 2 ]; then
        echo "错误：$1 需要指定目录路径" >&2
        exit 1
      fi
      PROJECT_ROOT="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      echo "错误：未知参数 $1" >&2
      usage >&2
      exit 1
      ;;
    *)
      PROJECT_ROOT="$1"
      shift
      ;;
  esac
done

case "$MAX_COMMITS" in
  ''|*[!0-9]*)
    echo "错误：提交数量必须是正整数，当前为 '$MAX_COMMITS'" >&2
    exit 1
    ;;
esac

if [ ! -d "$PROJECT_ROOT" ]; then
  echo "错误：项目目录不存在：$PROJECT_ROOT" >&2
  exit 1
fi

ROOT_ABS="$(cd "$PROJECT_ROOT" && pwd)"
PRD_FILE="$ROOT_ABS/docs/01-prd.md"
TRACE_FILE="$ROOT_ABS/docs/traceability.md"
TEST_FILE="$ROOT_ABS/docs/05-test-plan.md"
CHANGES_DIR="$ROOT_ABS/docs/changes"
OPENAPI_FILE="$ROOT_ABS/api/openapi.yaml"
GO_GEN_FILE="$ROOT_ABS/internal/httpserver/openapi/types.gen.go"
TS_GEN_FILE="$ROOT_ABS/frontend/src/api/generated.ts"
DOCS_INDEX_FILE="$ROOT_ABS/DOCS.md"

# 若未显式传入 --since，尝试从 .check-since 读取默认基线提交
if [ "$SINCE_EXPLICIT" -eq 0 ] && [ -f "$ROOT_ABS/.check-since" ]; then
  default_since="$(awk '/^[[:space:]]*#/ || /^[[:space:]]*$/ { next } { gsub(/^[[:space:]]+|[[:space:]]+$/, "", $0); print $0; exit }' "$ROOT_ABS/.check-since")"
  if [ -n "$default_since" ]; then
    SINCE_REV="$default_since"
  fi
fi

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

# 去除 Markdown 中的代码块（```...```）与 HTML 注释（<!--...-->，含多行）
strip_md() {
  awk '
    BEGIN { in_code = 0; in_comment = 0 }
    /^[[:space:]]*```/ {
      in_code = !in_code
      next
    }
    in_code { next }
    {
      line = $0
      while (1) {
        if (in_comment) {
          end_idx = index(line, "-->")
          if (end_idx > 0) {
            line = substr(line, end_idx + 3)
            in_comment = 0
          } else {
            line = ""
            break
          }
        } else {
          start_idx = index(line, "<!--")
          if (start_idx > 0) {
            before = substr(line, 1, start_idx - 1)
            rest = substr(line, start_idx + 4)
            end_idx = index(rest, "-->")
            if (end_idx > 0) {
              line = before substr(rest, end_idx + 3)
            } else {
              line = before
              in_comment = 1
              break
            }
          } else {
            break
          }
        }
      }
      print line
    }
  ' "$1"
}

# 列出指定目录下所有普通文件相对路径（相对于该目录），自动排除隐藏、缓存、依赖与构建目录
list_rel_files() {
  local dir="$1"
  if [ ! -d "$dir" ]; then
    return 0
  fi
  (
    cd "$dir"
    find . -type f \
      ! -name '.*' \
      ! -path './.*/*' \
      ! -path '*/.*/*' \
      ! -path './__pycache__/*' \
      ! -path '*/__pycache__/*' \
      ! -path './node_modules/*' \
      ! -path '*/node_modules/*' \
      ! -path './dist/*' \
      ! -path '*/dist/*' \
      ! -path './.build/*' \
      ! -path '*/.build/*' \
      ! -name '*.pyc' 2>/dev/null \
    | sed 's|^\./||' \
    | LC_ALL=C sort
  )
}

# 搜集多端源码文件列表（输出相对于 ROOT_ABS 的路径，排除测试与 OpenAPI 自动生成物）
collect_source_files() {
  local out_file="$1"
  : > "$out_file"
  local candidate_dirs=""
  local has_multi=0
  local d
  for d in cmd internal api frontend/src macos/Sources; do
    if [ -d "$ROOT_ABS/$d" ]; then
      has_multi=1
      candidate_dirs="${candidate_dirs}${d}
"
    fi
  done
  if [ "$has_multi" -eq 0 ] && [ -d "$ROOT_ABS/src" ]; then
    candidate_dirs="src
"
  fi
  while IFS= read -r rel_dir; do
    [ -z "$rel_dir" ] && continue
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      full_rel="$rel_dir/$rel_f"
      case "$full_rel" in
        *_test.go|*.spec.ts|*.spec.tsx|*.test.ts|*.test.js|*.test.mjs)
          continue
          ;;
        */__tests__/*|*/test-results/*)
          continue
          ;;
        internal/httpserver/openapi/types.gen.go|frontend/src/api/generated.ts)
          continue
          ;;
        api/README.md)
          continue
          ;;
      esac
      printf '%s\n' "$full_rel" >> "$out_file"
    done < <(list_rel_files "$ROOT_ABS/$rel_dir")
  done <<< "$candidate_dirs"
  if [ -s "$out_file" ]; then
    LC_ALL=C sort -u "$out_file" -o "$out_file"
  fi
}

# 搜集多端测试文件列表（输出相对于 ROOT_ABS 的路径）
collect_test_files() {
  local out_file="$1"
  : > "$out_file"

  # 1) 通用脚手架 tests/ 目录（如存在）
  if [ -d "$ROOT_ABS/tests" ]; then
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      printf 'tests/%s\n' "$rel_f" >> "$out_file"
    done < <(list_rel_files "$ROOT_ABS/tests")
  fi

  # 2) Go 测试：cmd / internal / api 下的 *_test.go
  local d
  for d in cmd internal api; do
    if [ -d "$ROOT_ABS/$d" ]; then
      while IFS= read -r rel_f; do
        [ -z "$rel_f" ] && continue
        case "$rel_f" in
          *_test.go) printf '%s/%s\n' "$d" "$rel_f" >> "$out_file" ;;
        esac
      done < <(list_rel_files "$ROOT_ABS/$d")
    fi
  done

  # 3) Frontend Vitest & Playwright E2E
  if [ -d "$ROOT_ABS/frontend/src" ]; then
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      case "$rel_f" in
        *.spec.ts|*.spec.tsx|*.test.ts|*.test.tsx)
          printf 'frontend/src/%s\n' "$rel_f" >> "$out_file"
          ;;
      esac
    done < <(list_rel_files "$ROOT_ABS/frontend/src")
  fi
  if [ -d "$ROOT_ABS/frontend/e2e" ]; then
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      case "$rel_f" in
        *.spec.ts|*.test.ts)
          printf 'frontend/e2e/%s\n' "$rel_f" >> "$out_file"
          ;;
      esac
    done < <(list_rel_files "$ROOT_ABS/frontend/e2e")
  fi

  # 4) macOS Swift 测试
  if [ -d "$ROOT_ABS/macos/Tests" ]; then
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      case "$rel_f" in
        *.swift) printf 'macos/Tests/%s\n' "$rel_f" >> "$out_file" ;;
      esac
    done < <(list_rel_files "$ROOT_ABS/macos/Tests")
  fi

  # 5) 隔离沙盒冒烟与脚本单测
  if [ -f "$ROOT_ABS/scripts/smoke-test.sh" ]; then
    printf 'scripts/smoke-test.sh\n' >> "$out_file"
  fi
  if [ -d "$ROOT_ABS/scripts" ]; then
    while IFS= read -r rel_f; do
      [ -z "$rel_f" ] && continue
      case "$rel_f" in
        *.test.mjs|*.test.js|*.test.sh)
          printf 'scripts/%s\n' "$rel_f" >> "$out_file"
          ;;
      esac
    done < <(list_rel_files "$ROOT_ABS/scripts")
  fi

  if [ -s "$out_file" ]; then
    LC_ALL=C sort -u "$out_file" -o "$out_file"
  fi
}

escape_ere() {
  printf '%s' "$1" | sed 's/[][\\.^$*+?(){}|]/\\&/g'
}

# 公共 awk 函数库：安全处理 Markdown 表格拆分、表头归一化与嵌套括号去除（兼容 BSD awk 与 GNU awk）
AWK_MD_LIB='
function trim(s) {
  gsub(/^[[:space:]]+|[[:space:]]+$/, "", s)
  return s
}
function strip_paren_pair(s, open_p, close_p,    ol, cl, depth, out, rest, nopen, nclose) {
  ol = length(open_p)
  cl = length(close_p)
  out = ""
  depth = 0
  rest = s
  while (length(rest) > 0) {
    nopen = index(rest, open_p)
    nclose = index(rest, close_p)
    if (depth == 0) {
      if (nopen == 0) {
        out = out rest
        break
      }
      out = out substr(rest, 1, nopen - 1)
      rest = substr(rest, nopen + ol)
      depth = 1
    } else {
      if (nclose == 0) {
        break
      }
      if (nopen > 0 && nopen < nclose) {
        depth++
        rest = substr(rest, nopen + ol)
      } else {
        depth--
        rest = substr(rest, nclose + cl)
      }
    }
  }
  return out
}
function norm_header(s) {
  s = strip_paren_pair(s, "（", "）")
  s = strip_paren_pair(s, "(", ")")
  gsub(/`/, "", s)
  gsub(/\*/, "", s)
  gsub(/[[:space:]]+/, "", s)
  gsub(/　/, "", s)
  return tolower(s)
}
function clean_id_cell(s) {
  s = trim(s)
  gsub(/`/, "", s)
  gsub(/\*/, "", s)
  gsub(/~/, "", s)
  return trim(s)
}
function split_md_row(line, cells,    s, n, i) {
  s = trim(line)
  if (substr(s, 1, 1) == "|") s = substr(s, 2)
  if (length(s) > 0 && substr(s, length(s), 1) == "|") {
    if (length(s) < 2 || substr(s, length(s) - 1, 1) != "\\") {
      s = substr(s, 1, length(s) - 1)
    }
  }
  gsub(/\\\|/, "\034", s)
  n = split(s, cells, "|")
  for (i = 1; i <= n; i++) {
    gsub(/\034/, "|", cells[i])
    cells[i] = trim(cells[i])
  }
  return n
}
function is_sep_row(line,    cells, n, i, c, has_dash) {
  if (line !~ /^[[:space:]]*\|/) return 0
  n = split_md_row(line, cells)
  if (n == 0) return 0
  has_dash = 0
  for (i = 1; i <= n; i++) {
    c = cells[i]
    if (c == "") continue
    if (c !~ /^:?-+:?$/) return 0
    if (index(c, "-") > 0) has_dash = 1
  }
  return has_dash
}
function is_version_table(headers, ncol,    i, h, has_ver, has_date, has_chg) {
  has_ver = 0; has_date = 0; has_chg = 0
  for (i = 1; i <= ncol; i++) {
    h = headers[i]
    if (h == "版本" || h == "version") has_ver = 1
    if (h == "日期" || h == "date") has_date = 1
    if (index(h, "变更内容") > 0 || index(h, "改动") > 0 || h == "changelog") has_chg = 1
  }
  return (has_ver && (has_date || has_chg))
}
'

TOTAL_FAILURES=0
CHECK_PASSED=0
CHECK_FAILED=0
CHECK_SKIPPED=0
CHECK_WARNINGS=0

echo "=========================================="
echo "Skill King 大厂规范一致性校验（scripts/check.sh）"
echo "项目目录：$ROOT_ABS"
if [ -n "$SINCE_REV" ]; then
  echo "提交基线：--since $SINCE_REV"
fi
echo "=========================================="

# 预收集多端源码与测试文件
SRC_FILE_LIST="$TMP_DIR/src_files.txt"
TEST_FILE_LIST="$TMP_DIR/test_files.txt"
collect_source_files "$SRC_FILE_LIST"
collect_test_files "$TEST_FILE_LIST"

# ------------------------------------------------------------------
# 预解析：PRD / traceability / 05-test-plan（全部按表头名称定位列）
# ------------------------------------------------------------------
PRD_ACTIVE="$TMP_DIR/prd_active.txt"
PRD_DEPRECATED="$TMP_DIR/prd_deprecated.txt"
PRD_ALL="$TMP_DIR/prd_all.txt"
PRD_DUP="$TMP_DIR/prd_dup.txt"
PRD_SCHEMA_ERR="$TMP_DIR/prd_schema_err.txt"

TRACE_REQS="$TMP_DIR/trace_reqs.txt"         # REQ_ID \t TC_LIST \t CODE_CELL \t STATUS_CELL
TRACE_META="$TMP_DIR/trace_meta.txt"         # has_code_col=0|1
TRACE_SCHEMA_ERR="$TMP_DIR/trace_schema_err.txt"

TEST_TC_REQS="$TMP_DIR/test_tc_reqs.txt"     # TC_ID \t STATUS_FLAG(active|deprecated) \t REQ_LIST \t TYPE_CELL
TEST_META="$TMP_DIR/test_meta.txt"           # has_type_col=0|1
TEST_SCHEMA_ERR="$TMP_DIR/test_schema_err.txt"

: > "$PRD_ACTIVE"
: > "$PRD_DEPRECATED"
: > "$PRD_ALL"
: > "$PRD_DUP"
: > "$PRD_SCHEMA_ERR"
: > "$TRACE_REQS"
: > "$TRACE_META"
: > "$TRACE_SCHEMA_ERR"
: > "$TEST_TC_REQS"
: > "$TEST_META"
: > "$TEST_SCHEMA_ERR"

missing_core=0
for req_file in "$PRD_FILE" "$TRACE_FILE" "$TEST_FILE"; do
  if [ ! -f "$req_file" ]; then
    echo "[FAIL] 缺少核心文档：${req_file#"$ROOT_ABS/"}"
    missing_core=1
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  fi
done

if [ "$missing_core" -eq 0 ]; then
  # 1) 解析 docs/01-prd.md
  strip_md "$PRD_FILE" | awk \
    -v f_act="$PRD_ACTIVE" \
    -v f_dep="$PRD_DEPRECATED" \
    -v f_all="$PRD_ALL" \
    -v f_dup="$PRD_DUP" \
    -v f_err="$PRD_SCHEMA_ERR" \
    "$AWK_MD_LIB"'
    function match_prd_id_col(h) {
      if (h == "id" || h == "req" || h == "reqid" || h == "req编号" || h == "需求编号" || h == "需求id" || h == "requirement" || h == "requirementid") return 2
      if (h == "编号") return 1
      return 0
    }
    function match_prd_status_col(h) {
      if (h == "状态" || h == "需求状态" || h == "当前状态" || h == "status" || h == "state") return 2
      if (index(h, "状态") > 0 && index(h, "结论") == 0) return 1
      return 0
    }
    function flush_table(    i, r, n, cells, id_col, st_col, best_id, best_st, h, sc, is_us, is_q, has_desc, has_ac, has_prio, has_req_row, score) {
      if (!in_table) return
      in_table = 0
      if (is_version_table(hdr_norm, hdr_ncol)) return

      id_col = 0; best_id = 0
      st_col = 0; best_st = 0
      is_us = 0; is_q = 0; has_desc = 0; has_ac = 0; has_prio = 0
      for (i = 1; i <= hdr_ncol; i++) {
        h = hdr_norm[i]
        if (index(h, "用户故事") > 0 || index(h, "userstory") > 0) is_us = 1
        if (index(h, "待定问题") > 0 || index(h, "备选方案") > 0 || index(h, "决策人") > 0) is_q = 1
        if (h == "需求" || index(h, "需求描述") > 0 || index(h, "需求名称") > 0 || index(h, "功能描述") > 0) has_desc = 1
        if (index(h, "验收标准") > 0 || index(h, "acceptance") > 0) has_ac = 1
        if (index(h, "优先级") > 0 || h == "priority") has_prio = 1

        sc = match_prd_id_col(h)
        if (sc > best_id) { best_id = sc; id_col = i }
        sc = match_prd_status_col(h)
        if (sc > best_st) { best_st = sc; st_col = i }
      }
      if (is_us || is_q) return

      has_req_row = 0
      for (r = 1; r <= row_count; r++) {
        n = split_md_row(rows[r], cells)
        if (id_col > 0 && id_col <= n) {
          if (clean_id_cell(cells[id_col]) ~ /^REQ-[0-9]+$/) {
            has_req_row = 1
            break
          }
        } else {
          for (i = 1; i <= n; i++) {
            if (clean_id_cell(cells[i]) ~ /^REQ-[0-9]+$/) {
              has_req_row = 1
              break
            }
          }
          if (has_req_row) break
        }
      }

      score = 0
      if (has_req_row) score += 10
      if (has_desc) score += 4
      if (has_ac) score += 4
      if (has_prio) score += 3
      if (index(tbl_heading, "需求清单") > 0 || index(tbl_heading, "功能需求") > 0 || index(tolower(tbl_heading), "requirement") > 0) score += 5
      if (best_id == 2) score += 2
      if (best_st > 0) score += 1

      if (score < 4) return

      if (score > chosen_score) {
        chosen_score = score
        chosen_found = 1
        chosen_id_col = id_col
        chosen_st_col = st_col
        chosen_row_count = row_count
        for (r = 1; r <= row_count; r++) chosen_rows[r] = rows[r]
      }
    }
    BEGIN {
      in_table = 0; prev_table_line = ""; heading = ""
      chosen_found = 0; chosen_score = -1; chosen_row_count = 0
    }
    /^[[:space:]]*#+[[:space:]]+/ {
      flush_table()
      prev_table_line = ""
      heading = $0
      next
    }
    /^[[:space:]]*\|/ {
      if (in_table) {
        row_count++
        rows[row_count] = $0
      } else if (prev_table_line != "" && is_sep_row($0)) {
        hdr_ncol = split_md_row(prev_table_line, hdr_raw)
        for (i = 1; i <= hdr_ncol; i++) hdr_norm[i] = norm_header(hdr_raw[i])
        in_table = 1
        row_count = 0
        tbl_heading = heading
        prev_table_line = ""
      } else {
        prev_table_line = $0
      }
      next
    }
    {
      flush_table()
      prev_table_line = ""
    }
    END {
      flush_table()
      if (!chosen_found) {
        print "docs/01-prd.md 未找到需求清单表格（需包含 REQ/ID 列与状态列）" >> f_err
        exit
      }
      if (chosen_id_col == 0) {
        print "docs/01-prd.md 需求清单表缺少必需列：REQ/ID（支持表头：ID / REQ / REQ 编号 / 需求编号）" >> f_err
      }
      if (chosen_st_col == 0) {
        print "docs/01-prd.md 需求清单表缺少必需列：状态（支持表头：状态 / 需求状态 / Status）" >> f_err
      }
      if (chosen_id_col == 0 || chosen_st_col == 0) exit

      for (r = 1; r <= chosen_row_count; r++) {
        n = split_md_row(chosen_rows[r], cells)
        id_val = (chosen_id_col <= n) ? clean_id_cell(cells[chosen_id_col]) : ""
        if (id_val ~ /^REQ-[0-9]+$/) {
          st_val = (chosen_st_col <= n) ? cells[chosen_st_col] : ""
          if (seen[id_val]) {
            print id_val >> f_dup
          } else {
            seen[id_val] = 1
            print id_val >> f_all
            if (index(st_val, "废弃") > 0) {
              print id_val >> f_dep
            } else {
              print id_val >> f_act
            }
          }
        }
      }
    }
  '

  # 2) 解析 docs/traceability.md
  strip_md "$TRACE_FILE" | awk \
    -v f_out="$TRACE_REQS" \
    -v f_meta="$TRACE_META" \
    -v f_err="$TRACE_SCHEMA_ERR" \
    "$AWK_MD_LIB"'
    function match_trace_req_col(h) {
      if (h == "req" || h == "req编号" || h == "reqid" || h == "需求编号" || h == "需求id" || h == "id") return 2
      if (h == "需求" || h == "requirement") return 1
      return 0
    }
    function match_trace_tc_col(h) {
      if (h == "tc" || h == "tc编号" || h == "tcid" || h == "关联tc" || h == "测试用例" || h == "用例" || h == "用例编号" || h == "testcase" || h == "testcases" || h == "tests") return 2
      if (index(h, "tc") > 0 && index(h, "req") == 0) return 1
      return 0
    }
    function match_trace_code_col(h) {
      if (h == "代码" || h == "代码路径" || h == "代码模块" || h == "code") return 3
      if (index(h, "代码") > 0) return 2
      if (index(h, "模块") > 0 || index(h, "实现") > 0 || index(h, "源码") > 0 || index(h, "code") > 0 || index(h, "module") > 0 || index(h, "impl") > 0) return 1
      return 0
    }
    function match_trace_status_col(h) {
      if (h == "状态" || h == "当前状态" || h == "status" || h == "state") return 2
      if (index(h, "状态") > 0) return 1
      return 0
    }
    function flush_table(    i, r, n, cells, req_col, tc_col, code_col, st_col, best_req, best_tc, best_code, best_st, h, sc, score, has_req_row) {
      if (!in_table) return
      in_table = 0
      if (is_version_table(hdr_norm, hdr_ncol)) return

      req_col = 0; best_req = 0
      tc_col = 0; best_tc = 0
      code_col = 0; best_code = 0
      st_col = 0; best_st = 0
      for (i = 1; i <= hdr_ncol; i++) {
        h = hdr_norm[i]
        sc = match_trace_req_col(h);    if (sc > best_req)  { best_req = sc;  req_col = i }
        sc = match_trace_tc_col(h);     if (sc > best_tc)   { best_tc = sc;   tc_col = i }
        sc = match_trace_code_col(h);   if (sc > best_code) { best_code = sc; code_col = i }
        sc = match_trace_status_col(h); if (sc > best_st)   { best_st = sc;   st_col = i }
      }

      has_req_row = 0
      for (r = 1; r <= row_count; r++) {
        n = split_md_row(rows[r], cells)
        for (i = 1; i <= n; i++) {
          if (clean_id_cell(cells[i]) ~ /^REQ-[0-9]+$/) {
            has_req_row = 1
            break
          }
        }
        if (has_req_row) break
      }

      score = 1
      if (has_req_row) score += 10
      if (req_col > 0) score += 4
      if (tc_col > 0) score += 4
      if (code_col > 0) score += 2
      if (index(tbl_heading, "追溯") > 0 || index(tbl_heading, "矩阵") > 0 || index(tolower(tbl_heading), "trace") > 0) score += 5

      if (score > chosen_score) {
        chosen_score = score
        chosen_found = 1
        chosen_req_col = req_col
        chosen_tc_col = tc_col
        chosen_code_col = code_col
        chosen_st_col = st_col
        chosen_row_count = row_count
        for (r = 1; r <= row_count; r++) chosen_rows[r] = rows[r]
      }
    }
    BEGIN {
      in_table = 0; prev_table_line = ""; heading = ""
      chosen_found = 0; chosen_score = -1; chosen_row_count = 0
    }
    /^[[:space:]]*#+[[:space:]]+/ {
      flush_table()
      prev_table_line = ""
      heading = $0
      next
    }
    /^[[:space:]]*\|/ {
      if (in_table) {
        row_count++
        rows[row_count] = $0
      } else if (prev_table_line != "" && is_sep_row($0)) {
        hdr_ncol = split_md_row(prev_table_line, hdr_raw)
        for (i = 1; i <= hdr_ncol; i++) hdr_norm[i] = norm_header(hdr_raw[i])
        in_table = 1
        row_count = 0
        tbl_heading = heading
        prev_table_line = ""
      } else {
        prev_table_line = $0
      }
      next
    }
    {
      flush_table()
      prev_table_line = ""
    }
    END {
      flush_table()
      if (!chosen_found) {
        print "docs/traceability.md 未找到追溯总表（需包含 REQ、TC 与代码列）" >> f_err
        print "has_code_col=0" > f_meta
        exit
      }
      print "has_code_col=" (chosen_code_col > 0 ? 1 : 0) > f_meta
      if (chosen_req_col == 0) {
        print "docs/traceability.md 追溯表缺少必需列：REQ（支持表头：REQ / ID / REQ 编号 / 需求编号）" >> f_err
      }
      if (chosen_tc_col == 0) {
        print "docs/traceability.md 追溯表缺少必需列：TC（支持表头：TC / 关联 TC / 测试用例 / 用例编号）" >> f_err
      }
      if (chosen_req_col == 0 || chosen_tc_col == 0) exit

      for (r = 1; r <= chosen_row_count; r++) {
        n = split_md_row(chosen_rows[r], cells)
        id_val = (chosen_req_col <= n) ? clean_id_cell(cells[chosen_req_col]) : ""
        if (id_val ~ /^REQ-[0-9]+$/) {
          tc_cell = (chosen_tc_col <= n) ? cells[chosen_tc_col] : ""
          code_cell = (chosen_code_col > 0 && chosen_code_col <= n) ? cells[chosen_code_col] : ""
          st_cell = (chosen_st_col > 0 && chosen_st_col <= n) ? cells[chosen_st_col] : ""
          gsub(/\t/, " ", code_cell)
          gsub(/\t/, " ", st_cell)
          tcs = ""
          rest = tc_cell
          while (match(rest, /TC-[0-9]+/)) {
            tok = substr(rest, RSTART, RLENGTH)
            tcs = (tcs == "" ? tok : tcs " " tok)
            rest = substr(rest, RSTART + RLENGTH)
          }
          print id_val "\t" tcs "\t" code_cell "\t" st_cell >> f_out
        }
      }
    }
  '

  # 3) 解析 docs/05-test-plan.md
  strip_md "$TEST_FILE" | awk \
    -v f_out="$TEST_TC_REQS" \
    -v f_meta="$TEST_META" \
    -v f_err="$TEST_SCHEMA_ERR" \
    "$AWK_MD_LIB"'
    function match_tc_id_col(h) {
      if (h == "tc" || h == "tc编号" || h == "tcid" || h == "用例编号" || h == "测试编号" || h == "用例id" || h == "测试用例编号") return 3
      if (h == "id") return 2
      if (h == "编号") return 1
      return 0
    }
    function match_tc_req_col(h) {
      if (h == "关联req" || h == "关联需求" || h == "req" || h == "req编号" || h == "需求编号" || h == "对应req" || h == "覆盖req" || h == "requirement" || h == "requirements") return 3
      if (h == "关联" || (index(h, "req") > 0 && index(h, "tc") == 0)) return 2
      if (index(h, "需求") > 0) return 1
      return 0
    }
    function match_tc_status_col(h) {
      if (h == "执行结果" || h == "结果" || h == "状态" || h == "测试结果" || h == "用例状态" || h == "result" || h == "status" || h == "state") return 2
      if (index(h, "结果") > 0 || index(h, "状态") > 0) return 1
      return 0
    }
    function match_tc_type_col(h) {
      if (h == "类型" || h == "方式" || h == "类型/方式" || h == "方式/类型" || h == "测试类型" || h == "执行方式" || h == "验证方式" || h == "type" || h == "mode" || h == "method") return 2
      if (index(h, "类型") > 0 || index(h, "方式") > 0 || index(h, "自动化") > 0) return 1
      return 0
    }
    function flush_table(    i, r, n, cells, tc_col, req_col, st_col, type_col, best_tc, best_req, best_st, best_type, h, sc, is_bug, is_strat, has_tc_row, has_steps, score) {
      if (!in_table) return
      in_table = 0
      if (is_version_table(hdr_norm, hdr_ncol)) return

      is_bug = 0; is_strat = 0; has_steps = 0
      tc_col = 0; best_tc = 0
      req_col = 0; best_req = 0
      st_col = 0; best_st = 0
      type_col = 0; best_type = 0
      for (i = 1; i <= hdr_ncol; i++) {
        h = hdr_norm[i]
        if (index(h, "bug") > 0 || index(h, "缺陷") > 0 || index(h, "严重级别") > 0) is_bug = 1
        if (index(h, "覆盖范围") > 0 || index(h, "达标阈值") > 0 || index(h, "执行时机") > 0) is_strat = 1
        if (index(h, "前置条件") > 0 || index(h, "操作步骤") > 0 || index(h, "步骤") > 0 || index(h, "预期") > 0) has_steps = 1

        sc = match_tc_id_col(h);     if (sc > best_tc)   { best_tc = sc;   tc_col = i }
        sc = match_tc_req_col(h);    if (sc > best_req)  { best_req = sc;  req_col = i }
        sc = match_tc_status_col(h); if (sc > best_st)   { best_st = sc;   st_col = i }
        sc = match_tc_type_col(h);   if (sc > best_type) { best_type = sc; type_col = i }
      }
      if (is_bug || is_strat) return

      has_tc_row = 0
      for (r = 1; r <= row_count; r++) {
        n = split_md_row(rows[r], cells)
        for (i = 1; i <= n; i++) {
          if (clean_id_cell(cells[i]) ~ /^TC-[0-9]+$/) {
            has_tc_row = 1
            break
          }
        }
        if (has_tc_row) break
      }

      score = 0
      if (has_tc_row) score += 10
      if (best_tc >= 2) score += 5
      if (req_col > 0) score += 3
      if (has_steps) score += 3
      if (index(tbl_heading, "测试用例") > 0 || index(tbl_heading, "用例清单") > 0 || index(tolower(tbl_heading), "test case") > 0) score += 5
      if (score < 4) return

      if (score > chosen_score) {
        chosen_score = score
        chosen_found = 1
        chosen_tc_col = tc_col
        chosen_req_col = req_col
        chosen_st_col = st_col
        chosen_type_col = type_col
        chosen_row_count = row_count
        for (r = 1; r <= row_count; r++) chosen_rows[r] = rows[r]
      }
    }
    BEGIN {
      in_table = 0; prev_table_line = ""; heading = ""
      chosen_found = 0; chosen_score = -1; chosen_row_count = 0
    }
    /^[[:space:]]*#+[[:space:]]+/ {
      flush_table()
      prev_table_line = ""
      heading = $0
      next
    }
    /^[[:space:]]*\|/ {
      if (in_table) {
        row_count++
        rows[row_count] = $0
      } else if (prev_table_line != "" && is_sep_row($0)) {
        hdr_ncol = split_md_row(prev_table_line, hdr_raw)
        for (i = 1; i <= hdr_ncol; i++) hdr_norm[i] = norm_header(hdr_raw[i])
        in_table = 1
        row_count = 0
        tbl_heading = heading
        prev_table_line = ""
      } else {
        prev_table_line = $0
      }
      next
    }
    {
      flush_table()
      prev_table_line = ""
    }
    END {
      flush_table()
      if (!chosen_found) {
        print "docs/05-test-plan.md 未找到测试用例清单表格（需包含 TC、关联 REQ 与状态/执行结果列）" >> f_err
        print "has_type_col=0" > f_meta
        exit
      }
      print "has_type_col=" (chosen_type_col > 0 ? 1 : 0) > f_meta
      if (chosen_tc_col == 0) {
        print "docs/05-test-plan.md 测试用例表缺少必需列：TC（支持表头：TC / TC 编号 / 用例编号 / ID）" >> f_err
      }
      if (chosen_req_col == 0) {
        print "docs/05-test-plan.md 测试用例表缺少必需列：关联 REQ（支持表头：关联 REQ / REQ / 关联需求 / 需求编号）" >> f_err
      }
      if (chosen_st_col == 0) {
        print "docs/05-test-plan.md 测试用例表缺少必需列：状态/执行结果（支持表头：执行结果 / 状态 / 结果 / Status）" >> f_err
      }
      if (chosen_tc_col == 0 || chosen_req_col == 0 || chosen_st_col == 0) exit

      for (r = 1; r <= chosen_row_count; r++) {
        n = split_md_row(chosen_rows[r], cells)
        tc_id = (chosen_tc_col <= n) ? clean_id_cell(cells[chosen_tc_col]) : ""
        if (tc_id ~ /^TC-[0-9]+$/) {
          req_cell = (chosen_req_col <= n) ? cells[chosen_req_col] : ""
          st_cell = (chosen_st_col <= n) ? cells[chosen_st_col] : ""
          type_cell = (chosen_type_col > 0 && chosen_type_col <= n) ? cells[chosen_type_col] : ""
          gsub(/\t/, " ", type_cell)
          flag = (index(st_cell, "废弃") > 0) ? "deprecated" : "active"
          reqs = ""
          rest = req_cell
          while (match(rest, /REQ-[0-9]+/)) {
            tok = substr(rest, RSTART, RLENGTH)
            reqs = (reqs == "" ? tok : reqs " " tok)
            rest = substr(rest, RSTART + RLENGTH)
          }
          print tc_id "\t" flag "\t" reqs "\t" type_cell >> f_out
        }
      }
    }
  '
fi

has_trace_code_col=0
if [ -f "$TRACE_META" ] && grep -q '^has_code_col=1$' "$TRACE_META" 2>/dev/null; then
  has_trace_code_col=1
fi
has_test_type_col=0
if [ -f "$TEST_META" ] && grep -q '^has_type_col=1$' "$TEST_META" 2>/dev/null; then
  has_test_type_col=1
fi

# ------------------------------------------------------------------
# 检查 1：PRD 有效 REQ 都在 traceability.md 中出现且至少关联一个有效 TC
# ------------------------------------------------------------------
c1_errors="$TMP_DIR/c1_errors.txt"
: > "$c1_errors"

if [ "$missing_core" -eq 1 ]; then
  echo "核心文档缺失，无法执行需求追溯校验" >> "$c1_errors"
else
  cat "$PRD_SCHEMA_ERR" "$TRACE_SCHEMA_ERR" "$TEST_SCHEMA_ERR" >> "$c1_errors"

  if [ ! -s "$c1_errors" ]; then
    if [ -s "$PRD_DUP" ]; then
      while IFS= read -r dup_id; do
        echo "docs/01-prd.md 中存在重复的需求编号：$dup_id" >> "$c1_errors"
      done < "$PRD_DUP"
    fi

    awk -F'\t' '
      FILENAME == ARGV[1] { active[$1] = 1; active_order[++na] = $1; next }
      FILENAME == ARGV[2] { prd_all[$1] = 1; next }
      FILENAME == ARGV[3] {
        trace_seen[$1] = 1
        trace_tcs[$1] = $2
        trace_order[++nt] = $1
        next
      }
      FILENAME == ARGV[4] {
        tc_id = $1
        tc_flag = $2
        tc_reqs = $3
        if (tc_flag == "active") {
          valid_tc[tc_id] = 1
          n = split(tc_reqs, arr, " ")
          for (i = 1; i <= n; i++) {
            if (arr[i] != "") {
              req_has_test_tc[arr[i]] = 1
              tc_covers_req[tc_id SUBSEP arr[i]] = 1
            }
          }
        }
        next
      }
      END {
        for (i = 1; i <= na; i++) {
          req = active_order[i]
          if (!trace_seen[req]) {
            print "有效需求 " req " 未出现在 docs/traceability.md 中"
          } else if (trace_tcs[req] == "") {
            print "docs/traceability.md 中有效需求 " req " 未关联任何 TC"
          } else {
            m = split(trace_tcs[req], tarr, " ")
            valid_linked = 0
            for (j = 1; j <= m; j++) {
              tc = tarr[j]
              if (tc == "") continue
              if (!valid_tc[tc]) {
                print "docs/traceability.md 中 " req " 引用的 " tc " 在 docs/05-test-plan.md 中不存在（或已废弃）"
              } else if (!tc_covers_req[tc SUBSEP req]) {
                print "docs/traceability.md 中 " req " 关联了 " tc "，但 docs/05-test-plan.md 中 " tc " 未引用 " req
              } else {
                valid_linked++
              }
            }
            if (valid_linked == 0) {
              print "有效需求 " req " 在 docs/traceability.md 中没有关联到任何有效存在的 TC"
            }
          }
          if (!req_has_test_tc[req]) {
            print "有效需求 " req " 在 docs/05-test-plan.md 中没有任何有效测试用例覆盖"
          }
        }
        for (i = 1; i <= nt; i++) {
          req = trace_order[i]
          if (!prd_all[req]) {
            print "docs/traceability.md 中包含 docs/01-prd.md 未定义的需求编号：" req
          }
        }
      }
    ' "$PRD_ACTIVE" "$PRD_ALL" "$TRACE_REQS" "$TEST_TC_REQS" >> "$c1_errors"
  fi
fi

active_req_count="$(wc -l < "$PRD_ACTIVE" | tr -d ' ')"
if [ -s "$c1_errors" ]; then
  echo "[FAIL] 检查 1 · PRD 有效 REQ 追溯与 TC 覆盖（有效 REQ：${active_req_count}）"
  while IFS= read -r err; do
    echo "       - $err"
  done < "$c1_errors"
  CHECK_FAILED=$((CHECK_FAILED + 1))
  TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
else
  if [ "$active_req_count" -eq 0 ]; then
    echo "[PASS] 检查 1 · PRD 有效 REQ 追溯与 TC 覆盖（提示：PRD 尚未填写 REQ）"
  else
    echo "[PASS] 检查 1 · PRD 有效 REQ 追溯与 TC 覆盖（${active_req_count} 条有效 REQ 全部在 traceability.md 登记且关联有效 TC）"
  fi
  CHECK_PASSED=$((CHECK_PASSED + 1))
fi

# ------------------------------------------------------------------
# 检查 2：05-test-plan.md 中每个 TC 引用的 REQ 都存在且有效
# ------------------------------------------------------------------
c2_errors="$TMP_DIR/c2_errors.txt"
: > "$c2_errors"

if [ "$missing_core" -eq 1 ]; then
  echo "核心文档缺失，无法执行测试用例反向校验" >> "$c2_errors"
elif [ -s "$PRD_SCHEMA_ERR" ] || [ -s "$TEST_SCHEMA_ERR" ]; then
  cat "$PRD_SCHEMA_ERR" "$TEST_SCHEMA_ERR" >> "$c2_errors"
else
  awk -F'\t' '
    FILENAME == ARGV[1] { active[$1] = 1; next }
    FILENAME == ARGV[2] { deprecated[$1] = 1; next }
    FILENAME == ARGV[3] {
      tc_id = $1
      tc_flag = $2
      tc_reqs = $3
      if (tc_flag != "active") next
      if (tc_reqs == "") {
        print "docs/05-test-plan.md 中 " tc_id " 未关联任何 REQ 编号"
        next
      }
      n = split(tc_reqs, arr, " ")
      for (i = 1; i <= n; i++) {
        req = arr[i]
        if (req == "") continue
        if (deprecated[req]) {
          print "docs/05-test-plan.md 中 " tc_id " 引用了已废弃的需求 " req "（请更新或将该 TC 标为已废弃）"
        } else if (!active[req]) {
          print "docs/05-test-plan.md 中 " tc_id " 引用的 " req " 在 docs/01-prd.md 中不存在"
        }
      }
    }
  ' "$PRD_ACTIVE" "$PRD_DEPRECATED" "$TEST_TC_REQS" >> "$c2_errors"
fi

active_tc_count="$(awk -F'\t' '$2 == "active" { c++ } END { print c + 0 }' "$TEST_TC_REQS")"
if [ -s "$c2_errors" ]; then
  echo "[FAIL] 检查 2 · 测试用例（05-test-plan）REQ 引用有效性（有效 TC：${active_tc_count}）"
  while IFS= read -r err; do
    echo "       - $err"
  done < "$c2_errors"
  CHECK_FAILED=$((CHECK_FAILED + 1))
  TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
else
  echo "[PASS] 检查 2 · 测试用例（05-test-plan）REQ 引用有效性（${active_tc_count} 条有效 TC 均指向有效 REQ）"
  CHECK_PASSED=$((CHECK_PASSED + 1))
fi

# ------------------------------------------------------------------
# 检查 3：CR 文件的状态字段合法
# ------------------------------------------------------------------
c3_errors="$TMP_DIR/c3_errors.txt"
: > "$c3_errors"
cr_count=0

if [ -d "$CHANGES_DIR" ]; then
  while IFS= read -r cr_file; do
    [ -z "$cr_file" ] && continue
    cr_count=$((cr_count + 1))
    rel_cr="${cr_file#"$ROOT_ABS/"}"
    status_val="$(strip_md "$cr_file" | awk '
      /状态[[:space:]]*(:|：)/ {
        line = $0
        sub(/^.*状态[[:space:]]*(:|：)[[:space:]]*/, "", line)
        sub(/([[:space:]]|｜|\|).*$/, "", line)
        gsub(/^[[:space:]]+|[[:space:]]+$/, "", line)
        print line
        exit
      }
    ')"
    if [ -z "$status_val" ]; then
      echo "$rel_cr 缺少“状态：”字段" >> "$c3_errors"
    else
      case "$status_val" in
        待确认|已同意|已完成|已拒绝)
          ;;
        *)
          echo "${rel_cr} 状态字段非法：“${status_val}”（允许值：待确认 / 已同意 / 已完成 / 已拒绝）" >> "$c3_errors"
          ;;
      esac
    fi
  done < <(find "$CHANGES_DIR" -maxdepth 1 -type f -name 'CR-*.md' | LC_ALL=C sort)
fi

if [ -s "$c3_errors" ]; then
  echo "[FAIL] 检查 3 · 变更单（CR）状态字段合法性（已检 ${cr_count} 份）"
  while IFS= read -r err; do
    echo "       - $err"
  done < "$c3_errors"
  CHECK_FAILED=$((CHECK_FAILED + 1))
  TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
else
  if [ "$cr_count" -eq 0 ]; then
    echo "[PASS] 检查 3 · 变更单（CR）状态字段合法性（当前无 CR-*.md 文件）"
  else
    echo "[PASS] 检查 3 · 变更单（CR）状态字段合法性（${cr_count} 份 CR 状态均合法）"
  fi
  CHECK_PASSED=$((CHECK_PASSED + 1))
fi

# ------------------------------------------------------------------
# 检查 4：提交信息规范（支持 --since 基线豁免历史提交）
# ------------------------------------------------------------------
c4_errors="$TMP_DIR/c4_errors.txt"
c4_warns="$TMP_DIR/c4_warns.txt"
: > "$c4_errors"
: > "$c4_warns"

if command -v git >/dev/null 2>&1 \
   && git -C "$ROOT_ABS" rev-parse --is-inside-work-tree >/dev/null 2>&1 \
   && git -C "$ROOT_ABS" rev-parse --verify HEAD >/dev/null 2>&1; then
  commit_checked=0
  log_mode_desc="最近上限 ${MAX_COMMITS}"
  git_log_file="$TMP_DIR/git_log.txt"
  : > "$git_log_file"

  if [ -n "$SINCE_REV" ]; then
    if git -C "$ROOT_ABS" rev-parse --verify "${SINCE_REV}^{commit}" >/dev/null 2>&1; then
      log_mode_desc="基线 ${SINCE_REV}..HEAD"
      git -C "$ROOT_ABS" log "${SINCE_REV}..HEAD" --no-merges --pretty=tformat:'%h	%s' > "$git_log_file"
    else
      if [ "$SINCE_EXPLICIT" -eq 1 ]; then
        echo "指定的基线提交 --since '${SINCE_REV}' 在当前 Git 历史中不存在" >> "$c4_errors"
      else
        echo ".check-since 中的基线提交 '${SINCE_REV}' 不在当前浅克隆历史中，自动回退为检查最近 ${MAX_COMMITS} 个提交" >> "$c4_warns"
        git -C "$ROOT_ABS" log -n "$MAX_COMMITS" --no-merges --pretty=tformat:'%h	%s' > "$git_log_file"
      fi
    fi
  else
    git -C "$ROOT_ABS" log -n "$MAX_COMMITS" --no-merges --pretty=tformat:'%h	%s' > "$git_log_file"
  fi

  if [ ! -s "$c4_errors" ]; then
    while IFS="$(printf '\t')" read -r commit_hash commit_subj || [ -n "${commit_hash:-}" ]; do
      [ -z "$commit_hash" ] && continue
      commit_checked=$((commit_checked + 1))
      if printf '%s\n' "$commit_subj" | grep -Eq '(REQ|CR|BUG|ADR)-[0-9]+'; then
        continue
      fi
      if printf '%s\n' "$commit_subj" | grep -Eq '^(chore|docs)(\([^)]+\))?!?:[[:space:]]+'; then
        continue
      fi
      echo "提交 ${commit_hash} 不符合规范：“${commit_subj}”（需带 REQ/CR/BUG/ADR 编号，或以 chore:/docs: 开头）" >> "$c4_errors"
    done < "$git_log_file"
  fi

  if [ -s "$c4_warns" ]; then
    warn_c4="$(wc -l < "$c4_warns" | tr -d ' ')"
    CHECK_WARNINGS=$((CHECK_WARNINGS + warn_c4))
  fi

  if [ -s "$c4_errors" ]; then
    echo "[FAIL] 检查 4 · 提交信息规范（${log_mode_desc}，已检 ${commit_checked} 个）"
    while IFS= read -r err; do
      echo "       - $err"
    done < "$c4_errors"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c4_warns"
    CHECK_FAILED=$((CHECK_FAILED + 1))
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  else
    echo "[PASS] 检查 4 · 提交信息规范（${log_mode_desc}，已检 ${commit_checked} 个，全部合规）"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c4_warns"
    CHECK_PASSED=$((CHECK_PASSED + 1))
  fi
else
  echo "[SKIP] 检查 4 · 提交信息规范（当前目录不是 Git 仓库或尚无提交）"
  CHECK_SKIPPED=$((CHECK_SKIPPED + 1))
fi

# ------------------------------------------------------------------
# 检查 5：代码追溯（traceability.md 中“代码”列引用的多端源码路径与可选符号存在）
# ------------------------------------------------------------------
c5_errors="$TMP_DIR/c5_errors.txt"
c5_warns="$TMP_DIR/c5_warns.txt"
c5_refs="$TMP_DIR/c5_refs.txt"   # REQ \t PATH \t SYMBOL
: > "$c5_errors"
: > "$c5_warns"
: > "$c5_refs"

if [ ! -s "$SRC_FILE_LIST" ]; then
  echo "[SKIP] 检查 5 · 代码追溯（项目尚未创建源码目录或无源码文件）"
  CHECK_SKIPPED=$((CHECK_SKIPPED + 1))
else
  if [ "$missing_core" -eq 1 ]; then
    echo "核心文档缺失，无法执行代码追溯校验" >> "$c5_errors"
  elif [ -s "$TRACE_SCHEMA_ERR" ]; then
    cat "$TRACE_SCHEMA_ERR" >> "$c5_errors"
  elif [ "$has_trace_code_col" -eq 0 ]; then
    echo "docs/traceability.md 追溯表缺少必需列：代码（支持表头：代码 / 接口 / 代码模块 / 代码路径 / 实现 / Code）" >> "$c5_errors"
  else
    awk -F'\t' -v f_refs="$c5_refs" -v f_warns="$c5_warns" '
      FILENAME == ARGV[1] { active[$1] = 1; next }
      FILENAME == ARGV[2] {
        req = $1
        code_cell = $3
        if (!active[req]) next

        clean = code_cell
        while (match(clean, /~~[^~]*~~/)) {
          clean = substr(clean, 1, RSTART - 1) " " substr(clean, RSTART + RLENGTH)
        }
        gsub(/<[Bb][Rr][[:space:]]*\/?>/, ",", clean)
        gsub(/，/, ",", clean)
        gsub(/、/, ",", clean)
        gsub(/；/, ",", clean)
        gsub(/;/, ",", clean)
        gsub(/`/, "", clean)
        gsub(/\*/, "", clean)

        n = split(clean, items, ",")
        found_for_req = 0
        for (i = 1; i <= n; i++) {
          it = items[i]
          gsub(/^[[:space:]]+|[[:space:]]+$/, "", it)
          if (it == "" || it == "-") continue
          pos_p = index(it, "（")
          if (pos_p > 1) it = substr(it, 1, pos_p - 1)
          pos_p = index(it, "(")
          if (pos_p > 1) it = substr(it, 1, pos_p - 1)
          gsub(/^[[:space:]]+|[[:space:]]+$/, "", it)
          if (it == "" || index(it, "://") > 0) continue

          m = split(it, toks, /[[:space:]]+/)
          for (j = 1; j <= m; j++) {
            tok = toks[j]
            if (tok == "" || index(tok, "://") > 0) continue
            # 跳过 HTTP 方法或 API 路由路径（以 / 开头）
            if (substr(tok, 1, 1) == "/") continue
            path_part = tok
            sym_part = ""
            if (index(tok, "::") > 0) {
              p = index(tok, "::")
              path_part = substr(tok, 1, p - 1)
              sym_part = substr(tok, p + 2)
            } else if (index(tok, ":") > 0) {
              p = index(tok, ":")
              path_part = substr(tok, 1, p - 1)
              sym_part = substr(tok, p + 1)
            } else if (index(tok, "#") > 0) {
              p = index(tok, "#")
              path_part = substr(tok, 1, p - 1)
              sym_part = substr(tok, p + 1)
            }
            if (path_part == "") continue
            is_path = 0
            if (index(path_part, "/") > 0 && path_part ~ /^[A-Za-z0-9_.\/-]+$/) {
              is_path = 1
            } else if (path_part ~ /^[A-Za-z0-9_.-]+\.(py|sh|bash|zsh|ts|tsx|vue|js|jsx|mjs|cjs|go|rs|java|kt|swift|rb|php|c|h|cc|cpp|hpp|cs|sql|yaml|yml)$/) {
              is_path = 1
            }
            if (is_path) {
              found_for_req = 1
              print req "\t" path_part "\t" sym_part >> f_refs
            }
          }
        }
        if (!found_for_req) {
          print "docs/traceability.md 中有效需求 " req " 的“代码”列未填写具体文件路径（建议格式：internal/path/file.go:Symbol）" >> f_warns
        }
      }
    ' "$PRD_ACTIVE" "$TRACE_REQS"

    code_ref_count=0
    while IFS="$(printf '\t')" read -r ref_req ref_path ref_sym || [ -n "${ref_req:-}" ]; do
      [ -z "$ref_req" ] && continue
      code_ref_count=$((code_ref_count + 1))
      full_path="$ROOT_ABS/$ref_path"
      if [ -n "$ref_sym" ]; then
        if [ ! -f "$full_path" ]; then
          echo "docs/traceability.md 中 ${ref_req} 引用的代码文件不存在：${ref_path}" >> "$c5_errors"
          continue
        fi
        sym_parts="$(printf '%s\n' "$ref_sym" | awk '{ gsub(/::/, "\n"); gsub(/\./, "\n"); print }')"
        while IFS= read -r part; do
          [ -z "$part" ] && continue
          esc_part="$(escape_ere "$part")"
          if ! grep -Eq "(^|[^A-Za-z0-9_])${esc_part}([^A-Za-z0-9_]|$)" "$full_path" 2>/dev/null; then
            echo "docs/traceability.md 中 ${ref_req} 引用的符号在 ${ref_path} 中未找到：${ref_sym}（缺失：${part}）" >> "$c5_errors"
          fi
        done <<< "$sym_parts"
      else
        if [ ! -e "$full_path" ]; then
          echo "docs/traceability.md 中 ${ref_req} 引用的代码路径不存在：${ref_path}" >> "$c5_errors"
        fi
      fi
    done < "$c5_refs"
  fi

  if [ -s "$c5_warns" ]; then
    warn_c5="$(wc -l < "$c5_warns" | tr -d ' ')"
    CHECK_WARNINGS=$((CHECK_WARNINGS + warn_c5))
  fi

  if [ -s "$c5_errors" ]; then
    echo "[FAIL] 检查 5 · 代码追溯（多端源码路径与符号）"
    while IFS= read -r err; do
      echo "       - $err"
    done < "$c5_errors"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c5_warns"
    CHECK_FAILED=$((CHECK_FAILED + 1))
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  else
    echo "[PASS] 检查 5 · 代码追溯（已校验 ${code_ref_count:-0} 处多端代码路径/符号引用）"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c5_warns"
    CHECK_PASSED=$((CHECK_PASSED + 1))
  fi
fi

# ------------------------------------------------------------------
# 检查 6：测试追溯（05-test-plan 有效 TC 对应多端自动化测试或标明“手工”）
# ------------------------------------------------------------------
c6_errors="$TMP_DIR/c6_errors.txt"
: > "$c6_errors"

if [ ! -s "$TEST_FILE_LIST" ]; then
  echo "[SKIP] 检查 6 · 测试追溯（项目尚未创建测试文件）"
  CHECK_SKIPPED=$((CHECK_SKIPPED + 1))
else
  auto_tc_ok=0
  manual_tc_ok=0
  test_file_count="$(wc -l < "$TEST_FILE_LIST" | tr -d ' ')"
  if [ "$missing_core" -eq 1 ]; then
    echo "核心文档缺失，无法执行测试追溯校验" >> "$c6_errors"
  elif [ -s "$TEST_SCHEMA_ERR" ]; then
    cat "$TEST_SCHEMA_ERR" >> "$c6_errors"
  else
    # 预先一次性提取全部测试文件中出现的 TC 编号（加速多端 150+ 测试文件检索）
    tc_found_index="$TMP_DIR/tc_found_index.txt"
    : > "$tc_found_index"
    {
      grep -Eo 'TC[-_][0-9]+' "$TEST_FILE_LIST" 2>/dev/null || true
      while IFS= read -r rel_tf; do
        [ -z "$rel_tf" ] && continue
        grep -IEo 'TC[-_][0-9]+' "$ROOT_ABS/$rel_tf" 2>/dev/null || true
      done < "$TEST_FILE_LIST"
    } | tr 'a-z_' 'A-Z-' | LC_ALL=C sort -u > "$tc_found_index"

    while IFS="$(printf '\037')" read -r tc_id tc_flag tc_type || [ -n "${tc_id:-}" ]; do
      [ -z "$tc_id" ] && continue
      [ "$tc_flag" != "active" ] && continue

      if [ -n "$tc_type" ] && printf '%s\n' "$tc_type" | grep -Eiq '手工|手动|manual'; then
        manual_tc_ok=$((manual_tc_ok + 1))
        continue
      fi

      tc_num="${tc_id#TC-}"
      tc_norm="TC-${tc_num}"
      if grep -Fxq "$tc_norm" "$tc_found_index" 2>/dev/null; then
        auto_tc_ok=$((auto_tc_ok + 1))
      else
        if [ "$has_test_type_col" -eq 0 ]; then
          echo "docs/05-test-plan.md 中有效用例 ${tc_id} 未在多端测试中找到自动化测试（如 ${tc_id} / TC_${tc_num}），且表格缺少“类型/方式”列标明“手工”" >> "$c6_errors"
        else
          echo "docs/05-test-plan.md 中有效用例 ${tc_id}（类型：${tc_type:-未标注}）未在多端测试中找到自动化测试（如 ${tc_id} / TC_${tc_num}）" >> "$c6_errors"
        fi
      fi
    done < <(awk -F'\t' '{ printf "%s\037%s\037%s\n", $1, $2, $4 }' "$TEST_TC_REQS")
  fi

  if [ -s "$c6_errors" ]; then
    echo "[FAIL] 检查 6 · 测试追溯（已扫描 ${test_file_count} 份测试文件；自动化已覆盖 ${auto_tc_ok} 条，手工 ${manual_tc_ok} 条）"
    while IFS= read -r err; do
      echo "       - $err"
    done < "$c6_errors"
    CHECK_FAILED=$((CHECK_FAILED + 1))
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  else
    echo "[PASS] 检查 6 · 测试追溯（已扫描 ${test_file_count} 份测试文件；自动化覆盖 ${auto_tc_ok} 条，手工标记 ${manual_tc_ok} 条）"
    CHECK_PASSED=$((CHECK_PASSED + 1))
  fi
fi

# ------------------------------------------------------------------
# 检查 7：代码标注（多端源码中出现的 REQ 编号须为有效需求，废弃需求报 WARN）
# ------------------------------------------------------------------
c7_errors="$TMP_DIR/c7_errors.txt"
c7_warns="$TMP_DIR/c7_warns.txt"
c7_hits="$TMP_DIR/c7_hits.txt"    # rel_file \t line_no \t REQ-xxx
: > "$c7_errors"
: > "$c7_warns"
: > "$c7_hits"

if [ ! -s "$SRC_FILE_LIST" ]; then
  echo "[SKIP] 检查 7 · 代码 REQ 标注有效性（项目尚未创建源码目录或无源码文件）"
  CHECK_SKIPPED=$((CHECK_SKIPPED + 1))
else
  if [ "$missing_core" -eq 1 ]; then
    echo "核心文档缺失，无法执行代码 REQ 标注校验" >> "$c7_errors"
  elif [ -s "$PRD_SCHEMA_ERR" ]; then
    cat "$PRD_SCHEMA_ERR" >> "$c7_errors"
  else
    while IFS= read -r rel_sf; do
      [ -z "$rel_sf" ] && continue
      sf="$ROOT_ABS/$rel_sf"
      while IFS= read -r hit; do
        [ -z "$hit" ] && continue
        lno="${hit%%:*}"
        rid="${hit#*:}"
        printf '%s\t%s\t%s\n' "$rel_sf" "$lno" "$rid" >> "$c7_hits"
      done < <(grep -InEo 'REQ-[0-9]+' "$sf" 2>/dev/null || true)
    done < "$SRC_FILE_LIST"

    awk -F'\t' -v f_err="$c7_errors" -v f_warn="$c7_warns" '
      FILENAME == ARGV[1] { active[$1] = 1; next }
      FILENAME == ARGV[2] { dep[$1] = 1; next }
      FILENAME == ARGV[3] {
        file = $1; lno = $2; req = $3
        key = file SUBSEP lno SUBSEP req
        if (seen[key]) next
        seen[key] = 1
        if (active[req]) {
          next
        } else if (dep[req]) {
          print file ":" lno " 引用了已废弃的需求 " req "（建议清理或移出业务逻辑）" >> f_warn
        } else {
          print file ":" lno " 引用了 docs/01-prd.md 中不存在的需求编号：" req >> f_err
        }
      }
    ' "$PRD_ACTIVE" "$PRD_DEPRECATED" "$c7_hits"
  fi

  c7_total_hits="$(wc -l < "$c7_hits" | tr -d ' ')"
  if [ -s "$c7_warns" ]; then
    warn_c7="$(wc -l < "$c7_warns" | tr -d ' ')"
    CHECK_WARNINGS=$((CHECK_WARNINGS + warn_c7))
  fi

  if [ -s "$c7_errors" ]; then
    echo "[FAIL] 检查 7 · 代码 REQ 标注有效性（共扫描 ${c7_total_hits} 处标注）"
    while IFS= read -r err; do
      echo "       - $err"
    done < "$c7_errors"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c7_warns"
    CHECK_FAILED=$((CHECK_FAILED + 1))
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  else
    if [ -s "$c7_warns" ]; then
      echo "[PASS] 检查 7 · 代码 REQ 标注有效性（扫描 ${c7_total_hits} 处标注，含废弃需求警告）"
      while IFS= read -r w; do
        echo "       [WARN] $w"
      done < "$c7_warns"
    else
      echo "[PASS] 检查 7 · 代码 REQ 标注有效性（扫描 ${c7_total_hits} 处标注，全部指向有效需求）"
    fi
    CHECK_PASSED=$((CHECK_PASSED + 1))
  fi
fi

# ------------------------------------------------------------------
# 检查 8：Skill King 专属检查（OpenAPI 生成物一致性 + DOCS.md 死链/漏登）
# ------------------------------------------------------------------
c8_errors="$TMP_DIR/c8_errors.txt"
c8_warns="$TMP_DIR/c8_warns.txt"
: > "$c8_errors"
: > "$c8_warns"

has_openapi=0
has_docs_index=0
[ -f "$OPENAPI_FILE" ] && has_openapi=1
[ -f "$DOCS_INDEX_FILE" ] && has_docs_index=1

if [ "$has_openapi" -eq 0 ] && [ "$has_docs_index" -eq 0 ]; then
  echo "[SKIP] 检查 8 · Skill King 专属检查（未检测到 api/openapi.yaml 与 DOCS.md）"
  CHECK_SKIPPED=$((CHECK_SKIPPED + 1))
else
  openapi_summary="未启用"
  docs_summary="未启用"

  # 8a: OpenAPI 生成物一致性检查
  if [ "$has_openapi" -eq 1 ]; then
    yaml_paths="$TMP_DIR/openapi_paths.txt"
    yaml_ops="$TMP_DIR/openapi_ops.txt"
    yaml_schemas="$TMP_DIR/openapi_schemas.txt"
    ts_paths="$TMP_DIR/ts_paths.txt"
    go_types="$TMP_DIR/go_types.txt"

    awk '
      /^paths:[[:space:]]*$/ { in_paths = 1; next }
      /^[A-Za-z0-9_-]+:/ { in_paths = 0 }
      in_paths && /^  \/[^:]+:/ {
        p = $1
        sub(/:$/, "", p)
        print p
      }
    ' "$OPENAPI_FILE" | LC_ALL=C sort -u > "$yaml_paths"

    awk '
      /^paths:[[:space:]]*$/ { in_paths = 1; next }
      /^[A-Za-z0-9_-]+:/ { in_paths = 0 }
      in_paths && /^      operationId:[[:space:]]*[A-Za-z0-9_.-]+[[:space:]]*$/ {
        op = $2
        gsub(/["'\'']/, "", op)
        if (op != "") print op
      }
    ' "$OPENAPI_FILE" | LC_ALL=C sort -u > "$yaml_ops"

    awk '
      /^components:[[:space:]]*$/ { in_comp = 1; next }
      /^[A-Za-z0-9_-]+:/ { in_comp = 0; in_schemas = 0 }
      in_comp && /^  schemas:[[:space:]]*$/ { in_schemas = 1; next }
      in_comp && /^  [A-Za-z0-9_-]+:/ && !/^  schemas:/ { in_schemas = 0 }
      in_schemas && /^    [A-Za-z0-9_.-]+:[[:space:]]*$/ {
        s = $1
        sub(/:$/, "", s)
        print s
      }
    ' "$OPENAPI_FILE" | LC_ALL=C sort -u > "$yaml_schemas"

    yp_cnt="$(wc -l < "$yaml_paths" | tr -d ' ')"
    ys_cnt="$(wc -l < "$yaml_schemas" | tr -d ' ')"

    if [ ! -s "$TS_GEN_FILE" ]; then
      echo "OpenAPI 生成物缺失或为空：frontend/src/api/generated.ts（请运行 npm run api:generate）" >> "$c8_errors"
    else
      awk '
        /^export interface paths \{/ { in_p = 1; next }
        in_p && /^\}/ { in_p = 0; exit }
        in_p && /^    "\/[^"]+":/ {
          line = $0
          sub(/^    "/, "", line)
          sub(/":.*$/, "", line)
          print line
        }
      ' "$TS_GEN_FILE" | LC_ALL=C sort -u > "$ts_paths"

      while IFS= read -r p; do
        [ -z "$p" ] && continue
        if ! grep -Fxq "$p" "$ts_paths" 2>/dev/null; then
          echo "OpenAPI 漂移：api/openapi.yaml 路径 ${p} 未同步到 frontend/src/api/generated.ts（请运行 npm run api:generate）" >> "$c8_errors"
        fi
      done < "$yaml_paths"

      while IFS= read -r p; do
        [ -z "$p" ] && continue
        if ! grep -Fxq "$p" "$yaml_paths" 2>/dev/null; then
          echo "OpenAPI 漂移：frontend/src/api/generated.ts 存在已删除路径 ${p}（请运行 npm run api:generate）" >> "$c8_errors"
        fi
      done < "$ts_paths"

      while IFS= read -r op; do
        [ -z "$op" ] && continue
        if ! grep -Fq "\"${op}\"" "$TS_GEN_FILE" 2>/dev/null && ! grep -Eq "(^|[^A-Za-z0-9_])${op}:" "$TS_GEN_FILE" 2>/dev/null; then
          echo "OpenAPI 漂移：operationId ${op} 未同步到 frontend/src/api/generated.ts" >> "$c8_errors"
        fi
      done < "$yaml_ops"

      while IFS= read -r sc; do
        [ -z "$sc" ] && continue
        if ! grep -Eq "^[[:space:]]+(\"?)${sc}(\"?):" "$TS_GEN_FILE" 2>/dev/null; then
          echo "OpenAPI 漂移：Schema ${sc} 未同步到 frontend/src/api/generated.ts" >> "$c8_errors"
        fi
      done < "$yaml_schemas"
    fi

    if [ ! -s "$GO_GEN_FILE" ]; then
      echo "OpenAPI 生成物缺失或为空：internal/httpserver/openapi/types.gen.go（请运行 npm run api:generate）" >> "$c8_errors"
    else
      awk '/^type [A-Za-z0-9_]+/ { print tolower($2) }' "$GO_GEN_FILE" | LC_ALL=C sort -u > "$go_types"
      while IFS= read -r sc; do
        [ -z "$sc" ] && continue
        norm_sc="$(printf '%s' "$sc" | tr 'A-Z' 'a-z' | tr -d '_-')"
        if ! grep -Fxq "$norm_sc" "$go_types" 2>/dev/null; then
          echo "OpenAPI 漂移：Schema ${sc} 未同步到 internal/httpserver/openapi/types.gen.go（请运行 npm run api:generate）" >> "$c8_errors"
        fi
      done < "$yaml_schemas"
    fi

    # 可选严格实时生成比对
    if [ "$VERIFY_OPENAPI_GEN" -eq 1 ]; then
      ts_bin="$ROOT_ABS/frontend/node_modules/.bin/openapi-typescript"
      if [ -x "$ts_bin" ] && [ -f "$TS_GEN_FILE" ]; then
        tmp_ts="$TMP_DIR/generated.check.ts"
        if "$ts_bin" "$OPENAPI_FILE" -o "$tmp_ts" >/dev/null 2>&1; then
          if ! diff -u "$TS_GEN_FILE" "$tmp_ts" >/dev/null 2>&1; then
            echo "OpenAPI 实时生成比对失败：frontend/src/api/generated.ts 与 api/openapi.yaml 不一致（请运行 npm run api:generate）" >> "$c8_errors"
          fi
        else
          echo "OpenAPI 实时生成失败：openapi-typescript 执行报错" >> "$c8_errors"
        fi
      else
        echo "跳过 --verify-openapi-gen TS 实时比对（未找到 frontend/node_modules/.bin/openapi-typescript）" >> "$c8_warns"
      fi
    fi

    openapi_summary="${yp_cnt} 路径 / ${ys_cnt} Schema"
  fi

  # 8b: DOCS.md 死链与漏登检查
  if [ "$has_docs_index" -eq 1 ]; then
    docs_links="$TMP_DIR/docs_links.txt"
    docs_expected="$TMP_DIR/docs_expected.txt"
    : > "$docs_links"
    : > "$docs_expected"

    # 提取 DOCS.md 中所有 Markdown 本地链接路径（忽略 URL 与纯锚点）
    strip_md "$DOCS_INDEX_FILE" | awk '
      {
        line = $0
        while (match(line, /\]\([^)]+\)/)) {
          link = substr(line, RSTART + 2, RLENGTH - 3)
          line = substr(line, RSTART + RLENGTH)
          gsub(/^[[:space:]]+|[[:space:]]+$/, "", link)
          # 去掉链接后的可选标题
          sub(/[[:space:]].*$/, "", link)
          gsub(/^<|>$/, "", link)
          if (link == "") continue
          if (link ~ /^(https?:|mailto:|file:|#)/) continue
          sub(/#.*$/, "", link)
          sub(/^\.\//, "", link)
          if (link != "") print link
        }
      }
    ' | LC_ALL=C sort -u > "$docs_links"

    link_cnt="$(wc -l < "$docs_links" | tr -d ' ')"

    # 死链检查
    while IFS= read -r target; do
      [ -z "$target" ] && continue
      if [ ! -e "$ROOT_ABS/$target" ]; then
        echo "DOCS.md 死链：指向不存在的文件 ${target}" >> "$c8_errors"
      fi
    done < "$docs_links"

    # 漏登检查：根目录核心文档 + api/README.md + docs/ 下所有非归档子文档 + docs/archive/README.md
    for root_md in README.md README.zh-CN.md AGENTS.md CHANGELOG.md api/README.md; do
      if [ -f "$ROOT_ABS/$root_md" ]; then
        printf '%s\n' "$root_md" >> "$docs_expected"
      fi
    done

    if [ -d "$ROOT_ABS/docs" ]; then
      while IFS= read -r rel_md; do
        [ -z "$rel_md" ] && continue
        case "$rel_md" in
          *.md) ;;
          *) continue ;;
        esac
        full_rel="docs/$rel_md"
        # docs/archive/ 下仅强制登记 docs/archive/README.md（归档索引），其余历史文档在归档索引中维护
        case "$full_rel" in
          docs/archive/README.md)
            printf '%s\n' "$full_rel" >> "$docs_expected"
            ;;
          docs/archive/*)
            continue
            ;;
          *)
            printf '%s\n' "$full_rel" >> "$docs_expected"
            ;;
        esac
      done < <(list_rel_files "$ROOT_ABS/docs")
    fi

    if [ -s "$docs_expected" ]; then
      LC_ALL=C sort -u "$docs_expected" -o "$docs_expected"
    fi
    exp_cnt="$(wc -l < "$docs_expected" | tr -d ' ')"

    while IFS= read -r exp_md; do
      [ -z "$exp_md" ] && continue
      if ! grep -Fxq "$exp_md" "$docs_links" 2>/dev/null; then
        echo "DOCS.md 漏登：${exp_md} 未在 DOCS.md 导航索引中登记" >> "$c8_errors"
      fi
    done < "$docs_expected"

    docs_summary="已检 ${link_cnt} 条链接 / ${exp_cnt} 份应登文档"
  fi

  if [ -s "$c8_warns" ]; then
    warn_c8="$(wc -l < "$c8_warns" | tr -d ' ')"
    CHECK_WARNINGS=$((CHECK_WARNINGS + warn_c8))
  fi

  if [ -s "$c8_errors" ]; then
    echo "[FAIL] 检查 8 · Skill King 专属检查（OpenAPI：${openapi_summary}；DOCS.md：${docs_summary}）"
    while IFS= read -r err; do
      echo "       - $err"
    done < "$c8_errors"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c8_warns"
    CHECK_FAILED=$((CHECK_FAILED + 1))
    TOTAL_FAILURES=$((TOTAL_FAILURES + 1))
  else
    echo "[PASS] 检查 8 · Skill King 专属检查（OpenAPI：${openapi_summary}；DOCS.md：${docs_summary}）"
    while IFS= read -r w; do
      echo "       [WARN] $w"
    done < "$c8_warns"
    CHECK_PASSED=$((CHECK_PASSED + 1))
  fi
fi

# ------------------------------------------------------------------
# 汇总输出
# ------------------------------------------------------------------
echo "------------------------------------------"
echo "汇总：通过 ${CHECK_PASSED} 项，失败 ${CHECK_FAILED} 项，跳过 ${CHECK_SKIPPED} 项，警告 ${CHECK_WARNINGS} 条。"

if [ "$TOTAL_FAILURES" -gt 0 ]; then
  echo "结果：❌ 一致性校验未通过，请按上方提示修复后重试。"
  exit 1
else
  echo "结果：✅ 一致性校验全部通过。"
  exit 0
fi
