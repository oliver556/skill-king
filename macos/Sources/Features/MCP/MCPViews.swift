import SkillKingCore
import SwiftUI

private let mcpHarnessIDs = ["codex", "antigravity", "claude", "cursor", "opencode"]

struct MCPWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var activeServer: MCPServerItemDTO?
    @State private var pendingDelete: MCPServerItemDTO?
    @State private var showCreateSheet = false

    private var filtered: [MCPServerItemDTO] {
        switch store.mcpFilter {
        case "healthy": return store.mcpServers.filter { $0.health == "healthy" }
        case "issues": return store.mcpServers.filter { $0.health != "healthy" }
        default: return store.mcpServers
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 8) {
                StatusTag(text: "\(store.mcpSummary.healthy) 个健康", color: .green)
                if store.mcpSummary.issues > 0 {
                    StatusTag(text: "⚠ \(store.mcpSummary.issues) 个需修复", color: .orange)
                }
                StatusTag(text: "敏感 Env / Token 默认脱敏", color: .secondary)
                Spacer()
                Button("健康检查") {
                    Task { await store.loadMCPServers() }
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .pointingHand()

                Button("+ 新增 MCP") {
                    showCreateSheet = true
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.regular)
                .pointingHand()
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            if filtered.isEmpty {
                ContentUnavailableView("暂无匹配的 MCP 服务器", systemImage: "server.rack", description: Text("点击右上角「+ 新增 MCP」或「健康检查」重新扫描 5 大客户端配置。"))
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    VStack(spacing: 6) {
                        ForEach(filtered) { srv in
                            MCPRowCard(
                                server: srv,
                                onAction: { activeServer = srv },
                                onDelete: { pendingDelete = srv }
                            )
                        }
                    }
                    .padding(10)
                    .background(Color.secondary.opacity(0.08))
                    .clipShape(RoundedRectangle(cornerRadius: 14))
                    .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
                    .padding(20)
                }
            }
        }
        .sheet(item: $activeServer) { srv in
            MCPFixDiffSheet(
                store: store,
                server: srv,
                onDelete: {
                    activeServer = nil
                    pendingDelete = srv
                },
                onClose: {
                    activeServer = nil
                }
            )
        }
        .sheet(isPresented: $showCreateSheet) {
            MCPCreateSheet(store: store) {
                showCreateSheet = false
            }
        }
        .alert(
            "确认删除 MCP「\(pendingDelete?.name ?? "")」？",
            isPresented: Binding(
                get: { pendingDelete != nil },
                set: { if !$0 { pendingDelete = nil } }
            )
        ) {
            Button("直接删除（不备份）", role: .destructive) {
                if let srv = pendingDelete {
                    pendingDelete = nil
                    Task { await store.deleteMCPServer(id: srv.id, skipBackup: true) }
                }
            }
            Button("备份并删除") {
                if let srv = pendingDelete {
                    pendingDelete = nil
                    Task { await store.deleteMCPServer(id: srv.id, skipBackup: false) }
                }
            }
            Button("取消", role: .cancel) { pendingDelete = nil }
        } message: {
            Text("将从所有已配置的客户端文件中移除该 MCP 服务器。如不需要留存副本，可直接删除以节省空间。")
        }
    }
}

private struct MCPRowCard: View {
    let server: MCPServerItemDTO
    let onAction: () -> Void
    let onDelete: () -> Void
    @State private var isHovered = false

    private var hasIssue: Bool { !server.issues.isEmpty }

