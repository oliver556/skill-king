# Skill King · 发布上线清单（06-release）

> 版本：v1.0 ｜ 状态：基线对齐（待小李总签核） ｜ 负责人：小李总

| 版本 | 日期 | 变更内容 | 关联 CR |
|---|---|---|---|
| v1.0 | 2026-12-17 | 确定首个正式版 `v0.1.0` 发布范围（GitHub Release + 本地构建）、上线前核对清单、构建与升级演练步骤及回滚撤回预案 | - |

---

## 1. 发布基本信息

- **目标版本号**：`v0.1.0`（首个正式里程碑，SemVer `0.1.0`）
- **Git Tag / 分支规范**：从已合入 `main` 且 CI 全绿的提交打 Annotated Tag `v0.1.0`（`git tag -a v0.1.0 -m "Release v0.1.0"`）
- **首批发布渠道（本版范围）**：
  1. **GitHub Release**：上传 macOS (`arm64` / `amd64`) 与 Linux (`amd64` / `arm64`) Go 单二进制压缩包（含 `frontend/dist` 构建产物与 SHA-256 校验文件）。
  2. **本地构建**：macOS 本机通过 `packaging/macos/build-dev-app.sh` 构建 `output/macos/SkillKing.app` 自用安装，或通过 `go build` 编译 CLI 二进制。
- **后续版本规划（本版不做）**：Apple Developer 签名与公证（`.dmg` notarization）、Homebrew tap 公式发布、npm wrapper 全局包与 Windows 分发均列为后续版本事项，不在 `v0.1.0` 门禁范围内。
- **计划发布窗口**：完成 `docs/reviews.md` 基线签核与 TC-036 真机核验后即可发布。

---

## 2. 上线前核对清单（9 项必查）

- [ ] **1. 版本号与 CHANGELOG 同步**：确认 `internal/version/version.go`、`frontend/package.json`、`packaging/macos/build-dev-app.sh`（`CFBundleShortVersionString`）与 `CHANGELOG.md` 均对齐 `0.1.0`。
- [ ] **2. 规范一致性校验通过**：运行 `bash scripts/check.sh` 与 `bash scripts/tests/run-check-selftest.sh`，退出码均为 `0`。
- [ ] **3. OpenAPI 契约与生成物零漂移**：运行 `go test ./api/...` 与 `bash scripts/check.sh --verify-openapi-gen` 全绿。
- [ ] **4. 多端自动化与沙盒冒烟全绿**：运行 `bash scripts/smoke-test.sh`（含 Go 单测、Vue 单测/类型检查、Swift 单测、隔离沙盒真实 HTTP 冒烟）全部通过，零污染真实 `$HOME`。
- [ ] **5. macOS 真机手工验收（TC-036）**：执行 `bash packaging/macos/build-dev-app.sh` 并在 macOS 26 真机从 Finder 启动核验 `PATH` 继承、Liquid Glass 双层纪律与无障碍降级。
- [ ] **6. 密钥与隐私核对**：确认代码、配置文件、构建产物与 Release Notes 中零硬编码 Token/API Key、零真实本机 `$HOME` 路径泄露、零外部遥测上报。
- [ ] **7. 升级与旧样本兼容演练**：在临时沙盒拷贝一份既有 `<SK_DATA>`（含历史 `skill-king.db`、`assets.json`、`settings.json`）用新二进制启动，确认 `doctor` 健康且历史 Operation 可读可回滚。
- [ ] **8. 回滚与撤回预案核验**：确认下方 §4 的 GitHub Release 标记撤回步骤、旧二进制回退命令与本地备份恢复步骤均清晰可执行。
- [ ] **9. Release Notes 就绪**：基于 `CHANGELOG.md` `[0.1.0]` 整理 GitHub Release 说明（含安装方式、SHA-256 校验和与已知边界）。

---

## 3. 本地构建、打包与升级演练步骤

### 3.1 前端与多架构 Go 二进制构建（GitHub Release 产物）

