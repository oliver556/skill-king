import AppKit
import SkillKingCore
import SwiftUI

struct MCPWorkspaceView: View {
    @Bindable var store: AppStore
    @Environment(\.accessibilityReduceTransparency) private var reduceTransparency
    @Environment(\.colorSchemeContrast) private var colorSchemeContrast

    @State private var activeDetailServer: MCPServerItemDTO?
    @State private var upsertSheetServer: MCPUpsertSheetTarget?
    @State private var probeSheetServer: MCPServerItemDTO?
    @State private var secretsSheetPresented = false

    private var locale: AppLocale { store.locale }
    private var filtered: [MCPServerItemDTO] { store.filteredMCPServers }

    private var listContainerFill: Color {
        if reduceTransparency {
            return Color(nsColor: .controlBackgroundColor)
        }
        return Color.secondary.opacity(colorSchemeContrast == .increased ? 0.14 : 0.08)
    }

    private var listContainerStroke: Color {
        Color.primary.opacity(colorSchemeContrast == .increased ? 0.30 : 0.14)
    }

    var body: some View {
        VStack(spacing: 0) {
            topActionBar
            Divider()

            if let errorMessage = store.mcpError,
               !errorMessage.isEmpty,
               store.pendingMCPPlan == nil,
               store.pendingMCPDriftAdoptServer == nil,
               upsertSheetServer == nil,
               !secretsSheetPresented {
                mcpErrorBanner(errorMessage)
                Divider()
            }

            if filtered.isEmpty {
                ContentUnavailableView(
                    L10n.t("暂无匹配的 MCP 服务器", "No Matching MCP Servers", locale: locale),
                    systemImage: "server.rack",
                    description: Text(L10n.t(
                        "点击右上角「扫描 6 端」重新发现 Codex、Antigravity、Claude、Cursor、OpenCode 与 Gemini 配置，或点击「+ 新增 MCP」。",
                        "Click \"Scan 6 Tools\" to rescan Codex, Antigravity, Claude, Cursor, OpenCode, and Gemini, or click \"+ Add MCP\".",
                        locale: locale
                    ))
                )
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    LazyVStack(spacing: 8) {
                        ForEach(filtered) { srv in
                            MCPRowCard(
                                server: srv,
                                locale: locale,
                                isBusy: store.isApplyingMCPPlan,
                                isProbing: store.probingMCPServerIDs.contains(srv.id),
                                probeResult: store.probeResult(for: srv),
                                onToggleHarness: { harness in
                                    Task { await store.handleMCPHarnessCapsuleTap(server: srv, harness: harness) }
                                },
                                onProbe: {
                                    Task { _ = await store.probeMCPServer(id: srv.id) }
                                },
                                onOpenProbeTools: {
                                    probeSheetServer = srv
                                },
                                onAdopt: {
                                    if srv.hasMultiVariantConflict || srv.isUnadoptedDrifted {
                                        store.openMCPDriftAdoptSheet(server: srv)
                                    } else {
                                        Task { await store.requestMCPAdoptPlan(server: srv) }
                                    }
                                },
                                onResolveDrift: {
                                    store.openMCPDriftAdoptSheet(server: srv)
                                },
                                onFix: {
                                    Task { await store.requestMCPFixPlan(server: srv, harness: srv.issues.first?.harness) }
                                },
                                onInspect: {
                                    activeDetailServer = srv
                                    Task { _ = await store.loadMCPServerDetail(id: srv.id) }
                                },
                                onDelete: {
                                    Task { await store.requestMCPDeletePlan(server: srv, scope: "all") }
                                }
                            )
                        }
                    }
                    .padding(10)
                    .background(listContainerFill)
                    .clipShape(RoundedRectangle(cornerRadius: 14))
                    .overlay(RoundedRectangle(cornerRadius: 14).stroke(listContainerStroke, lineWidth: 1))
                    .padding(20)
                }
            }
        }
        .sheet(item: $activeDetailServer) { srv in
            MCPDetailSheet(
                store: store,
                initialServer: srv,
                onEdit: { latest in
                    activeDetailServer = nil
                    upsertSheetServer = MCPUpsertSheetTarget(server: latest)
                },
                onAdopt: { latest in
                    activeDetailServer = nil
                    if latest.hasMultiVariantConflict || latest.isUnadoptedDrifted {
                        store.openMCPDriftAdoptSheet(server: latest)
                    } else {
                        Task { await store.requestMCPAdoptPlan(server: latest) }
                    }
                },
                onResolveDrift: { latest in
                    activeDetailServer = nil
                    store.openMCPDriftAdoptSheet(server: latest)
                },
                onFix: { latest, harness in
                    activeDetailServer = nil
                    Task { await store.requestMCPFixPlan(server: latest, harness: harness) }
                },
                onDelete: { latest in
                    activeDetailServer = nil
                    Task { await store.requestMCPDeletePlan(server: latest, scope: "all") }
                },
                onClose: {
                    activeDetailServer = nil
                }
            )
        }
        .sheet(item: $upsertSheetServer) { target in
            MCPUpsertSheet(store: store, editingServer: target.server) {
                upsertSheetServer = nil
            }
        }
        .sheet(item: $store.pendingMCPDriftAdoptServer) { srv in
            MCPDriftAdoptSheet(
                store: store,
                server: srv,
                initialSourceHarness: store.pendingMCPDriftAdoptSourceHarness,
                initialBindTargets: store.pendingMCPDriftAdoptBindTargets,
                guidanceMessage: store.pendingMCPDriftAdoptGuidance
            ) {
                store.dismissMCPDriftAdoptSheet()
            }
        }
        .sheet(item: $store.pendingMCPPlan) { plan in
            MCPPlanPreviewSheet(store: store, plan: plan)
        }
        .sheet(item: $probeSheetServer) { srv in
            MCPProbeToolsSheet(store: store, server: srv) {
                probeSheetServer = nil
            }
        }
        .sheet(isPresented: $secretsSheetPresented) {
            MCPSecretsVaultSheet(store: store) {
                secretsSheetPresented = false
            }
        }
        .task {
            await store.loadMCPSecrets()
        }
    }

    private var topActionBar: some View {
        HStack(spacing: 8) {
            StatusTag(
                text: L10n.t("\(store.mcpSummary.managed) 已纳管", "\(store.mcpSummary.managed) Managed", locale: locale),
                color: .green
            )
            if store.mcpSummary.observed > 0 {
                StatusTag(
                    text: L10n.t("\(store.mcpSummary.observed) 待采纳", "\(store.mcpSummary.observed) Observed", locale: locale),
                    color: .blue
                )
            }
            if store.mcpSummary.drifted > 0 {
                StatusTag(
                    text: L10n.t("\(store.mcpSummary.drifted) 漂移", "\(store.mcpSummary.drifted) Drifted", locale: locale),
                    color: .orange
                )
            }
            if store.mcpSummary.issues > 0 {
                StatusTag(
                    text: L10n.t("⚠ \(store.mcpSummary.issues) 异常", "⚠ \(store.mcpSummary.issues) Issues", locale: locale),
                    color: .red
                )
            }
            if store.mcpSummary.readonly > 0 {
                StatusTag(
                    text: L10n.t("🔒 \(store.mcpSummary.readonly) 只读", "🔒 \(store.mcpSummary.readonly) Readonly", locale: locale),
                    color: .secondary
                )
            }

            Spacer(minLength: 8)

            HStack(spacing: 6) {
                Image(systemName: "magnifyingglass")
                    .font(.system(size: 12))
                    .foregroundStyle(.secondary)
                TextField(
                    L10n.t("搜索 MCP 名称或命令…", "Search MCP name or command…", locale: locale),
                    text: $store.mcpSearch
                )
                .textFieldStyle(.plain)
                .font(SKFont.secondary)
                .frame(width: 170)
                if !store.mcpSearch.isEmpty {
                    Button {
                        store.mcpSearch = ""
                    } label: {
                        Image(systemName: "xmark.circle.fill")
                            .font(.system(size: 12))
                            .foregroundStyle(.secondary)
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                }
            }
            .padding(.horizontal, 9)
            .frame(height: 28)
            .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 7))
            .overlay(RoundedRectangle(cornerRadius: 7).stroke(Color.primary.opacity(0.14), lineWidth: 1))

            Button {
                secretsSheetPresented = true
                Task { await store.loadMCPSecrets() }
            } label: {
                HStack(spacing: 5) {
                    Image(systemName: store.mcpSecretsPermissionsOK ? "key.fill" : "exclamationmark.shield.fill")
                        .font(.system(size: 12, weight: .semibold))
                        .foregroundStyle(store.mcpSecretsPermissionsOK ? Color.primary : Color.red)
                    Text(
                        store.mcpSecrets.isEmpty
                            ? L10n.t("Secret 保险库", "Secret Vault", locale: locale)
                            : L10n.t("Secret 保险库 (\(store.mcpSecrets.count))", "Secret Vault (\(store.mcpSecrets.count))", locale: locale)
                    )
                }
            }
            .buttonStyle(.bordered)
            .controlSize(.regular)
            .pointingHand()
            .help(L10n.t("管理本机 0600 独立 Secret 保险库（${secret:KEY_NAME}）", "Manage local 0600 Secret Vault (${secret:KEY_NAME})", locale: locale))

            Button {
                Task { await store.scanMCPServers() }
            } label: {
                HStack(spacing: 5) {
                    if store.isScanningMCP {
                        ProgressView().controlSize(.mini)
                    } else {
                        Image(systemName: "arrow.clockwise")
                            .font(.system(size: 12, weight: .semibold))
                    }
                    Text(L10n.t("扫描 6 端", "Scan 6 Tools", locale: locale))
                }
            }
            .buttonStyle(.bordered)
            .controlSize(.regular)
            .disabled(store.isScanningMCP)
            .pointingHand(!store.isScanningMCP)
            .keyboardShortcut("r", modifiers: .command)

            Button(L10n.t("+ 新增 MCP", "+ Add MCP", locale: locale)) {
                upsertSheetServer = MCPUpsertSheetTarget(server: nil)
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.regular)
            .pointingHand()
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 10)
    }

    private func mcpErrorBanner(_ message: String) -> some View {
        HStack(spacing: 10) {
            Image(systemName: "exclamationmark.triangle.fill")
                .foregroundStyle(.red)
            Text(message)
                .font(SKFont.secondary)
                .foregroundStyle(.primary)
                .lineLimit(2)
            Spacer()
            Button {
                store.mcpError = nil
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(.secondary)
            }
            .buttonStyle(.plain)
            .pointingHand()
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 9)
        .background(Color.red.opacity(0.10))
    }
}

private struct MCPUpsertSheetTarget: Identifiable {
    let id = UUID()
    let server: MCPServerItemDTO?
}

// MARK: - MCP Row Card (Content Layer: Zero Glass, High Contrast)

private struct MCPRowCard: View {
    let server: MCPServerItemDTO
    let locale: AppLocale
    let isBusy: Bool
    let isProbing: Bool
    let probeResult: MCPProbeResultDTO?
    let onToggleHarness: (String) -> Void
    let onProbe: () -> Void
    let onOpenProbeTools: () -> Void
    let onAdopt: () -> Void
    let onResolveDrift: () -> Void
    let onFix: () -> Void
    let onInspect: () -> Void
    let onDelete: () -> Void

    @Environment(\.colorSchemeContrast) private var colorSchemeContrast
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var isHovered = false

    private var hasIssue: Bool { !server.issues.isEmpty }
    private var isReadonly: Bool { server.isExternalReadonly }

    private var stateBadgeColor: Color {
        switch server.effectiveManagementState {
        case "managed": return .green
        case "observed": return .blue
        case "drifted": return .orange
        case "disabled": return .secondary
        case "external_readonly": return .secondary
        default: return .secondary
        }
    }

