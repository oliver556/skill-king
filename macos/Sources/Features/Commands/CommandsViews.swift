import SkillKingCore
import SwiftUI

private let cmdHarnessIDs = ["codex", "claude", "cursor", "opencode", "antigravity"]

private struct CommandEditorSession: Identifiable {
    let id = UUID()
    let existing: CommandItemDTO?
}

struct CommandsWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var editorSession: CommandEditorSession?
    @State private var pendingDelete: CommandItemDTO?

    private var filtered: [CommandItemDTO] {
        let q = store.commandSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if q.isEmpty { return store.commands }
        return store.commands.filter {
            $0.name.lowercased().contains(q)
                || $0.description.lowercased().contains(q)
                || $0.body.lowercased().contains(q)
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .center, spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text("统一管理跨客户端自定义 Prompt 快捷命令（Cursor / OpenCode / Claude / Codex / Antigravity），一键跨端同步与自动备份。")
                        .font(SKFont.body)
                        .foregroundStyle(.primary.opacity(0.88))
                    HStack(spacing: 8) {
                        StatusTag(text: "共 \(store.commandsSummary.total) 个命令", color: .secondary)
                        StatusTag(text: "\(store.commandsSummary.synced) 个多端一致", color: .green)
                        if store.commandsSummary.drifted > 0 {
                            StatusTag(text: "\(store.commandsSummary.drifted) 个存在差异", color: .orange)
                        }
                    }
                }
                Spacer()
                Button("刷新扫描") {
                    Task { await store.loadCommands() }
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .pointingHand()

                Button("+ 新建斜杠命令") {
                    editorSession = CommandEditorSession(existing: nil)
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.regular)
                .pointingHand()
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            if filtered.isEmpty {
                ContentUnavailableView(
                    "暂无自定义斜杠命令",
                    systemImage: "slash.circle",
                    description: Text("点击右上角「+ 新建斜杠命令」创建并分发到多个 AI 客户端。")
                )
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    LazyVStack(spacing: 12) {
                        ForEach(filtered) { cmd in
                            CommandCardView(
                                store: store,
                                cmd: cmd,
                                onEdit: { editorSession = CommandEditorSession(existing: cmd) },
                                onDelete: { pendingDelete = cmd }
                            )
                        }
                    }
                    .padding(20)
                }
            }
        }
        .sheet(item: $editorSession) { session in
            CommandEditorSheet(store: store, existing: session.existing) {
                editorSession = nil
            }
        }
        .alert(
            "确认删除 \(pendingDelete?.slash ?? "")？",
            isPresented: Binding(
                get: { pendingDelete != nil },
                set: { if !$0 { pendingDelete = nil } }
            )
        ) {
            Button("直接删除（不备份）", role: .destructive) {
                if let cmd = pendingDelete {
                    pendingDelete = nil
                    Task { await store.deleteCommand(name: cmd.name, skipBackup: true) }
                }
            }
            Button("备份并删除") {
                if let cmd = pendingDelete {
                    pendingDelete = nil
                    Task { await store.deleteCommand(name: cmd.name, skipBackup: false) }
                }
            }
            Button("取消", role: .cancel) { pendingDelete = nil }
        } message: {
            Text("将从所有客户端删除 \(pendingDelete?.slash ?? "")。如不需要留存副本，可直接删除以节省空间。")
        }
    }
}

private struct CommandCardView: View {
    @Bindable var store: AppStore
    let cmd: CommandItemDTO
    let onEdit: () -> Void
    let onDelete: () -> Void

    @State private var isExpanded = false

    private var allLines: [String] {
        cmd.body.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
    }

    private var lineCount: Int {
        allLines.count
    }

    private var isLong: Bool {
        lineCount > 8 || cmd.body.count > 400
    }