    var body: some View {
        HStack(spacing: 14) {
            Text("MCP")
                .font(.system(size: 11, weight: .bold, design: .monospaced))
                .foregroundStyle(hasIssue ? Color.orange : Color.accentColor)
                .frame(width: 34, height: 34)
                .background(.quaternary.opacity(0.55), in: RoundedRectangle(cornerRadius: 8))

            VStack(alignment: .leading, spacing: 5) {
                HStack(spacing: 7) {
                    Text(server.name).font(SKFont.rowTitle)
                    StatusTag(text: hasIssue ? "⚠ 路径失效" : "健康", color: hasIssue ? .orange : .green)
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
                    if let env = server.maskedEnv, !env.isEmpty {
                        StatusTag(text: "ENV 已脱敏", color: .secondary)
                    }
                }
                Text(server.command.map { "\($0) \((server.args ?? []).joined(separator: " "))" } ?? server.url ?? server.healthNote)
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.middle)
                if let issue = server.issues.first {
                    Text(issue.reason)
                        .font(SKFont.secondary)
                        .foregroundStyle(.orange)
                        .lineLimit(1)
                }
                HStack(spacing: 5) {
                    ForEach(mcpHarnessIDs, id: \.self) { hid in
                        let on = server.bindings[hid] ?? false
                        Text(hid)
                            .font(.system(size: 10.5, weight: .semibold, design: .monospaced))
                            .padding(.horizontal, 7)
                            .padding(.vertical, 2)
                            .background(on ? Color.accentColor.opacity(0.16) : Color.secondary.opacity(0.10), in: RoundedRectangle(cornerRadius: 5))
                            .foregroundStyle(on ? Color.accentColor : Color.secondary)
                            .opacity(on ? 1 : 0.55)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            if hasIssue {
                Button("一键修复 Diff…", action: onAction)
                    .buttonStyle(.borderedProminent)
                    .controlSize(.regular)
            } else {
                Button("查看配置", action: onAction)
                    .buttonStyle(.bordered)
                    .controlSize(.regular)
            }
            Button(role: .destructive, action: onDelete) {
                Image(systemName: "trash")
            }
            .buttonStyle(.bordered)
            .tint(.red)
            .controlSize(.regular)
            .help("删除 MCP 服务器")
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 12)
        .background(RoundedRectangle(cornerRadius: 10).fill(isHovered ? Color.primary.opacity(0.04) : Color.clear))
        .contentShape(RoundedRectangle(cornerRadius: 10))
        .pointingHand()
        .zIndex(isHovered ? 10 : 0)
        .onHover { isHovered = $0 }
        .onTapGesture(perform: onAction)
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
        case "stdio": return "本地子进程通信"
        case "http", "sse", "streamable_http": return "远程网络通信"
        default: return transport
        }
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
                        .fixedSize()
                        .padding(.horizontal, 10)
                        .padding(.vertical, 5)
                        .background(
                            RoundedRectangle(cornerRadius: 7)
                                .fill(Color(nsColor: .controlBackgroundColor))
                                .shadow(color: .black.opacity(0.35), radius: 8, y: 3)
                        )
                        .overlay(
                            RoundedRectangle(cornerRadius: 7)
                                .stroke(Color.primary.opacity(0.18), lineWidth: 1)
                        )
                        .offset(y: 30)
                        .allowsHitTesting(false)
                        .zIndex(100)
                }
            }
    }
}