    private var redactionBadgeText: String? {
        if let summary = server.redactionSummary, summary.totalRedacted > 0 {
            var parts: [String] = []
            if summary.argCount > 0 {
                parts.append(L10n.t("参数 \(summary.argCount)", "\(summary.argCount) arg", locale: locale))
            }
            if summary.envCount > 0 {
                parts.append("Env \(summary.envCount)")
            }
            if summary.headerCount > 0 {
                parts.append("Header \(summary.headerCount)")
            }
            if summary.urlRedacted {
                parts.append("URL")
            }
            return L10n.t("已脱敏（\(parts.joined(separator: " · "))）", "Redacted (\(parts.joined(separator: " · ")))", locale: locale)
        }
        if let env = server.maskedEnv, !env.isEmpty {
            return L10n.t("ENV 已脱敏", "ENV Redacted", locale: locale)
        }
        if let headers = server.maskedHeaders, !headers.isEmpty {
            return L10n.t("Header 已脱敏", "Headers Redacted", locale: locale)
        }
        return nil
    }

    var body: some View {
        HStack(alignment: .top, spacing: 14) {
            leadingBadge

            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 6) {
                    Text(server.name)
                        .font(SKFont.rowTitle)
                        .lineLimit(1)

                    if isReadonly {
                        MCPHoverTooltipTag(
                            text: "🔒 \(L10n.mcpManagementState(server.effectiveManagementState, locale: locale))",
                            color: .secondary,
                            tooltip: server.readonlyReason ?? L10n.t(
                                "由外部宿主只读托管，禁止跨端同步、修改或删除",
                                "Managed by an external readonly host; syncing, editing, and deletion are disabled",
                                locale: locale
                            )
                        )
                    } else {
                        StatusTag(
                            text: L10n.mcpManagementState(server.effectiveManagementState, locale: locale),
                            color: stateBadgeColor
                        )
                    }

                    if hasIssue {
                        StatusTag(
                            text: L10n.t("⚠ 路径失效", "⚠ Broken Path", locale: locale),
                            color: .red
                        )
                    } else if server.health == "probe_failed" {
                        StatusTag(
                            text: L10n.t("⚠ 探测失败", "⚠ Probe Failed", locale: locale),
                            color: .red
                        )
                    }

                    if let secretRefs = server.secretRefs, !secretRefs.isEmpty {
                        MCPHoverTooltipTag(
                            text: L10n.t("🔑 \(secretRefs.count) Secret", "🔑 \(secretRefs.count) Secret", locale: locale),
                            color: .purple,
                            tooltip: secretRefs.map { "${secret:\($0)}" }.joined(separator: ", ")
                        )
                    }

                    if let src = server.sourceLabel, !src.isEmpty {
                        MCPHoverTooltipTag(
                            text: src,
                            color: sourceColor(server.sourceType),
                            tooltip: server.sourceDetail ?? src
                        )
                    }

                    MCPHoverTooltipTag(
                        text: server.transport,
                        color: .secondary,
                        tooltip: transportTooltip(server.transport)
                    )

                    if let redactionText = redactionBadgeText {
                        StatusTag(text: redactionText, color: .secondary)
                    }
                }

                // Always displays backend-redacted command/args or url; never raw secrets.
                Text(server.displayCommandLine)
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .textSelection(.enabled)

                if let probe = probeResult {
                    Button(action: onOpenProbeTools) {
                        HStack(spacing: 6) {
                            Image(systemName: probe.isHealthy ? "checkmark.circle.fill" : "xmark.circle.fill")
                                .font(.system(size: 11, weight: .semibold))
                            if probe.isHealthy {
                                Text(L10n.t(
                                    "\(probe.latencyMs)ms · \(probe.toolCount) 工具",
                                    "\(probe.latencyMs)ms · \(probe.toolCount) tools",
                                    locale: locale
                                ))
                                .font(.system(size: 11.5, weight: .semibold, design: .monospaced))
                                if let ver = probe.protocolVersion, !ver.isEmpty {
                                    Text("· MCP \(ver)")
                                        .font(.system(size: 11, design: .monospaced))
                                        .foregroundStyle(.secondary)
                                }
                                Text(L10n.t("查看工具清单 ›", "Inspect Tools ›", locale: locale))
                                    .font(.system(size: 11, weight: .medium))
                            } else {
                                Text(L10n.mcpProbeStatus(probe.status, locale: locale))
                                    .font(.system(size: 11.5, weight: .semibold))
                                if let msg = probe.errorMessage, !msg.isEmpty {
                                    Text("· \(msg)")
                                        .font(.system(size: 11))
                                        .lineLimit(1)
                                        .truncationMode(.tail)
                                }
                                Text(L10n.t("诊断详情 ›", "Details ›", locale: locale))
                                    .font(.system(size: 11, weight: .medium))
                            }
                        }
                        .foregroundStyle(probe.isHealthy ? Color.green : Color.red)
                        .padding(.horizontal, 9)
                        .padding(.vertical, 3.5)
                        .background(
                            (probe.isHealthy ? Color.green : Color.red).opacity(0.10),
                            in: Capsule()
                        )
                        .overlay(
                            Capsule().stroke((probe.isHealthy ? Color.green : Color.red).opacity(0.32), lineWidth: 1)
                        )
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                    .help(L10n.t("点击查看协议探测详情与工具清单", "Click to inspect protocol probe details and tool list", locale: locale))
                }

                if isReadonly, let reason = server.readonlyReason, !reason.isEmpty {
                    HStack(spacing: 5) {
                        Image(systemName: "lock.fill")
                            .font(.system(size: 10.5))
                        Text(reason)
                            .font(SKFont.secondary)
                            .lineLimit(1)
                    }
                    .foregroundStyle(.secondary)
                } else if let issue = server.issues.first {
                    HStack(spacing: 5) {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .font(.system(size: 10.5))
                        Text(issue.reason)
                            .font(SKFont.secondary)
                            .lineLimit(1)
                    }
                    .foregroundStyle(.orange)
                }

                // 6-Harness interactive toggle capsules (codex, antigravity, claude, cursor, opencode, gemini)
                HStack(spacing: 6) {
                    ForEach(MCPHarness.all, id: \.self) { hid in
                        let bindingState = server.bindingState(for: hid)
                        MCPHarnessCapsuleButton(
                            harnessID: hid,
                            bindingState: bindingState,
                            isServerReadonly: isReadonly,
                            isServerManaged: server.isManaged,
                            readonlyReason: server.readonlyReason,
                            locale: locale,
                            disabled: isReadonly || bindingState == "readonly_external" || isBusy
                        ) {
                            onToggleHarness(hid)
                        }
                    }
                }
                .padding(.top, 2)
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            rowActionControls
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(
            RoundedRectangle(cornerRadius: 10)
                .fill(isHovered ? Color.primary.opacity(0.045) : Color(nsColor: .controlBackgroundColor).opacity(0.65))
        )
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke(
                    isHovered
                        ? Color.primary.opacity(colorSchemeContrast == .increased ? 0.35 : 0.16)
                        : Color.primary.opacity(colorSchemeContrast == .increased ? 0.20 : 0.07),
                    lineWidth: 1
                )
        )
        .zIndex(isHovered ? 10 : 0)
        .onHover { hovering in
            if reduceMotion {
                isHovered = hovering
            } else {
                withAnimation(.easeOut(duration: 0.12)) { isHovered = hovering }
            }
        }
    }

    private var leadingBadge: some View {
        ZStack {
            RoundedRectangle(cornerRadius: 8)
                .fill(leadingBadgeColor.opacity(0.14))
            if isReadonly {
                Image(systemName: "lock.fill")
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(.secondary)
            } else if hasIssue {
                Image(systemName: "exclamationmark.triangle.fill")
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(.red)
            } else if server.isDrifted {
                Image(systemName: "arrow.triangle.2.circlepath")
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(.orange)
            } else {
                Text("MCP")
                    .font(.system(size: 10.5, weight: .bold, design: .monospaced))
                    .foregroundStyle(leadingBadgeColor)
            }
        }
        .frame(width: 34, height: 34)
        .padding(.top, 2)
    }

    private var leadingBadgeColor: Color {
        if isReadonly { return .secondary }
        if hasIssue { return .red }
        if server.isDrifted { return .orange }
        return server.effectiveManagementState == "observed" ? .blue : .accentColor
    }

    private var rowActionControls: some View {
        HStack(spacing: 8) {
            if !isReadonly {
                if hasIssue {
                    Button(L10n.t("修复路径…", "Fix Path…", locale: locale), action: onFix)
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .controlSize(.regular)
                        .pointingHand()
                } else if server.isUnadoptedDrifted {
                    Button(L10n.t("选主源并采纳", "Choose Source & Adopt", locale: locale), action: onAdopt)
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .controlSize(.regular)
                        .pointingHand()
                } else if server.isManagedDrifted {
                    Button(L10n.t("解决漂移", "Resolve Drift", locale: locale), action: onResolveDrift)
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .controlSize(.regular)
                        .pointingHand()
                } else if !server.isAdopted {
                    Button(L10n.t("采纳", "Adopt", locale: locale), action: onAdopt)
                        .buttonStyle(.borderedProminent)
                        .controlSize(.regular)
                        .pointingHand()
                }
            }

            Button(action: onProbe) {
                HStack(spacing: 5) {
                    if isProbing {
                        ProgressView().controlSize(.mini)
                    } else {
                        Image(systemName: "waveform.path.ecg")
                            .font(.system(size: 11.5, weight: .semibold))
                    }
                    Text(isProbing
                         ? L10n.t("探测中…", "Probing…", locale: locale)
                         : L10n.t("测试连接", "Probe", locale: locale))
                }
            }
            .buttonStyle(.bordered)
            .controlSize(.regular)
            .disabled(isProbing)
            .pointingHand(!isProbing)
            .help(server.ownershipClass == "external_ephemeral"
                  ? L10n.t("外部动态宿主进程绑定原应用会话，独立探测可能返回不支持", "External ephemeral host binds parent session; standalone probe may return unsupported", locale: locale)
                  : L10n.t("执行真实 MCP JSON-RPC initialize + tools/list 协议探测", "Run live MCP JSON-RPC initialize + tools/list protocol probe", locale: locale))

            Button(L10n.t("查看配置", "Inspect", locale: locale), action: onInspect)
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .pointingHand()

            if !isReadonly {
                Button(role: .destructive, action: onDelete) {
                    Image(systemName: "trash")
                }
                .buttonStyle(.bordered)
                .tint(.red)
                .controlSize(.regular)
                .pointingHand()
                .help(L10n.t("生成删除计划（自动备份）", "Create delete plan (auto-backup)", locale: locale))
            }
        }
        .padding(.top, 4)
    }

    private func sourceColor(_ type: String?) -> Color {
        switch type {
        case "builtin": return .blue
        case "external_app": return .purple
        case "npx_cache": return .orange
        case "local_tool": return .cyan
        default: return .secondary
        }
    }

    private func transportTooltip(_ transport: String) -> String {
        switch transport.lowercased() {
        case "stdio": return L10n.t("本地子进程通信 (stdio)", "Local subprocess transport (stdio)", locale: locale)
        case "http", "sse", "streamable_http": return L10n.t("远程网络通信 (HTTP)", "Remote HTTP transport", locale: locale)
        default: return transport
        }
    }
}

// MARK: - 6-Harness Interactive Capsule Button

private struct MCPHarnessCapsuleButton: View {
    let harnessID: String
    let bindingState: String
    let isServerReadonly: Bool
    let isServerManaged: Bool
    let readonlyReason: String?
    let locale: AppLocale
    let disabled: Bool
    let action: () -> Void

    @Environment(\.colorSchemeContrast) private var colorSchemeContrast
    @State private var isHovered = false