    private var previewText: String {
        let slice = allLines.prefix(8).joined(separator: "\n")
        if slice.count > 600 {
            return String(slice.prefix(600)) + "…"
        }
        return slice
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 8) {
                        Text(cmd.slash)
                            .font(.system(size: 14, weight: .bold, design: .monospaced))
                        StatusTag(
                            text: cmd.inSync ? "多端一致" : "多端内容存在差异",
                            color: cmd.inSync ? .green : .orange
                        )
                    }
                    Text(cmd.description)
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }
                Spacer()
                HStack(spacing: 6) {
                    if !cmd.inSync {
                        Button("统一同步", action: onEdit)
                            .buttonStyle(.borderedProminent)
                            .controlSize(.small)
                            .pointingHand()
                    }
                    Button("编辑", action: onEdit)
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                        .pointingHand()
                    Button("删除", role: .destructive, action: onDelete)
                        .buttonStyle(.bordered)
                        .tint(.red)
                        .controlSize(.small)
                        .pointingHand()
                }
            }

            VStack(spacing: 0) {
                if !isLong {
                    Text(cmd.body)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(12)
                } else if !isExpanded {
                    Text(previewText)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .lineLimit(8)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .padding(12)
                } else {
                    ScrollView {
                        LazyVStack(alignment: .leading, spacing: 2) {
                            ForEach(Array(allLines.enumerated()), id: \.offset) { idx, line in
                                HStack(alignment: .firstTextBaseline, spacing: 10) {
                                    Text("\(idx + 1)")
                                        .font(.system(size: 11, design: .monospaced))
                                        .foregroundStyle(.tertiary)
                                        .frame(width: 28, alignment: .trailing)
                                    Text(line.isEmpty ? " " : line)
                                        .font(SKFont.mono)
                                        .foregroundStyle(.secondary)
                                        .frame(maxWidth: .infinity, alignment: .leading)
                                }
                            }
                        }
                        .padding(12)
                    }
                    .frame(height: 360)
                }

                if isLong {
                    Divider()
                    Button {
                        withAnimation(.easeInOut(duration: 0.18)) {
                            isExpanded.toggle()
                        }
                    } label: {
                        HStack(spacing: 4) {
                            Text(isExpanded ? "收起内容" : "展开全部（共 \(lineCount) 行）")
                            Image(systemName: isExpanded ? "chevron.up" : "chevron.down")
                        }
                        .font(.system(size: 11, weight: .medium))
                        .foregroundStyle(.secondary)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                        .background(Color.primary.opacity(0.03))
                    }
                    .buttonStyle(.plain)
                    .pointingHand()
                }
            }
            .background(Color.black.opacity(0.22), in: RoundedRectangle(cornerRadius: 8))
            .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.secondary.opacity(0.16), lineWidth: 1))
            .clipShape(RoundedRectangle(cornerRadius: 8))

            HStack(spacing: 6) {
                Text("生效客户端（点击切换）：")
                    .font(SKFont.secondary)
                    .foregroundStyle(.tertiary)
                ForEach(cmdHarnessIDs, id: \.self) { hid in
                    let on = cmd.targets[hid] ?? false
                    Button(hid) {
                        var next = cmd.targets
                        next[hid] = !on
                        Task { _ = await store.saveCommand(name: cmd.name, body: cmd.body, targets: next) }
                    }
                    .buttonStyle(.plain)
                    .font(.system(size: 11, weight: .semibold, design: .monospaced))
                    .padding(.horizontal, 8)
                    .padding(.vertical, 3)
                    .background(on ? Color.accentColor.opacity(0.18) : Color.secondary.opacity(0.12), in: RoundedRectangle(cornerRadius: 5))
                    .foregroundStyle(on ? Color.accentColor : Color.secondary)
                    .pointingHand()
                }
            }
        }
        .padding(16)
        .background(Color.secondary.opacity(0.08), in: RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
    }
}

private struct CommandEditorSheet: View {
    @Bindable var store: AppStore
    let existing: CommandItemDTO?
    let onClose: () -> Void

    @State private var name: String
    @State private var bodyText: String
    @State private var targets: [String: Bool]
    @State private var saving = false

    init(store: AppStore, existing: CommandItemDTO?, onClose: @escaping () -> Void) {
        self.store = store
        self.existing = existing
        self.onClose = onClose
        _name = State(initialValue: existing?.name ?? "")
        _bodyText = State(initialValue: existing?.body ?? "")
        _targets = State(initialValue: existing?.targets ?? [
            "codex": true, "claude": true, "cursor": true, "opencode": true, "antigravity": false,
        ])
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text(existing == nil ? "新建斜杠命令" : "编辑命令 /\(name)")
                    .font(.title3.bold())
                Spacer()
                Button("取消", action: onClose).keyboardShortcut(.cancelAction)
            }
            .padding(16)
            Divider()
            VStack(alignment: .leading, spacing: 12) {
                TextField("命令名（不含斜杠，例如 xhs-title）", text: $name)
                    .textFieldStyle(.roundedBorder)
                    .disabled(existing != nil)
                HStack(spacing: 6) {
                    Text("分发客户端：").font(SKFont.secondary).foregroundStyle(.secondary)
                    ForEach(cmdHarnessIDs, id: \.self) { hid in
                        let on = targets[hid] ?? false
                        Button(hid) {
                            targets[hid] = !on
                        }
                        .buttonStyle(.bordered)
                        .tint(on ? .accentColor : .secondary)
                        .controlSize(.small)
                        .pointingHand()
                    }
                }
                TextEditor(text: $bodyText)
                    .font(.system(size: 13, design: .monospaced))
                    .frame(minHeight: 240)
                    .padding(6)
                    .background(.quaternary.opacity(0.3), in: RoundedRectangle(cornerRadius: 8))
            }
            .padding(16)
            Divider()
            HStack {
                Spacer()
                Button("取消", action: onClose).pointingHand()
                Button(saving ? "保存中…" : "备份并同步保存") {
                    saving = true
                    let cleanName = name.trimmingCharacters(in: .whitespacesAndNewlines)
                    let cleanBody = bodyText.trimmingCharacters(in: .whitespacesAndNewlines)
                    Task {
                        let ok = await store.saveCommand(name: cleanName, body: cleanBody, targets: targets)
                        saving = false
                        if ok { onClose() }
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(saving || name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || bodyText.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                .pointingHand(!saving)
            }
            .padding(14)
        }
        .frame(width: 640, height: 480)
    }
}