private struct MCPFixDiffSheet: View {
    @Bindable var store: AppStore
    let server: MCPServerItemDTO
    let onDelete: () -> Void
    let onClose: () -> Void
    @State private var fixing = false

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text("\(server.issues.isEmpty ? "MCP 配置详情" : "MCP 失效路径修复 Diff") · \(server.name)")
                        .font(.title3.bold())
                    Text("通信方式：\(server.transport == "stdio" ? "stdio（本地子进程通信）" : "\(server.transport)（远程网络通信）") · 敏感环境变量已脱敏")
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                }
                Spacer()
            }
            .padding(16)
            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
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
                    if let issue = server.issues.first {
                        VStack(alignment: .leading, spacing: 0) {
                            Text(issue.configPath)
                                .font(SKFont.mono)
                                .foregroundStyle(.secondary)
                                .padding(.horizontal, 12)
                                .padding(.vertical, 8)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color.primary.opacity(0.05))
                            Text("- \"command\": \"\(issue.currentCommand ?? "")\"")
                                .font(.system(size: 12, design: .monospaced))
                                .foregroundStyle(.red)
                                .padding(.horizontal, 12)
                                .padding(.vertical, 5)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color.red.opacity(0.12))
                                .textSelection(.enabled)
                            Text("+ \"command\": \"\(issue.suggestedCommand ?? server.name)\"")
                                .font(.system(size: 12, design: .monospaced))
                                .foregroundStyle(.green)
                                .padding(.horizontal, 12)
                                .padding(.vertical, 5)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(Color.green.opacity(0.12))
                                .textSelection(.enabled)
                        }
                        .clipShape(RoundedRectangle(cornerRadius: 9))
                        .overlay(RoundedRectangle(cornerRadius: 9).stroke(Color.primary.opacity(0.1), lineWidth: 1))
                    } else {
                        VStack(alignment: .leading, spacing: 8) {
                            if let cmd = server.command {
                                Text("command: \(cmd) \((server.args ?? []).joined(separator: " "))")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                            if let url = server.url {
                                Text("url: \(url)")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                            if let env = server.maskedEnv, !env.isEmpty {
                                Text("env: \(env.keys.sorted().map { "\($0)=••••••••" }.joined(separator: ", "))")
                                    .fixedSize(horizontal: false, vertical: true)
                                    .textSelection(.enabled)
                            }
                        }
                        .font(.system(size: 12, design: .monospaced))
                        .foregroundStyle(.primary.opacity(0.88))
                        .padding(14)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.black.opacity(0.25), in: RoundedRectangle(cornerRadius: 9))
                    }
                    if let paths = server.configPaths, !paths.isEmpty {
                        VStack(alignment: .leading, spacing: 6) {
                            Text("配置文件位置")
                                .font(SKFont.secondary.weight(.semibold))
                                .foregroundStyle(.secondary)
                            ForEach(paths.keys.sorted(), id: \.self) { hid in
                                HStack(alignment: .firstTextBaseline, spacing: 10) {
                                    Text(hid)
                                        .font(.system(size: 11.5, weight: .semibold, design: .monospaced))
                                        .foregroundStyle(Color.accentColor)
                                        .frame(width: 82, alignment: .leading)
                                    Text(paths[hid] ?? "")
                                        .font(.system(size: 11.5, design: .monospaced))
                                        .foregroundStyle(.secondary)
                                        .textSelection(.enabled)
                                }
                            }
                        }
                        .padding(14)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .background(Color.primary.opacity(0.04), in: RoundedRectangle(cornerRadius: 9))
                    }
                }
                .padding(16)
            }

            Divider()
            HStack {
                Button("删除 MCP", role: .destructive, action: onDelete)
                    .buttonStyle(.bordered)
                    .tint(.red)
                    .pointingHand()
                Spacer()
                Button("关闭", action: onClose)
                    .keyboardShortcut(.cancelAction)
                    .pointingHand()
                if let issue = server.issues.first, let suggested = issue.suggestedCommand, !suggested.isEmpty {
                    Button(fixing ? "修复中…" : "备份并修复配置") {
                        fixing = true
                        Task {
                            await store.fixMCPServer(id: server.id, harness: issue.harness)
                            fixing = false
                            onClose()
                        }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(fixing)
                    .pointingHand(!fixing)
                }
            }
            .padding(14)
        }
        .frame(width: 660, height: 460)
    }
}

private struct MCPCreateSheet: View {
    @Bindable var store: AppStore
    let onClose: () -> Void
    @State private var name = ""
    @State private var command = ""
    @State private var argsText = ""

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text("新增 MCP 服务器").font(.title3.bold())
                Spacer()
                Button("取消", action: onClose).keyboardShortcut(.cancelAction)
            }
            .padding(16)
            Divider()
            VStack(alignment: .leading, spacing: 12) {
                TextField("服务名称（例如：codegraph）", text: $name).textFieldStyle(.roundedBorder)
                TextField("执行命令（例如：codegraph）", text: $command).textFieldStyle(.roundedBorder)
                TextField("参数（空格分隔，例如：serve --mcp）", text: $argsText).textFieldStyle(.roundedBorder)
            }
            .padding(16)
            Spacer()
            Divider()
            HStack {
                Spacer()
                Button("取消", action: onClose)
                Button("写入配置") {
                    let args = argsText.split(separator: " ").map(String.init)
                    let body = UpsertMCPRequestBody(
                        name: name.trimmingCharacters(in: .whitespacesAndNewlines),
                        transport: "stdio",
                        command: command.trimmingCharacters(in: .whitespacesAndNewlines),
                        args: args,
                        url: "",
                        env: [:],
                        targets: ["antigravity": true, "claude": true, "cursor": true, "opencode": true]
                    )
                    Task {
                        await store.upsertMCPServer(body)
                        onClose()
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || command.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
            }
            .padding(14)
        }
        .frame(width: 520, height: 280)
    }
}