    private var style: (bg: Color, fg: Color, border: Color, dashed: Bool, icon: String?) {
        switch bindingState {
        case "synced":
            return (
                Color.accentColor.opacity(isHovered ? 0.24 : 0.16),
                Color.accentColor,
                Color.accentColor.opacity(colorSchemeContrast == .increased ? 0.75 : 0.45),
                false,
                "checkmark"
            )
        case "drifted":
            return (
                Color.orange.opacity(isHovered ? 0.24 : 0.16),
                Color.orange,
                Color.orange.opacity(0.65),
                false,
                "exclamationmark.circle.fill"
            )
        case "unmanaged":
            return (
                Color.blue.opacity(isHovered ? 0.16 : 0.09),
                Color.blue,
                Color.blue.opacity(0.55),
                true,
                "eye"
            )
        case "broken_path":
            return (
                Color.red.opacity(isHovered ? 0.22 : 0.14),
                Color.red,
                Color.red.opacity(0.65),
                false,
                "exclamationmark.triangle.fill"
            )
        case "readonly_external":
            return (
                Color.secondary.opacity(0.10),
                Color.secondary,
                Color.secondary.opacity(0.30),
                false,
                "lock.fill"
            )
        default: // disabled
            return (
                Color.secondary.opacity(isHovered && !disabled ? 0.16 : 0.08),
                Color.secondary.opacity(isHovered && !disabled ? 0.95 : 0.72),
                Color.secondary.opacity(isHovered && !disabled ? 0.35 : 0.18),
                false,
                nil
            )
        }
    }

    private var tooltipText: String {
        let label = L10n.mcpHarnessLabel(harnessID)
        if isServerReadonly || bindingState == "readonly_external" {
            return readonlyReason ?? L10n.t(
                "\(label) · 外部只读托管，禁止启停或同步",
                "\(label) · External readonly host; toggling and syncing disabled",
                locale: locale
            )
        }
        switch bindingState {
        case "synced":
            return L10n.t(
                "\(label) · 已启用并同步 · 点击生成停用 Plan",
                "\(label) · Synced · Click to create disable plan",
                locale: locale
            )
        case "drifted":
            return L10n.t(
                "\(label) · 配置已漂移 · 点击打开漂移对比与同步",
                "\(label) · Drifted · Click to compare and sync",
                locale: locale
            )
        case "unmanaged":
            return L10n.t(
                "\(label) · 宿主观察态 · 点击采纳入主库存",
                "\(label) · Observed · Click to adopt into canonical store",
                locale: locale
            )
        case "broken_path":
            return L10n.t(
                "\(label) · 可执行路径失效 · 点击生成修复 Plan",
                "\(label) · Broken path · Click to create fix plan",
                locale: locale
            )
        default:
            if isServerManaged {
                return L10n.t(
                    "\(label) · 未启用 · 点击生成启用同步 Plan",
                    "\(label) · Disabled · Click to create enable plan",
                    locale: locale
                )
            }
            return L10n.t(
                "\(label) · 未启用 · 点击一步采纳并同步到此端",
                "\(label) · Disabled · Click to adopt and sync here",
                locale: locale
            )
        }
    }

    var body: some View {
        Button(action: action) {
            HStack(spacing: 4) {
                if let icon = style.icon {
                    Image(systemName: icon)
                        .font(.system(size: 9.5, weight: .bold))
                }
                Text(harnessID)
                    .font(.system(size: 10.5, weight: .semibold, design: .monospaced))
            }
            .padding(.horizontal, 8)
            .padding(.vertical, 3.5)
            .foregroundStyle(style.fg)
            .background(style.bg, in: Capsule())
            .overlay(
                Capsule().stroke(
                    style.border,
                    style: style.dashed
                        ? StrokeStyle(lineWidth: 1, dash: [3, 2])
                        : StrokeStyle(lineWidth: 1)
                )
            )
            .opacity(disabled && bindingState == "disabled" ? 0.45 : 1)
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .disabled(disabled)
        .pointingHand(!disabled)
        .onHover { isHovered = $0 }
        .help(tooltipText)
    }
}

private struct MCPHoverTooltipTag: View {
    let text: String
    let color: Color
    let tooltip: String
    @State private var isHovered = false

    var body: some View {
        StatusTag(text: text, color: color)
            .fixedSize()
            .onHover { isHovered = $0 }
            .overlay(alignment: .bottom) {
                if isHovered {
                    Text(tooltip)
                        .font(.system(size: 11.5, weight: .medium))
                        .foregroundStyle(.primary)
                        .fixedSize(horizontal: false, vertical: true)
                        .frame(maxWidth: 320, alignment: .leading)
                        .padding(.horizontal, 10)
                        .padding(.vertical, 6)
                        .background(
                            RoundedRectangle(cornerRadius: 7)
                                .fill(Color(nsColor: .controlBackgroundColor))
                                .shadow(color: .black.opacity(0.32), radius: 8, y: 3)
                        )
                        .overlay(
                            RoundedRectangle(cornerRadius: 7)
                                .stroke(Color.primary.opacity(0.18), lineWidth: 1)
                        )
                        .offset(y: 34)
                        .allowsHitTesting(false)
                        .zIndex(100)
                }
            }
    }
}

// MARK: - Plan Diff Preview Sheet (Mandatory Backup + Conflict/TTL Blocker)

struct MCPPlanPreviewSheet: View {
    @Bindable var store: AppStore
    let plan: SkillPlanDTO
    var onDismiss: (() -> Void)? = nil

    @Environment(\.colorSchemeContrast) private var colorSchemeContrast

    private var locale: AppLocale { store.locale }
    private var expired: Bool { plan.isExpired() }
    private var conflicts: [SkillPlanConflictDTO] { plan.conflicts ?? [] }
    private var risks: [String] { plan.risks ?? [] }
    private var fileDiffs: [MCPFileDiffDTO] { plan.mcp?.fileDiffs ?? [] }
    private var canConfirm: Bool { plan.canApply && !expired && !store.isApplyingMCPPlan && !store.isApplyingPlan }
    private var isDestructive: Bool { plan.kind == "mcp_delete" }

    private var statusBadge: (String, Color) {
        if expired {
            return (L10n.t("Plan 已过期", "Plan Expired", locale: locale), .red)
        }
        if !plan.canApply || !conflicts.isEmpty {
            return (L10n.t("存在阻断冲突", "Blocked by Conflicts", locale: locale), .red)
        }
        return (L10n.t("可安全应用", "Ready to Apply", locale: locale), .green)
    }

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 8) {
                        Text(L10n.mcpPlanKind(plan.kind, locale: locale))
                            .font(.title3.bold())
                        if let serverId = plan.mcp?.serverId ?? plan.mcpServerId, !serverId.isEmpty {
                            StatusTag(text: serverId, color: .accentColor)
                        }
                    }
                    HStack(spacing: 8) {
                        Text(L10n.t(
                            "执行前将自动备份受影响文件，操作完成后可在「日志与审计」一键回滚。",
                            "Affected files are backed up automatically before writing; one-click rollback is available in Logs & Audit.",
                            locale: locale
                        ))
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                    }
                    if let harnesses = plan.mcp?.affectedHarnesses, !harnesses.isEmpty {
                        HStack(spacing: 5) {
                            Text(L10n.t("影响客户端：", "Affected Harnesses:", locale: locale))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                            ForEach(harnesses, id: \.self) { h in
                                StatusTag(text: L10n.mcpHarnessLabel(h), color: .secondary)
                            }
                        }
                        .padding(.top, 2)
                    }
                }
                Spacer()
                StatusTag(text: statusBadge.0, color: statusBadge.1)
            }
            .padding(18)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    // Blocking conflicts / expired banner
                    if expired || !plan.canApply || !conflicts.isEmpty {
                        VStack(alignment: .leading, spacing: 8) {
                            HStack(spacing: 6) {
                                Image(systemName: "exclamationmark.octagon.fill")
                                    .foregroundStyle(.red)
                                Text(expired
                                     ? L10n.t("Plan 已过期（15 分钟 TTL）", "Plan Expired (15-min TTL)", locale: locale)
                                     : L10n.t("阻断冲突（已禁用确认按钮）", "Blocking Conflicts (Apply Disabled)", locale: locale))
                                    .font(SKFont.rowTitle)
                                    .foregroundStyle(.red)
                            }
                            if expired {
                                Text(L10n.t(
                                    "请点击下方「重新扫描并生成 Plan」以基于最新文件状态重新生成预览。",
                                    "Click \"Rescan & Rebuild Plan\" below to generate a fresh preview from current disk state.",
                                    locale: locale
                                ))
                                .font(SKFont.secondary)
                                .foregroundStyle(.primary)
                            }
                            ForEach(conflicts) { conflict in
                                VStack(alignment: .leading, spacing: 3) {
                                    HStack(spacing: 6) {
                                        if let code = conflict.code, !code.isEmpty {
                                            StatusTag(text: code, color: .red)
                                        }
                                        Text(conflict.path)
                                            .font(SKFont.mono)
                                            .foregroundStyle(.primary)
                                            .textSelection(.enabled)
                                    }
                                    if let msg = L10n.mcpErrorMessage(code: conflict.code, detail: nil, locale: locale) ?? conflict.message ?? conflict.reason, !msg.isEmpty {
                                        Text(msg)
                                            .font(SKFont.secondary)
                                            .foregroundStyle(.secondary)
                                            .fixedSize(horizontal: false, vertical: true)
                                    }
                                }
                                .padding(10)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 8))
                                .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.red.opacity(0.35), lineWidth: 1))
                            }
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.red.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.red.opacity(0.35), lineWidth: 1))
                    }

                    // Risks
                    if !risks.isEmpty {
                        VStack(alignment: .leading, spacing: 6) {
                            HStack(spacing: 6) {
                                Image(systemName: "info.circle.fill")
                                    .foregroundStyle(.orange)
                                Text(L10n.t("变更说明与风险提示", "Change Notes & Risk Warnings", locale: locale))
                                    .font(SKFont.secondary.weight(.semibold))
                            }
                            ForEach(risks, id: \.self) { risk in
                                Text("• \(risk)")
                                    .font(SKFont.secondary)
                                    .foregroundStyle(.secondary)
                                    .fixedSize(horizontal: false, vertical: true)
                            }
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.orange.opacity(0.28), lineWidth: 1))
                    }

                    // Redacted File Diffs (Content layer: solid high-contrast surface, zero glass)
                    if !fileDiffs.isEmpty {
                        VStack(alignment: .leading, spacing: 10) {
                            HStack {
                                Text(L10n.t("影响路径与脱敏 Diff 预览 (\(fileDiffs.count))", "Affected Paths & Redacted Diffs (\(fileDiffs.count))", locale: locale))
                                    .font(SKFont.cardTitle)
                                Spacer()
                                StatusTag(text: L10n.t("全链路已脱敏", "Redacted", locale: locale), color: .secondary)
                            }

                            ForEach(fileDiffs) { diff in
                                MCPFileDiffCard(diff: diff, locale: locale, increasedContrast: colorSchemeContrast == .increased)
                            }
                        }
                    } else if let changes = plan.fileChanges, !changes.isEmpty {
                        VStack(alignment: .leading, spacing: 6) {
                            Text(L10n.t("文件变更 (\(changes.count))", "File Changes (\(changes.count))", locale: locale))
                                .font(SKFont.cardTitle)
                            ForEach(changes) { c in
                                HStack(spacing: 8) {
                                    StatusTag(text: c.kind.uppercased(), color: .accentColor)
                                    Text(c.path)
                                        .font(SKFont.mono)
                                        .textSelection(.enabled)
                                }
                            }
                        }
                    } else if let actions = plan.actions, !actions.isEmpty {
                        VStack(alignment: .leading, spacing: 6) {
                            Text(L10n.t("计划动作 (\(actions.count))", "Planned Actions (\(actions.count))", locale: locale))
                                .font(SKFont.cardTitle)
                            ForEach(actions) { action in
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(action.description ?? action.summary ?? action.kind ?? "-")
                                        .font(SKFont.body)
                                    if let path = action.targetPath, !path.isEmpty {
                                        Text(path)
                                            .font(SKFont.mono)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                            }
                        }
                    }

                    if let err = store.mcpPlanError ?? store.mcpError, !err.isEmpty {
                        HStack(spacing: 8) {
                            Image(systemName: "xmark.octagon.fill").foregroundStyle(.red)
                            Text(err)
                                .font(SKFont.secondary)
                                .foregroundStyle(.red)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        .padding(10)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.red.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
                    }
                }
                .padding(18)
            }

            Divider()

            HStack(spacing: 10) {
                Button(L10n.t("取消", "Cancel", locale: locale)) {
                    if let onDismiss {
                        onDismiss()
                    } else {
                        store.dismissPendingMCPPlan()
                    }
                }
                .keyboardShortcut(.cancelAction)
                .pointingHand()

                Spacer()

                if !plan.canApply || expired {
                    Button {
                        Task { await store.retryPendingMCPPlan() }
                    } label: {
                        Label(
                            L10n.t("重新扫描并生成 Plan", "Rescan & Rebuild Plan", locale: locale),
                            systemImage: "arrow.clockwise"
                        )
                    }
                    .buttonStyle(.bordered)
                    .disabled(store.isScanningMCP)
                    .pointingHand(!store.isScanningMCP)
                }

                Button(role: isDestructive ? .destructive : nil) {
                    Task {
                        if onDismiss != nil {
                            await store.applyPendingPlan(skipBackup: false)
                        } else {
                            _ = await store.applyPendingMCPPlan()
                        }
                    }
                } label: {
                    HStack(spacing: 6) {
                        if store.isApplyingMCPPlan || store.isApplyingPlan {
                            ProgressView().controlSize(.mini)
                        }
                        Text(confirmButtonTitle)
                    }
                }
                .buttonStyle(.borderedProminent)
                .tint(isDestructive ? .red : .accentColor)
                .disabled(!canConfirm)
                .pointingHand(canConfirm)
            }
            .padding(16)
        }
        .frame(width: 740, height: 560)
    }

    private var confirmButtonTitle: String {
        if store.isApplyingMCPPlan || store.isApplyingPlan {
            return isDestructive
                ? L10n.t("备份并删除中…", "Backing up & Deleting…", locale: locale)
                : L10n.t("备份并应用中…", "Backing up & Applying…", locale: locale)
        }
        return isDestructive
            ? L10n.t("备份并删除", "Backup & Delete", locale: locale)
            : L10n.t("备份并应用", "Backup & Apply", locale: locale)
    }
}