```sh
# 1. 构建 Web 静态资源
cd frontend && pnpm install --frozen-lockfile && pnpm run build && cd ..

# 2. 编译 macOS / Linux 跨平台二进制（纯 Go，零 CGO）
mkdir -p dist/v0.1.0
for target in "darwin/arm64" "darwin/amd64" "linux/amd64" "linux/arm64"; do
  GOOS="${target%/*}" GOARCH="${target#*/}" CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w" \
    -o "dist/v0.1.0/skill-king-${GOOS}-${GOARCH}" ./cmd/skill-king
done

# 3. 生成 SHA-256 校验清单
(cd dist/v0.1.0 && shasum -a 256 skill-king-* > SHA256SUMS.txt)
```

### 3.2 macOS 本地原生客户端构建（macOS 26+）

```sh
bash packaging/macos/build-dev-app.sh
# 产物位置：output/macos/SkillKing.app
```

### 3.3 本地数据升级演练（零污染沙盒）

1. 复制一份脱敏/真实备份的 `<SK_DATA>` 到临时目录 `TMP_DATA="$(mktemp -d)"`（严禁直接操作真实数据目录）。
2. 在备份目录先保留 `cp "$TMP_DATA/skill-king.db" "$TMP_DATA/skill-king.db.pre-upgrade.bak"`。
3. 使用新版本二进制执行 `SKILL_KING_DATA_DIR="$TMP_DATA" ./skill-king doctor` 并启动 `--headless` 验证 `/api/operations`、`/api/skills`、`/api/settings` 均返回 `200`。
4. 校验 `operations` 行数与 `assets.json` 条目数与升级前 100% 一致后清理 `TMP_DATA`。

### 3.4 分阶段验证节奏（本地优先型替代灰度）

| 阶段 | 验证范围 | 最短观察时长 | 放行阈值 | 熔断动作 |
|---|---|---|---|---|
| 阶段 1 · 沙盒全检 | `scripts/smoke-test.sh` + `scripts/check.sh` | 即时（单次执行） | 通过率 **100%**，0 失败 | 阻断打包，修复后重跑 |
| 阶段 2 · 本机自用试跑 | 小李总主力 macOS 开发机替换新 `.app` 与 CLI | **24 小时**（含 ≥ 3 次真实扫描/同步操作） | 冷启动 ≤ 2s、宿主配置零损坏、0 次未捕获崩溃 | 立即回退旧二进制并用备份恢复 |
| 阶段 3 · GitHub Release 发布 | 推送 `v0.1.0` Tag 并上传产物与校验和 | 持续观察 7 天 | 校验和一致、无严重回归报告 | 按 §4 执行撤回标记与热修覆盖 |

---

## 4. 回滚与撤回预案（可执行步骤）

- **回滚触发红线**：出现任意宿主配置写坏、Plan/Apply 失败未能自动回滚、Sidecar 无法握手启动或数据迁移导致历史 Operation 读取失败。
- **具体回滚步骤**：
  1. **立即止损（本机）**：执行 `skill-king stop`（或退出 `SkillKing.app`），确认 `ps aux | grep skill-king` 无残留进程。
  2. **恢复数据与宿主配置**：
     - 若涉及单次受管写入误改：优先通过日志页手动回滚（`POST /api/operations/{id}/plans/rollback`），或从 `<SK_DATA>/backups/<opId>/` 还原；
     - 若涉及 `skill-king.db` 异常：用升级前备份 `cp skill-king.db.pre-upgrade.bak skill-king.db` 覆盖还原。
  3. **回退客户端版本**：替换为上一稳定版本二进制（或 `git checkout <prev-tag>` 重跑 `packaging/macos/build-dev-app.sh`）。
  4. **撤回问题 GitHub Release**：在 GitHub Release 页面将该版本标记为 `Pre-release` 并在顶部追加 `⚠️ 已撤回：存在 <根因>，请勿使用，已计划热修 v0.1.1`（不静默删 Tag 以保留审计历史），随后基于修复分支发布补丁版本（如 `v0.1.1`）。
- **回滚后验证标准**：执行 `skill-king doctor` 全项 `healthy`（或预期 `not_installed`）、`GET /api/overview` 与 `GET /api/operations` 返回 `200`，受影响宿主配置文件内容校验恢复原状。

- **第 7 阶段出口门禁**：
  - [ ] §2 上线前 9 项核对清单全部勾选
  - [ ] `v0.1.0` 本地构建与升级演练完成，回滚步骤经核验
  - [ ] 发布评审结论已写入 `docs/reviews.md`