private struct MCPFileDiffCard: View {
    let diff: MCPFileDiffDTO
    let locale: AppLocale
    let increasedContrast: Bool

    private var kindColor: Color {
        switch diff.kind.lowercased() {
        case "created", "added": return .green
        case "deleted", "removed": return .red
        case "modified": return .orange
        default: return .secondary
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 8) {
                if let harness = diff.harness, !harness.isEmpty {
                    StatusTag(text: L10n.mcpHarnessLabel(harness), color: harness == "canonical" ? .purple : .accentColor)
                }
                StatusTag(text: diff.kind.uppercased(), color: kindColor)
                Text(diff.path)
                    .font(.system(size: 11.5, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.middle)
                    .textSelection(.enabled)
                Spacer()
                Button {
                    NSPasteboard.general.clearContents()
                    NSPasteboard.general.setString(diff.path, forType: .string)
                } label: {
                    Image(systemName: "doc.on.doc")
                        .font(.system(size: 11))
                }
                .buttonStyle(.plain)
                .foregroundStyle(.secondary)
                .pointingHand()
                .help(L10n.t("复制路径", "Copy Path", locale: locale))
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            .background(Color(nsColor: .controlBackgroundColor))

            Divider()

            let lines = diff.unifiedDiff.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
            if lines.isEmpty || (lines.count == 1 && lines[0].isEmpty) {
                Text(L10n.t("（无文本行差异）", "(No text diff lines)", locale: locale))
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
                    .padding(12)
            } else {
                ScrollView(.horizontal, showsIndicators: true) {
                    VStack(alignment: .leading, spacing: 1) {
                        ForEach(Array(lines.enumerated()), id: \.offset) { _, line in
                            Text(line.isEmpty ? " " : line)
                                .font(.system(size: 11.5, design: .monospaced))
                                .foregroundStyle(diffLineForeground(line))
                                .padding(.horizontal, 12)
                                .padding(.vertical, 2)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(diffLineBackground(line))
                                .textSelection(.enabled)
                        }
                    }
                    .padding(.vertical, 6)
                }
                .background(Color(nsColor: .textBackgroundColor))
            }
        }
        .clipShape(RoundedRectangle(cornerRadius: 10))
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke(Color.primary.opacity(increasedContrast ? 0.30 : 0.14), lineWidth: 1)
        )
    }

    private func diffLineForeground(_ line: String) -> Color {
        if line.hasPrefix("+++") || line.hasPrefix("---") {
            return .secondary
        }
        if line.hasPrefix("+") {
            return .green
        }
        if line.hasPrefix("-") {
            return .red
        }
        if line.hasPrefix("@@") {
            return .cyan
        }
        return .primary.opacity(0.88)
    }

    private func diffLineBackground(_ line: String) -> Color {
        if line.hasPrefix("+++") || line.hasPrefix("---") {
            return .clear
        }
        if line.hasPrefix("+") {
            return Color.green.opacity(0.11)
        }
        if line.hasPrefix("-") {
            return Color.red.opacity(0.11)
        }
        if line.hasPrefix("@@") {
            return Color.cyan.opacity(0.08)
        }
        return .clear
    }
}

// MARK: - Drift Comparison & Canonical Source Selection Sheet

private struct MCPDriftAdoptSheet: View {
    @Bindable var store: AppStore
    let server: MCPServerItemDTO
    let initialSourceHarness: String?
    let initialBindTargets: [String]
    let guidanceMessage: String?
    let onClose: () -> Void

    @State private var syncDirection: String = "push_canonical" // push_canonical | pull_harness
    @State private var selectedSourceHarness: String = ""
    @State private var alignOtherHarnesses: Bool = true
    @State private var selectedPushTargets: Set<String> = []
    @State private var submitting = false

    private var locale: AppLocale { store.locale }
    private var isManagedDrift: Bool { server.isAdopted }

    private var orderedVariants: [MCPVariantSnapshotDTO] {
        guard let variants = server.variants else { return [] }
        return MCPHarness.all.compactMap { variants[$0] }
    }

    private var candidateHarnesses: [String] {
        let variantHarnesses = orderedVariants.map(\.harness)
        if !variantHarnesses.isEmpty {
            return variantHarnesses
        }
        return server.activeHarnessList
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text(isManagedDrift
                         ? L10n.t("解决跨端漂移 · \(server.name)", "Resolve Drift · \(server.name)", locale: locale)
                         : L10n.t("选主源并采纳 · \(server.name)", "Choose Source & Adopt · \(server.name)", locale: locale))
                        .font(.title3.bold())
                    Text(isManagedDrift
                         ? L10n.t(
                            "检测到已绑定客户端配置与主库存不一致，请选择以主库存覆盖或从指定客户端反向拉取。",
                            "One or more bound harnesses differ from canonical store. Push canonical or pull a harness variant.",
                            locale: locale
                         )
                         : L10n.t(
                            "该 MCP 尚未进入统一主库存，请明确选择一份配置作为权威主源。",
                            "This MCP server is not yet in the canonical store. Choose one harness as the primary source.",
                            locale: locale
                         ))
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                StatusTag(
                    text: L10n.mcpManagementState(server.effectiveManagementState, locale: locale),
                    color: .orange
                )
            }
            .padding(18)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    if let error = store.mcpDriftAdoptError, !error.isEmpty {
                        HStack(alignment: .top, spacing: 8) {
                            Image(systemName: "exclamationmark.octagon.fill")
                                .foregroundStyle(.red)
                                .padding(.top, 1)
                            Text(error)
                                .font(SKFont.secondary)
                                .foregroundStyle(.red)
                                .fixedSize(horizontal: false, vertical: true)
                            Spacer()
                            Button {
                                store.mcpDriftAdoptError = nil
                            } label: {
                                Image(systemName: "xmark")
                                    .font(.system(size: 11, weight: .semibold))
                                    .foregroundStyle(.secondary)
                            }
                            .buttonStyle(.plain)
                            .pointingHand()
                        }
                        .padding(10)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.red.opacity(0.09), in: RoundedRectangle(cornerRadius: 8))
                        .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.red.opacity(0.32), lineWidth: 1))
                    }

                    if !isManagedDrift, let guidance = guidanceMessage, !guidance.isEmpty {
                        HStack(alignment: .top, spacing: 8) {
                            Image(systemName: "info.circle.fill")
                                .foregroundStyle(.orange)
                                .padding(.top, 1)
                            Text(guidance)
                                .font(SKFont.secondary)
                                .foregroundStyle(.primary)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        .padding(10)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.orange.opacity(0.09), in: RoundedRectangle(cornerRadius: 8))
                        .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.orange.opacity(0.30), lineWidth: 1))
                    }

                    if isManagedDrift {
                        VStack(alignment: .leading, spacing: 8) {
                            Text(L10n.t("同步方向", "Sync Direction", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            Picker("", selection: $syncDirection) {
                                Text(L10n.t("推送主库存覆盖漂移端", "Push Canonical to Drifted Harnesses", locale: locale))
                                    .tag("push_canonical")
                                Text(L10n.t("拉取某端配置更新主库存", "Pull Harness into Canonical Store", locale: locale))
                                    .tag("pull_harness")
                            }
                            .pickerStyle(.radioGroup)
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                    } else {
                        Toggle(
                            L10n.t("同时将其他差异端对齐到此主源", "Also align other differing harnesses to this canonical source", locale: locale),
                            isOn: $alignOtherHarnesses
                        )
                        .pointingHand()

                        if !initialBindTargets.isEmpty {
                            HStack(spacing: 6) {
                                Text(L10n.t("采纳后附带同步目标：", "Will also sync to:", locale: locale))
                                    .font(SKFont.secondary)
                                    .foregroundStyle(.secondary)
                                ForEach(initialBindTargets, id: \.self) { target in
                                    StatusTag(text: L10n.mcpHarnessLabel(target), color: .accentColor)
                                }
                            }
                        }
                    }

                    // Variant comparison cards
                    VStack(alignment: .leading, spacing: 10) {
                        Text(L10n.t("各端脱敏配置对比", "Per-Harness Redacted Definitions", locale: locale))
                            .font(SKFont.cardTitle)

                        if orderedVariants.isEmpty {
                            Text(L10n.t("未返回多端变体明细，将基于当前扫描状态生成同步计划。", "No variant snapshots returned; sync plan will use current scan state.", locale: locale))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                        } else {
                            ForEach(orderedVariants) { variant in
                                variantCard(variant)
                            }
                        }
                    }
                }
                .padding(18)
            }

            Divider()

            HStack(spacing: 10) {
                Button(L10n.t("取消", "Cancel", locale: locale), action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
                Spacer()
                Button {
                    submitSelection()
                } label: {
                    HStack(spacing: 6) {
                        if submitting {
                            ProgressView().controlSize(.mini)
                        }
                        Text(L10n.t("生成 Diff 预览…", "Preview Diff Plan…", locale: locale))
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(submitting || !isSelectionValid)
                .pointingHand(!submitting && isSelectionValid)
            }
            .padding(16)
        }
        .frame(width: 700, height: 540)
        .onAppear {
            if selectedSourceHarness.isEmpty {
                if let initial = initialSourceHarness, candidateHarnesses.contains(initial) {
                    selectedSourceHarness = initial
                } else {
                    selectedSourceHarness = server.originHarness ?? candidateHarnesses.first ?? ""
                }
            }
            if selectedPushTargets.isEmpty {
                let drifted = server.effectiveDriftedHarnesses
                selectedPushTargets = Set(drifted.isEmpty ? candidateHarnesses : drifted)
            }
        }
    }

    private var isSelectionValid: Bool {
        if isManagedDrift {
            if syncDirection == "pull_harness" {
                return !selectedSourceHarness.isEmpty
            }
            return !selectedPushTargets.isEmpty
        }
        return !selectedSourceHarness.isEmpty
    }

    private func variantCard(_ variant: MCPVariantSnapshotDTO) -> some View {
        let needsSourceSelection = !isManagedDrift || syncDirection == "pull_harness"
        let isSelectedSource = selectedSourceHarness == variant.harness
        let isSelectedPush = selectedPushTargets.contains(variant.harness)

        return VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                if needsSourceSelection {
                    Button {
                        selectedSourceHarness = variant.harness
                    } label: {
                        HStack(spacing: 6) {
                            Image(systemName: isSelectedSource ? "largecircle.fill.circle" : "circle")
                                .foregroundStyle(isSelectedSource ? Color.accentColor : Color.secondary)
                            Text(L10n.mcpHarnessLabel(variant.harness))
                                .font(SKFont.rowTitle)
                        }
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                } else {
                    Toggle(isOn: Binding(
                        get: { isSelectedPush },
                        set: { enabled in
                            if enabled { selectedPushTargets.insert(variant.harness) }
                            else { selectedPushTargets.remove(variant.harness) }
                        }
                    )) {
                        Text(L10n.mcpHarnessLabel(variant.harness))
                            .font(SKFont.rowTitle)
                    }
                    .pointingHand()
                }

                StatusTag(
                    text: L10n.mcpBindingState(variant.bindingState, locale: locale),
                    color: variant.bindingState == "drifted" ? .orange : (variant.bindingState == "synced" ? .green : .blue)
                )
                if !variant.fingerprint.isEmpty {
                    Text(String(variant.fingerprint.prefix(12)))
                        .font(.system(size: 10.5, design: .monospaced))
                        .foregroundStyle(.tertiary)
                }
                Spacer()
                Text(variant.transport)
                    .font(.system(size: 11, design: .monospaced))
                    .foregroundStyle(.secondary)
            }

            Text(variant.configPath)
                .font(.system(size: 11.5, design: .monospaced))
                .foregroundStyle(.secondary)
                .textSelection(.enabled)

            if let diffSummary = variant.diffSummary, !diffSummary.isEmpty {
                Text(diffSummary)
                    .font(SKFont.secondary)
                    .foregroundStyle(.orange)
            }

            VStack(alignment: .leading, spacing: 4) {
                Text(variant.displayCommandLine)
                    .font(.system(size: 12, design: .monospaced))
                    .textSelection(.enabled)
                if let env = variant.maskedEnv, !env.isEmpty {
                    Text("env: \(env.keys.sorted().map { "\($0)=\(env[$0] ?? "••••••••")" }.joined(separator: ", "))")
                        .font(.system(size: 11.5, design: .monospaced))
                        .foregroundStyle(.secondary)
                        .textSelection(.enabled)
                }
                if let headers = variant.maskedHeaders, !headers.isEmpty {
                    Text("headers: \(headers.keys.sorted().map { "\($0)=\(headers[$0] ?? "••••••••")" }.joined(separator: ", "))")
                        .font(.system(size: 11.5, design: .monospaced))
                        .foregroundStyle(.secondary)
                        .textSelection(.enabled)
                }
            }
            .padding(10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color(nsColor: .textBackgroundColor), in: RoundedRectangle(cornerRadius: 8))
        }
        .padding(12)
        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke(
                    (needsSourceSelection && isSelectedSource) || (!needsSourceSelection && isSelectedPush)
                        ? Color.accentColor.opacity(0.65)
                        : Color.primary.opacity(0.12),
                    lineWidth: (needsSourceSelection && isSelectedSource) ? 1.5 : 1
                )
        )
    }

    private func submitSelection() {
        submitting = true
        Task {
            if isManagedDrift {
                if syncDirection == "pull_harness" {
                    let targets = candidateHarnesses.filter { $0 != selectedSourceHarness }
                    _ = await store.requestMCPSyncPlan(
                        server: server,
                        direction: "pull_harness",
                        sourceHarness: selectedSourceHarness,
                        targetHarnesses: targets
                    )
                } else {
                    let targets = MCPHarness.all.filter { selectedPushTargets.contains($0) }
                    _ = await store.requestMCPSyncPlan(
                        server: server,
                        direction: "push_canonical",
                        targetHarnesses: targets
                    )
                }
            } else {
                _ = await store.requestMCPAdoptPlan(
                    server: server,
                    sourceHarness: selectedSourceHarness,
                    alignOtherHarnesses: alignOtherHarnesses,
                    bindTargets: initialBindTargets
                )
            }
            submitting = false
        }
    }
}

// MARK: - MCP Configuration Detail Sheet (Full Redacted Details + Config Paths)

private struct MCPDetailSheet: View {
    @Bindable var store: AppStore
    let initialServer: MCPServerItemDTO
    let onEdit: (MCPServerItemDTO) -> Void
    let onAdopt: (MCPServerItemDTO) -> Void
    let onResolveDrift: (MCPServerItemDTO) -> Void
    let onFix: (MCPServerItemDTO, String?) -> Void
    let onDelete: (MCPServerItemDTO) -> Void
    let onClose: () -> Void

    @State private var toolSearch = ""
    @State private var toolsExpanded = true

    private var locale: AppLocale { store.locale }
    private var isProbing: Bool { store.probingMCPServerIDs.contains(server.id) }
    private var activeProbe: MCPProbeResultDTO? { store.probeResult(for: server) }
    private var server: MCPServerItemDTO {
        if let loaded = store.selectedMCPDetail, loaded.id == initialServer.id {
            return loaded
        }
        if let fresh = store.mcpServers.first(where: { $0.id == initialServer.id }) {
            return fresh
        }
        return initialServer
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 8) {
                        Text(server.name)
                            .font(.title3.bold())
                        StatusTag(
                            text: L10n.mcpManagementState(server.effectiveManagementState, locale: locale),
                            color: server.isExternalReadonly ? .secondary : (server.isDrifted ? .orange : (server.effectiveManagementState == "managed" ? .green : .blue))
                        )
                        if let ownership = server.ownershipClass {
                            StatusTag(text: L10n.mcpOwnershipClass(ownership, locale: locale), color: .secondary)
                        }
                    }
                    Text("\(L10n.t("通信方式", "Transport", locale: locale)): \(server.transport) · \(L10n.t("参数 / Env / Header / URL 全链路脱敏", "Full-chain redaction active", locale: locale))")
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                if store.isLoadingMCPDetail {
                    ProgressView().controlSize(.small)
                }
                Button {
                    Task { _ = await store.probeMCPServer(id: server.id) }
                } label: {
                    HStack(spacing: 5) {
                        if isProbing {
                            ProgressView().controlSize(.mini)
                        } else {
                            Image(systemName: "waveform.path.ecg")
                                .font(.system(size: 11.5, weight: .semibold))
                        }
                        Text(isProbing
                             ? L10n.t("探测中…", "Probing…", locale: locale)
                             : L10n.t("协议探测", "Protocol Probe", locale: locale))
                    }
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .disabled(isProbing)
                .pointingHand(!isProbing)
            }
            .padding(16)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    if server.isExternalReadonly {
                        HStack(alignment: .top, spacing: 8) {
                            Image(systemName: "lock.fill")
                                .foregroundStyle(.secondary)
                                .padding(.top, 2)
                            VStack(alignment: .leading, spacing: 2) {
                                Text(L10n.t("外部只读保护已启用", "External Readonly Guard Active", locale: locale))
                                    .font(SKFont.rowTitle)
                                Text(server.readonlyReason ?? L10n.t(
                                    "该服务由外部宿主或插件生命周期接管，仅支持只读查看。",
                                    "Managed by an external host or plugin lifecycle. Read-only inspection only.",
                                    locale: locale
                                ))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                            }
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.secondary.opacity(0.10), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                    }

                    if let src = server.sourceLabel, !src.isEmpty {
                        HStack(alignment: .center, spacing: 10) {
                            StatusTag(text: src, color: .blue)
                                .fixedSize()
                            if let detail = server.sourceDetail, !detail.isEmpty {
                                Text(detail)
                                    .font(SKFont.secondary)
                                    .foregroundStyle(.secondary)
                                    .fixedSize(horizontal: false, vertical: true)
                            }
                        }
                    }

                    // Redacted Definition Card
                    VStack(alignment: .leading, spacing: 8) {
                        Text(L10n.t("脱敏运行定义", "Redacted Definition", locale: locale))
                            .font(SKFont.secondary.weight(.semibold))
                            .foregroundStyle(.secondary)
                        VStack(alignment: .leading, spacing: 6) {
                            if let cmd = server.effectiveCommand, !cmd.isEmpty {
                                Text("command: \(cmd)")
                                    .textSelection(.enabled)
                            }
                            if !server.effectiveArgs.isEmpty {
                                Text("args: \(server.effectiveArgs.joined(separator: " "))")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                            if let url = server.url, !url.isEmpty {
                                Text("url: \(url)")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                            if let cwd = server.cwd, !cwd.isEmpty {
                                Text("cwd: \(cwd)")
                                    .textSelection(.enabled)
                            }
                            if let timeout = server.timeoutMs, timeout > 0 {
                                Text("timeoutMs: \(timeout)")
                            }
                            if let env = server.maskedEnv, !env.isEmpty {
                                Text("env: \(env.keys.sorted().map { "\($0)=\(env[$0] ?? "••••••••")" }.joined(separator: ", "))")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                            if let headers = server.maskedHeaders, !headers.isEmpty {
                                Text("headers: \(headers.keys.sorted().map { "\($0)=\(headers[$0] ?? "••••••••")" }.joined(separator: ", "))")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                        }
                        .font(.system(size: 12, design: .monospaced))
                        .foregroundStyle(.primary)
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color(nsColor: .textBackgroundColor), in: RoundedRectangle(cornerRadius: 9))
                        .overlay(RoundedRectangle(cornerRadius: 9).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                    }

                    if let secretRefs = server.secretRefs, !secretRefs.isEmpty {
                        VStack(alignment: .leading, spacing: 6) {
                            Text(L10n.t("引用的保险库 Secret", "Referenced Vault Secrets", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            HStack(spacing: 6) {
                                ForEach(secretRefs, id: \.self) { ref in
                                    StatusTag(text: "${secret:\(ref)}", color: .purple)
                                }
                            }
                        }
                    }

                    // Phase 2 Protocol Probe Summary & Searchable Tool List
                    if let probe = activeProbe {
                        MCPProbeResultDetailCard(
                            probe: probe,
                            locale: locale,
                            toolSearch: $toolSearch,
                            toolsExpanded: $toolsExpanded
                        )
                    }

                    // Issues
                    if !server.issues.isEmpty {
                        VStack(alignment: .leading, spacing: 8) {
                            Text(L10n.t("健康诊断问题 (\(server.issues.count))", "Health Issues (\(server.issues.count))", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.orange)
                            ForEach(server.issues) { issue in
                                VStack(alignment: .leading, spacing: 4) {
                                    HStack {
                                        StatusTag(text: L10n.mcpHarnessLabel(issue.harness), color: .orange)
                                        Text(issue.configPath)
                                            .font(.system(size: 11.5, design: .monospaced))
                                            .foregroundStyle(.secondary)
                                            .textSelection(.enabled)
                                    }
                                    Text(issue.reason)
                                        .font(SKFont.secondary)
                                        .foregroundStyle(.primary)
                                    if let cur = issue.currentCommand, !cur.isEmpty {
                                        Text("- \(cur)")
                                            .font(.system(size: 11.5, design: .monospaced))
                                            .foregroundStyle(.red)
                                    }
                                    if let sug = issue.suggestedCommand, !sug.isEmpty {
                                        Text("+ \(sug)")
                                            .font(.system(size: 11.5, design: .monospaced))
                                            .foregroundStyle(.green)
                                    }
                                }
                                .padding(10)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color.orange.opacity(0.08), in: RoundedRectangle(cornerRadius: 9))
                                .overlay(RoundedRectangle(cornerRadius: 9).stroke(Color.orange.opacity(0.28), lineWidth: 1))
                            }
                        }
                    }

                    // 6-Harness States & Config Paths
                    VStack(alignment: .leading, spacing: 8) {
                        Text(L10n.t("6 端状态与配置文件路径", "6-Harness States & Config Paths", locale: locale))
                            .font(SKFont.secondary.weight(.semibold))
                            .foregroundStyle(.secondary)
                        VStack(spacing: 0) {
                            ForEach(MCPHarness.all, id: \.self) { hid in
                                let state = server.bindingState(for: hid)
                                let path = server.configPaths?[hid] ?? server.variants?[hid]?.configPath ?? "-"
                                HStack(spacing: 10) {
                                    Text(L10n.mcpHarnessLabel(hid))
                                        .font(.system(size: 12, weight: .semibold))
                                        .frame(width: 90, alignment: .leading)
                                    StatusTag(
                                        text: L10n.mcpBindingState(state, locale: locale),
                                        color: bindingTagColor(state)
                                    )
                                    Text(path)
                                        .font(.system(size: 11.5, design: .monospaced))
                                        .foregroundStyle(.secondary)
                                        .lineLimit(1)
                                        .truncationMode(.middle)
                                        .textSelection(.enabled)
                                    Spacer()
                                }
                                .padding(.horizontal, 12)
                                .padding(.vertical, 8)
                                if hid != MCPHarness.all.last {
                                    Divider().opacity(0.45)
                                }
                            }
                        }
                        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 9))
                        .overlay(RoundedRectangle(cornerRadius: 9).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                    }
                }
                .padding(16)
            }

            Divider()

            HStack(spacing: 8) {
                if !server.isExternalReadonly {
                    Button(L10n.t("删除 MCP…", "Delete MCP…", locale: locale), role: .destructive) {
                        onDelete(server)
                    }
                    .buttonStyle(.bordered)
                    .tint(.red)
                    .pointingHand()
                }
                Spacer()
                Button(L10n.t("关闭", "Close", locale: locale), action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
                if !server.isExternalReadonly {
                    Button(L10n.t("编辑配置…", "Edit…", locale: locale)) {
                        onEdit(server)
                    }
                    .buttonStyle(.bordered)
                    .pointingHand()

                    if let firstIssue = server.issues.first {
                        Button(L10n.t("修复路径…", "Fix Path…", locale: locale)) {
                            onFix(server, firstIssue.harness)
                        }
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .pointingHand()
                    } else if server.isUnadoptedDrifted {
                        Button(L10n.t("选主源并采纳…", "Choose Source & Adopt…", locale: locale)) {
                            onAdopt(server)
                        }
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .pointingHand()
                    } else if server.isManagedDrifted {
                        Button(L10n.t("解决漂移…", "Resolve Drift…", locale: locale)) {
                            onResolveDrift(server)
                        }
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                        .pointingHand()
                    } else if !server.isAdopted {
                        Button(L10n.t("采纳入主库存…", "Adopt…", locale: locale)) {
                            onAdopt(server)
                        }
                        .buttonStyle(.borderedProminent)
                        .pointingHand()
                    }
                }
            }
            .padding(14)
        }
        .frame(width: 680, height: 540)
    }

    private func bindingTagColor(_ state: String) -> Color {
        switch state {
        case "synced": return .green
        case "drifted": return .orange
        case "unmanaged": return .blue
        case "broken_path": return .red
        default: return .secondary
        }
    }
}

// MARK: - Create / Edit MCP Sheet (Routes Through Plan Diff Preview)

private struct MCPUpsertSheet: View {
    @Bindable var store: AppStore
    let editingServer: MCPServerItemDTO?
    let onClose: () -> Void

    @State private var name = ""
    @State private var transport = "stdio"
    @State private var command = ""
    @State private var argsText = ""
    @State private var url = ""
    @State private var cwd = ""
    @State private var envText = ""
    @State private var headersText = ""
    @State private var targetSelection: [String: Bool] = [
        "codex": true,
        "antigravity": true,
        "claude": true,
        "cursor": true,
        "opencode": false,
        "gemini": true,
    ]
    @State private var submitting = false

    private var locale: AppLocale { store.locale }
    private var isEditing: Bool { editingServer != nil }

    private var isValid: Bool {
        let trimmedName = name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !trimmedName.isEmpty else { return false }
        if transport == "http" {
            return !url.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
        }
        return !command.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text(isEditing
                     ? L10n.t("编辑 MCP 服务器 · \(editingServer?.name ?? "")", "Edit MCP Server · \(editingServer?.name ?? "")", locale: locale)
                     : L10n.t("新增 MCP 服务器", "Add MCP Server", locale: locale))
                    .font(.title3.bold())
                Spacer()
                Button(L10n.t("取消", "Cancel", locale: locale), action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
            }
            .padding(16)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if let err = store.mcpUpsertError, !err.isEmpty {
                        HStack(alignment: .top, spacing: 8) {
                            Image(systemName: "exclamationmark.octagon.fill")
                                .foregroundStyle(.red)
                                .padding(.top, 1)
                            Text(err)
                                .font(SKFont.secondary)
                                .foregroundStyle(.red)
                                .fixedSize(horizontal: false, vertical: true)
                            Spacer()
                            Button {
                                store.mcpUpsertError = nil
                            } label: {
                                Image(systemName: "xmark")
                                    .font(.system(size: 11, weight: .semibold))
                                    .foregroundStyle(.secondary)
                            }
                            .buttonStyle(.plain)
                            .pointingHand()
                        }
                        .padding(10)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.red.opacity(0.09), in: RoundedRectangle(cornerRadius: 8))
                        .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.red.opacity(0.32), lineWidth: 1))
                    }

                    VStack(alignment: .leading, spacing: 5) {
                        Text(L10n.t("服务名称", "Server Name", locale: locale))
                            .font(SKFont.secondary.weight(.semibold))
                            .foregroundStyle(.secondary)
                        TextField(L10n.t("例如：codegraph", "e.g. codegraph", locale: locale), text: $name)
                            .textFieldStyle(.roundedBorder)
                            .disabled(isEditing)
                    }

                    VStack(alignment: .leading, spacing: 5) {
                        Text(L10n.t("传输方式", "Transport", locale: locale))
                            .font(SKFont.secondary.weight(.semibold))
                            .foregroundStyle(.secondary)
                        Picker("", selection: $transport) {
                            Text("stdio").tag("stdio")
                            Text("http").tag("http")
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                        .frame(width: 200)
                    }

                    if transport == "stdio" {
                        VStack(alignment: .leading, spacing: 5) {
                            Text(L10n.t("执行命令", "Command", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            TextField(L10n.t("例如：npx 或 codegraph", "e.g. npx or codegraph", locale: locale), text: $command)
                                .textFieldStyle(.roundedBorder)
                        }
                        VStack(alignment: .leading, spacing: 5) {
                            Text(L10n.t("参数（空格分隔）", "Args (space-separated)", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            TextField(L10n.t("例如：-y @modelcontextprotocol/server-filesystem", "e.g. -y mcp-server", locale: locale), text: $argsText)
                                .textFieldStyle(.roundedBorder)
                        }
                        VStack(alignment: .leading, spacing: 5) {
                            Text(L10n.t("工作目录（可选）", "Working Directory (optional)", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            TextField("/path/to/workdir", text: $cwd)
                                .textFieldStyle(.roundedBorder)
                        }
                    } else {
                        VStack(alignment: .leading, spacing: 5) {
                            Text("URL")
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            TextField("https://mcp.example.com/sse", text: $url)
                                .textFieldStyle(.roundedBorder)
                        }
                        VStack(alignment: .leading, spacing: 5) {
                            Text(L10n.t("HTTP Headers（每行 KEY=VALUE，可选）", "HTTP Headers (KEY=VALUE per line, optional)", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            TextEditor(text: $headersText)
                                .font(.system(size: 12, design: .monospaced))
                                .frame(height: 62)
                                .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.primary.opacity(0.16), lineWidth: 1))
                        }
                    }

                    VStack(alignment: .leading, spacing: 5) {
                        HStack {
                            Text(L10n.t("环境变量（每行 KEY=VALUE，可选）", "Environment Variables (KEY=VALUE per line, optional)", locale: locale))
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            Spacer()
                            if !store.mcpSecrets.isEmpty {
                                Menu {
                                    ForEach(store.mcpSecrets) { secret in
                                        Button("${secret:\(secret.name)}") {
                                            insertSecretIntoEnv(secret.name)
                                        }
                                    }
                                } label: {
                                    Label(
                                        L10n.t("插入 Secret 占位符", "Insert Secret Placeholder", locale: locale),
                                        systemImage: "key.fill"
                                    )
                                    .font(.system(size: 11.5, weight: .medium))
                                }
                                .menuStyle(.borderlessButton)
                                .fixedSize()
                                .pointingHand()
                            }
                        }
                        TextEditor(text: $envText)
                            .font(.system(size: 12, design: .monospaced))
                            .frame(height: 68)
                            .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.primary.opacity(0.16), lineWidth: 1))
                        HStack(spacing: 6) {
                            Image(systemName: "key.fill")
                                .font(.system(size: 10.5))
                                .foregroundStyle(.purple)
                            Text(L10n.t(
                                "支持使用 ${secret:KEY_NAME} 引用 0600 保险库密钥（适用于 Env、Headers、Args、URL，主库存不落明文）。",
                                "Use ${secret:KEY_NAME} to reference 0600 Vault secrets in Env, Headers, Args, or URL (no plaintext in registry).",
                                locale: locale
                            ))
                            .font(.system(size: 11))
                            .foregroundStyle(.secondary)
                            .fixedSize(horizontal: false, vertical: true)
                        }
                        if !store.mcpSecrets.isEmpty {
                            ScrollView(.horizontal, showsIndicators: false) {
                                HStack(spacing: 6) {
                                    ForEach(store.mcpSecrets) { secret in
                                        Button {
                                            if transport == "http" {
                                                insertSecretIntoHeaders(secret.name)
                                            } else {
                                                insertSecretIntoEnv(secret.name)
                                            }
                                        } label: {
                                            Text("+ ${secret:\(secret.name)}")
                                                .font(.system(size: 10.5, weight: .medium, design: .monospaced))
                                                .padding(.horizontal, 8)
                                                .padding(.vertical, 3)
                                                .background(Color.purple.opacity(0.12), in: Capsule())
                                                .foregroundStyle(.purple)
                                        }
                                        .buttonStyle(.plain)
                                        .pointingHand()
                                        .help(L10n.t("点击插入到下方配置", "Click to insert placeholder", locale: locale))
                                    }
                                }
                            }
                        }
                    }

                    VStack(alignment: .leading, spacing: 8) {
                        Text(L10n.t("同步目标客户端（6 端）", "Target Harnesses (6 Tools)", locale: locale))
                            .font(SKFont.secondary.weight(.semibold))
                            .foregroundStyle(.secondary)
                        LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible()), GridItem(.flexible())], spacing: 8) {
                            ForEach(MCPHarness.all, id: \.self) { hid in
                                Toggle(
                                    L10n.mcpHarnessLabel(hid),
                                    isOn: Binding(
                                        get: { targetSelection[hid] ?? false },
                                        set: { targetSelection[hid] = $0 }
                                    )
                                )
                                .pointingHand()
                            }
                        }
                        .padding(10)
                        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 8))
                        .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                    }
                }
                .padding(16)
            }

            Divider()

            HStack {
                Text(L10n.t("提交后先进入 Plan Diff 预览确认，确认时自动备份。", "Generates a Plan Diff preview before writing; auto-backup is enforced.", locale: locale))
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
                Spacer()
                Button(L10n.t("取消", "Cancel", locale: locale), action: onClose)
                    .pointingHand()
                Button {
                    submitPlan()
                } label: {
                    HStack(spacing: 6) {
                        if submitting {
                            ProgressView().controlSize(.mini)
                        }
                        Text(L10n.t("预览变更 Diff…", "Preview Diff…", locale: locale))
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(!isValid || submitting)
                .pointingHand(isValid && !submitting)
            }
            .padding(14)
        }
        .frame(width: 580, height: 540)
        .onAppear {
            store.mcpUpsertError = nil
            if store.mcpSecrets.isEmpty {
                Task { await store.loadMCPSecrets() }
            }
            guard let editingServer else { return }
            name = editingServer.name
            transport = editingServer.transport == "http" ? "http" : "stdio"
            command = editingServer.effectiveCommand ?? ""
            argsText = editingServer.effectiveArgs.joined(separator: " ")
            url = editingServer.url ?? ""
            cwd = editingServer.cwd ?? ""
            var targets: [String: Bool] = [:]
            for h in MCPHarness.all {
                targets[h] = editingServer.bindings[h] ?? false
            }
            targetSelection = targets
        }
    }

    private func submitPlan() {
        submitting = true
        let args = argsText.split(separator: " ").map(String.init)
        let env = parseKeyValueLines(envText)
        let headers = parseKeyValueLines(headersText)
        let trimmedCwd = cwd.trimmingCharacters(in: .whitespacesAndNewlines)

        let body = UpsertMCPRequestBody(
            name: name.trimmingCharacters(in: .whitespacesAndNewlines),
            transport: transport,
            command: transport == "stdio" ? command.trimmingCharacters(in: .whitespacesAndNewlines) : "",
            args: transport == "stdio" ? args : [],
            url: transport == "http" ? url.trimmingCharacters(in: .whitespacesAndNewlines) : "",
            cwd: trimmedCwd.isEmpty ? nil : trimmedCwd,
            env: env,
            headers: headers.isEmpty ? nil : headers,
            targets: targetSelection
        )

        Task {
            let ok = await store.requestMCPUpsertPlan(body)
            submitting = false
            if ok {
                onClose()
            }
        }
    }

    private func insertSecretIntoEnv(_ key: String) {
        let line = "\(key)=${secret:\(key)}"
        let trimmed = envText.trimmingCharacters(in: .whitespacesAndNewlines)
        envText = trimmed.isEmpty ? line : "\(trimmed)\n\(line)"
    }

    private func insertSecretIntoHeaders(_ key: String) {
        let line = "Authorization=Bearer ${secret:\(key)}"
        let trimmed = headersText.trimmingCharacters(in: .whitespacesAndNewlines)
        headersText = trimmed.isEmpty ? line : "\(trimmed)\n\(line)"
    }

    private func parseKeyValueLines(_ text: String) -> [String: String] {
        var result: [String: String] = [:]
        for line in text.split(separator: "\n") {
            let trimmed = line.trimmingCharacters(in: .whitespacesAndNewlines)
            guard !trimmed.isEmpty, let eqIndex = trimmed.firstIndex(of: "=") else { continue }
            let key = String(trimmed[..<eqIndex]).trimmingCharacters(in: .whitespaces)
            let value = String(trimmed[trimmed.index(after: eqIndex)...]).trimmingCharacters(in: .whitespaces)
            if !key.isEmpty {
                result[key] = value
            }
        }
        return result
    }
}

// MARK: - Phase 2: Protocol Probe Result Card & Tools Sheet

private struct MCPProbeResultDetailCard: View {
    let probe: MCPProbeResultDTO
    let locale: AppLocale
    @Binding var toolSearch: String
    @Binding var toolsExpanded: Bool

    private var filteredTools: [MCPProbeToolSummaryDTO] {
        let q = toolSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !q.isEmpty else { return probe.tools }
        return probe.tools.filter { tool in
            tool.name.lowercased().contains(q)
                || (tool.description?.lowercased().contains(q) ?? false)
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Image(systemName: probe.isHealthy ? "checkmark.seal.fill" : "exclamationmark.triangle.fill")
                    .foregroundStyle(probe.isHealthy ? .green : .red)
                Text(L10n.t("协议级探测结果", "Protocol Probe Result", locale: locale))
                    .font(SKFont.secondary.weight(.semibold))
                StatusTag(
                    text: L10n.mcpProbeStatus(probe.status, locale: locale),
                    color: probe.isHealthy ? .green : .red
                )
                StatusTag(text: "\(probe.latencyMs)ms", color: .secondary)
                if let proto = probe.protocolVersion, !proto.isEmpty {
                    StatusTag(text: "MCP \(proto)", color: .blue)
                }
                if let srvName = probe.serverName, !srvName.isEmpty {
                    let versionSuffix = probe.serverVersion.map { $0.isEmpty ? "" : " v\($0)" } ?? ""
                    StatusTag(text: "\(srvName)\(versionSuffix)", color: .secondary)
                }
                Spacer()
                if probe.isHealthy {
                    StatusTag(
                        text: L10n.t("\(probe.toolCount) 工具", "\(probe.toolCount) tools", locale: locale),
                        color: .accentColor
                    )
                }
            }

            if let errMsg = probe.errorMessage, !errMsg.isEmpty {
                Text(errMsg)
                    .font(SKFont.secondary)
                    .foregroundStyle(.red)
                    .fixedSize(horizontal: false, vertical: true)
                    .textSelection(.enabled)
            }

            if let stderr = probe.stderrSnippet, !stderr.isEmpty {
                VStack(alignment: .leading, spacing: 4) {
                    Text(L10n.t("脱敏诊断输出 (stderr)", "Redacted Diagnostics (stderr)", locale: locale))
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(.secondary)
                    ScrollView {
                        Text(stderr)
                            .font(.system(size: 11.5, design: .monospaced))
                            .foregroundStyle(.primary)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .textSelection(.enabled)
                    }
                    .frame(maxHeight: 110)
                    .padding(10)
                    .background(Color(nsColor: .textBackgroundColor), in: RoundedRectangle(cornerRadius: 8))
                    .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                }
            }

            if probe.isHealthy {
                VStack(alignment: .leading, spacing: 8) {
                    HStack(spacing: 8) {
                        Button {
                            toolsExpanded.toggle()
                        } label: {
                            HStack(spacing: 5) {
                                Image(systemName: toolsExpanded ? "chevron.down" : "chevron.right")
                                    .font(.system(size: 10.5, weight: .bold))
                                Text(L10n.t(
                                    "工具清单（共 \(probe.toolCount) 项\(probe.toolsTruncated ? "，已展示前 \(probe.tools.count) 项" : "")）",
                                    "Tools (\(probe.toolCount) total\(probe.toolsTruncated ? ", showing first \(probe.tools.count)" : ""))",
                                    locale: locale
                                ))
                                .font(SKFont.secondary.weight(.semibold))
                            }
                            .foregroundStyle(.primary)
                        }
                        .buttonStyle(.plain)
                        .pointingHand()

                        Spacer()

                        if toolsExpanded && !probe.tools.isEmpty {
                            HStack(spacing: 5) {
                                Image(systemName: "magnifyingglass")
                                    .font(.system(size: 11))
                                    .foregroundStyle(.secondary)
                                TextField(L10n.t("筛选工具…", "Filter tools…", locale: locale), text: $toolSearch)
                                    .textFieldStyle(.plain)
                                    .font(.system(size: 11.5))
                                    .frame(width: 150)
                                if !toolSearch.isEmpty {
                                    Button {
                                        toolSearch = ""
                                    } label: {
                                        Image(systemName: "xmark.circle.fill")
                                            .font(.system(size: 11))
                                            .foregroundStyle(.secondary)
                                    }
                                    .buttonStyle(.plain)
                                    .pointingHand()
                                }
                            }
                            .padding(.horizontal, 8)
                            .frame(height: 24)
                            .background(Color(nsColor: .textBackgroundColor), in: RoundedRectangle(cornerRadius: 6))
                            .overlay(RoundedRectangle(cornerRadius: 6).stroke(Color.primary.opacity(0.14), lineWidth: 1))
                        }
                    }

                    if toolsExpanded {
                        if filteredTools.isEmpty {
                            Text(probe.tools.isEmpty
                                 ? L10n.t("该服务未暴露任何 MCP 工具。", "This server did not expose any tools.", locale: locale)
                                 : L10n.t("没有匹配筛选条件的工具。", "No tools match your search query.", locale: locale))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                                .padding(.vertical, 6)
                        } else {
                            VStack(spacing: 0) {
                                ForEach(Array(filteredTools.enumerated()), id: \.offset) { idx, tool in
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(tool.name)
                                            .font(.system(size: 12, weight: .semibold, design: .monospaced))
                                            .foregroundStyle(.primary)
                                            .textSelection(.enabled)
                                        if let desc = tool.description, !desc.isEmpty {
                                            Text(desc)
                                                .font(SKFont.secondary)
                                                .foregroundStyle(.secondary)
                                                .fixedSize(horizontal: false, vertical: true)
                                        }
                                    }
                                    .padding(.horizontal, 11)
                                    .padding(.vertical, 7)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    if idx < filteredTools.count - 1 {
                                        Divider().opacity(0.45)
                                    }
                                }
                            }
                            .background(Color(nsColor: .textBackgroundColor), in: RoundedRectangle(cornerRadius: 8))
                            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                        }
                    }
                }
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke((probe.isHealthy ? Color.green : Color.red).opacity(0.28), lineWidth: 1)
        )
    }
}

private struct MCPProbeToolsSheet: View {
    @Bindable var store: AppStore
    let server: MCPServerItemDTO
    let onClose: () -> Void

    @State private var toolSearch = ""
    @State private var toolsExpanded = true

    private var locale: AppLocale { store.locale }
    private var isProbing: Bool { store.probingMCPServerIDs.contains(server.id) }
    private var probe: MCPProbeResultDTO? { store.probeResult(for: server) }

    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 3) {
                    Text(L10n.t("MCP 协议探测 · \(server.name)", "MCP Protocol Probe · \(server.name)", locale: locale))
                        .font(.title3.bold())
                    Text(server.displayCommandLine)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                Spacer()
                Button {
                    Task { _ = await store.probeMCPServer(id: server.id) }
                } label: {
                    HStack(spacing: 5) {
                        if isProbing {
                            ProgressView().controlSize(.mini)
                        } else {
                            Image(systemName: "arrow.clockwise")
                                .font(.system(size: 11.5, weight: .semibold))
                        }
                        Text(L10n.t("重新探测", "Re-probe", locale: locale))
                    }
                }
                .buttonStyle(.bordered)
                .disabled(isProbing)
                .pointingHand(!isProbing)
            }
            .padding(16)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if let probe {
                        MCPProbeResultDetailCard(
                            probe: probe,
                            locale: locale,
                            toolSearch: $toolSearch,
                            toolsExpanded: $toolsExpanded
                        )
                    } else if isProbing {
                        HStack(spacing: 8) {
                            ProgressView().controlSize(.small)
                            Text(L10n.t("正在执行 JSON-RPC initialize 与 tools/list 握手…", "Running JSON-RPC initialize & tools/list handshake…", locale: locale))
                                .font(SKFont.body)
                                .foregroundStyle(.secondary)
                        }
                        .frame(maxWidth: .infinity, minHeight: 160)
                    } else {
                        ContentUnavailableView(
                            L10n.t("尚未执行探测", "No Probe Result Yet", locale: locale),
                            systemImage: "waveform.path.ecg",
                            description: Text(L10n.t("点击右上角「重新探测」发起真实 MCP 协议连通性测试。", "Click \"Re-probe\" to test real MCP protocol connectivity.", locale: locale))
                        )
                        .frame(maxWidth: .infinity, minHeight: 220)
                    }
                }
                .padding(16)
            }

            Divider()

            HStack {
                if let probedAt = probe?.probedAt, !probedAt.isEmpty {
                    Text(L10n.t("探测时间：\(probedAt)", "Probed at: \(probedAt)", locale: locale))
                        .font(.system(size: 11, design: .monospaced))
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Button(L10n.t("关闭", "Close", locale: locale), action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
            }
            .padding(14)
        }
        .frame(width: 660, height: 520)
    }
}

// MARK: - Phase 2: 0600 Local Secret Vault Management Sheet

private struct MCPSecretsVaultSheet: View {
    @Bindable var store: AppStore
    let onClose: () -> Void

    @State private var secretName = ""
    @State private var secretValue = ""
    @State private var secretDescription = ""
    @State private var pendingDeleteSecretName: String?

    private var locale: AppLocale { store.locale }

    private var isSaveEnabled: Bool {
        !secretName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
            && !secretValue.isEmpty
            && !store.isSavingMCPSecret
    }

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 8) {
                        Text(L10n.t("MCP Secret 保险库", "MCP Secret Vault", locale: locale))
                            .font(.title3.bold())
                        StatusTag(
                            text: store.mcpSecretsPermissionsOK
                                ? L10n.t("0600 权限安全", "0600 Permissions OK", locale: locale)
                                : L10n.t("⚠ 权限异常", "⚠ Insecure Permissions", locale: locale),
                            color: store.mcpSecretsPermissionsOK ? .green : .red
                        )
                    }
                    Text(L10n.t(
                        "本机独立 0600 密钥文件，接口永不回显明文；在 MCP 配置中用 ${secret:KEY_NAME} 占位引用。",
                        "Local 0600 secret vault with zero plaintext API responses. Reference keys with ${secret:KEY_NAME}.",
                        locale: locale
                    ))
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
                    if !store.mcpSecretsVaultPath.isEmpty {
                        Text(store.mcpSecretsVaultPath)
                            .font(.system(size: 11, design: .monospaced))
                            .foregroundStyle(.tertiary)
                            .textSelection(.enabled)
                    }
                }
                Spacer()
                Button {
                    Task { await store.loadMCPSecrets() }
                } label: {
                    if store.isLoadingMCPSecrets {
                        ProgressView().controlSize(.mini)
                    } else {
                        Image(systemName: "arrow.clockwise")
                            .font(.system(size: 12, weight: .semibold))
                    }
                }
                .buttonStyle(.bordered)
                .disabled(store.isLoadingMCPSecrets)
                .pointingHand(!store.isLoadingMCPSecrets)
                .help(L10n.t("刷新保险库列表", "Refresh Vault", locale: locale))
            }
            .padding(16)

            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    if let error = store.mcpSecretsError, !error.isEmpty {
                        HStack(alignment: .top, spacing: 8) {
                            Image(systemName: "exclamationmark.octagon.fill")
                                .foregroundStyle(.red)
                                .padding(.top, 2)
                            Text(error)
                                .font(SKFont.secondary)
                                .foregroundStyle(.red)
                                .fixedSize(horizontal: false, vertical: true)
                            Spacer()
                            Button {
                                store.mcpSecretsError = nil
                            } label: {
                                Image(systemName: "xmark")
                                    .font(.system(size: 11, weight: .semibold))
                                    .foregroundStyle(.secondary)
                            }
                            .buttonStyle(.plain)
                            .pointingHand()
                        }
                        .padding(12)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.red.opacity(0.09), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.red.opacity(0.32), lineWidth: 1))
                    }

                    // Add / Rotate Secret Form (SecureField, zero plaintext display)
                    VStack(alignment: .leading, spacing: 10) {
                        Text(L10n.t("新增或更新 Secret", "Add or Update Secret", locale: locale))
                            .font(SKFont.cardTitle)

                        HStack(spacing: 10) {
                            VStack(alignment: .leading, spacing: 4) {
                                Text(L10n.t("键名（大写字母/数字/下划线）", "Key Name (UPPER_SNAKE_CASE)", locale: locale))
                                    .font(.system(size: 11.5, weight: .semibold))
                                    .foregroundStyle(.secondary)
                                TextField("GITHUB_TOKEN", text: $secretName)
                                    .textFieldStyle(.roundedBorder)
                                    .font(.system(size: 12, design: .monospaced))
                            }

                            VStack(alignment: .leading, spacing: 4) {
                                Text(L10n.t("密钥值（仅写入，不回显）", "Secret Value (write-only)", locale: locale))
                                    .font(.system(size: 11.5, weight: .semibold))
                                    .foregroundStyle(.secondary)
                                SecureField(L10n.t("输入密钥或 Token…", "Enter secret or token…", locale: locale), text: $secretValue)
                                    .textFieldStyle(.roundedBorder)
                            }
                        }

                        HStack(spacing: 10) {
                            TextField(L10n.t("备注说明（可选，例如：GitHub MCP 访问令牌）", "Description (optional)", locale: locale), text: $secretDescription)
                                .textFieldStyle(.roundedBorder)

                            Button {
                                saveSecret()
                            } label: {
                                HStack(spacing: 5) {
                                    if store.isSavingMCPSecret {
                                        ProgressView().controlSize(.mini)
                                    }
                                    Text(L10n.t("保存 Secret", "Save Secret", locale: locale))
                                }
                            }
                            .buttonStyle(.borderedProminent)
                            .disabled(!isSaveEnabled)
                            .pointingHand(isSaveEnabled)
                        }
                    }
                    .padding(14)
                    .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                    .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.12), lineWidth: 1))

                    // Stored Secrets List
                    VStack(alignment: .leading, spacing: 8) {
                        HStack {
                            Text(L10n.t("已保存密钥（\(store.mcpSecrets.count)）", "Stored Secrets (\(store.mcpSecrets.count))", locale: locale))
                                .font(SKFont.cardTitle)
                            Spacer()
                            StatusTag(text: L10n.t("永不显示明文", "No Plaintext Echo", locale: locale), color: .secondary)
                        }

                        if store.mcpSecrets.isEmpty {
                            Text(L10n.t("保险库中暂无密钥，可在上方新增并在 MCP 表单中以 ${secret:KEY_NAME} 引用。", "No secrets stored yet. Add one above and reference it with ${secret:KEY_NAME}.", locale: locale))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                                .padding(14)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                                .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.10), lineWidth: 1))
                        } else {
                            VStack(spacing: 0) {
                                ForEach(Array(store.mcpSecrets.enumerated()), id: \.element.id) { idx, item in
                                    secretRow(item)
                                    if idx < store.mcpSecrets.count - 1 {
                                        Divider().opacity(0.45)
                                    }
                                }
                            }
                            .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                            .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.12), lineWidth: 1))
                        }
                    }
                }
                .padding(16)
            }

            Divider()

            HStack {
                Spacer()
                Button(L10n.t("关闭", "Close", locale: locale), action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
            }
            .padding(14)
        }
        .frame(width: 700, height: 560)
        .alert(
            L10n.t("确认删除 Secret「\(pendingDeleteSecretName ?? "")」？", "Delete Secret \"\(pendingDeleteSecretName ?? "")\"?", locale: locale),
            isPresented: Binding(
                get: { pendingDeleteSecretName != nil },
                set: { if !$0 { pendingDeleteSecretName = nil } }
            )
        ) {
            Button(L10n.t("删除", "Delete", locale: locale), role: .destructive) {
                if let name = pendingDeleteSecretName {
                    pendingDeleteSecretName = nil
                    Task { _ = await store.deleteMCPSecret(name: name) }
                }
            }
            Button(L10n.t("取消", "Cancel", locale: locale), role: .cancel) {
                pendingDeleteSecretName = nil
            }
        } message: {
            Text(L10n.t(
                "若该 Secret 仍被受管 MCP 引用，后端将返回 409 冲突并阻止删除。",
                "If this secret is still referenced by any managed MCP server, deletion will be blocked with HTTP 409.",
                locale: locale
            ))
        }
    }

    private func secretRow(_ item: MCPSecretMetadataDTO) -> some View {
        let isDeleting = store.deletingMCPSecretNames.contains(item.name)
        return HStack(alignment: .center, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 8) {
                    Text(item.name)
                        .font(.system(size: 12.5, weight: .bold, design: .monospaced))
                        .textSelection(.enabled)
                    Text("••••••••")
                        .font(.system(size: 11, design: .monospaced))
                        .foregroundStyle(.tertiary)
                    if !item.updatedAt.isEmpty {
                        Text(formatUpdatedAt(item.updatedAt))
                            .font(.system(size: 11, design: .monospaced))
                            .foregroundStyle(.secondary)
                    }
                }

                if let desc = item.description, !desc.isEmpty {
                    Text(desc)
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }

                HStack(spacing: 5) {
                    if item.referencedBy.isEmpty {
                        StatusTag(text: L10n.t("未被引用", "Unreferenced", locale: locale), color: .secondary)
                    } else {
                        Text(L10n.t("引用方：", "Referenced by:", locale: locale))
                            .font(.system(size: 11))
                            .foregroundStyle(.secondary)
                        ForEach(item.referencedBy, id: \.self) { srvId in
                            StatusTag(text: srvId, color: .purple)
                        }
                    }
                }
            }

            Spacer()

            Button {
                let placeholder = "${secret:\(item.name)}"
                NSPasteboard.general.clearContents()
                NSPasteboard.general.setString(placeholder, forType: .string)
                store.notify(L10n.t("已复制占位符 \(placeholder)", "Copied \(placeholder)", locale: locale))
            } label: {
                Label(L10n.t("复制占位符", "Copy Ref", locale: locale), systemImage: "doc.on.doc")
                    .font(.system(size: 11.5))
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
            .pointingHand()

            Button(L10n.t("更新值", "Rotate", locale: locale)) {
                secretName = item.name
                secretDescription = item.description ?? ""
                secretValue = ""
            }
            .buttonStyle(.bordered)
            .controlSize(.small)
            .pointingHand()

            Button(role: .destructive) {
                pendingDeleteSecretName = item.name
            } label: {
                if isDeleting {
                    ProgressView().controlSize(.mini)
                } else {
                    Image(systemName: "trash")
                }
            }
            .buttonStyle(.bordered)
            .tint(.red)
            .controlSize(.small)
            .disabled(isDeleting)
            .pointingHand(!isDeleting)
            .help(item.referencedBy.isEmpty
                  ? L10n.t("删除此 Secret", "Delete secret", locale: locale)
                  : L10n.t("仍被 \(item.referencedBy.joined(separator: ", ")) 引用（删除将触发 409 拦截）", "Still referenced by \(item.referencedBy.joined(separator: ", ")) (409 protected)", locale: locale))
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
    }

    private func saveSecret() {
        let nameToSave = secretName.trimmingCharacters(in: .whitespacesAndNewlines)
        let valueToSave = secretValue
        let descToSave = secretDescription
        Task {
            let ok = await store.saveMCPSecret(name: nameToSave, value: valueToSave, description: descToSave)
            if ok {
                secretName = ""
                secretValue = ""
                secretDescription = ""
            }
        }
    }

    private func formatUpdatedAt(_ raw: String) -> String {
        let cleaned = raw.replacingOccurrences(of: "T", with: " ").replacingOccurrences(of: "Z", with: "")
        if let dotIdx = cleaned.firstIndex(of: ".") {
            return String(cleaned[..<dotIdx])
        }
        return cleaned
    }
}
