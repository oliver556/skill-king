import SkillKingCore
import SwiftUI

private let ruleHarnessIDs = ["codex", "antigravity", "claude", "cursor", "opencode"]

private struct RuleEditorSession: Identifiable {
    let id = UUID()
    let existing: RuleItemDTO?
}

struct RulesWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var editorSession: RuleEditorSession?
    @State private var pendingDeleteRule: RuleItemDTO?
    @State private var adoptTarget: RuleTargetStatusDTO?
    @State private var orderingTarget: RuleTargetStatusDTO?
    @State private var diffTargetID: String?

    private var driftCount: Int {
        store.ruleTargets.filter { $0.needsSync == true }.count
    }

    private var filteredRules: [RuleItemDTO] {
        store.rules.filter { $0.scope == store.rulesTab }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .center, spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text("「通用基线 + 工具专属」分层管理 · 支持三栏反向收编 Diff 到基线，再一键正向覆盖各端托管区块。")
                        .font(SKFont.body)
                        .foregroundStyle(.primary.opacity(0.88))
                    Text("采用 SKILL_KING_MANAGED 区块安全合并 · 保留区块外手写内容")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Button("+ 新建规则块") {
                    editorSession = RuleEditorSession(existing: nil)
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .pointingHand()

                Button("同步到全部工具 (\(driftCount))") {
                    Task { await store.syncRules() }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.regular)
                .disabled(driftCount == 0)
                .pointingHand(driftCount > 0)
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            ScrollView {
                LazyVStack(alignment: .leading, spacing: 14) {
                    if store.rulesTab == "targets" {
                        targetsSection
                    } else {
                        rulesSection
                    }
                }
                .padding(20)
            }
        }
        .sheet(item: $editorSession) { session in
            RuleEditorSheet(store: store, existing: session.existing) {
                editorSession = nil
            }
        }
        .sheet(item: $adoptTarget) { target in
            RuleMergeSheet(store: store, target: target) {
                adoptTarget = nil
            }
        }
        .sheet(item: $orderingTarget) { target in
            TargetRuleOrderSheet(store: store, target: target) {
                orderingTarget = nil
            }
        }
        .sheet(isPresented: Binding(
            get: { diffTargetID != nil },
            set: { if !$0 { diffTargetID = nil } }
        )) {
            if let tid = diffTargetID {
                RuleDiffPreviewSheet(store: store, targetID: tid) {
                    diffTargetID = nil
                }
            }
        }
        .alert(
            "确认删除规则「\(pendingDeleteRule?.title ?? "")」？",
            isPresented: Binding(
                get: { pendingDeleteRule != nil },
                set: { if !$0 { pendingDeleteRule = nil } }
            )
        ) {
            Button("取消", role: .cancel) { pendingDeleteRule = nil }
            Button("确认删除", role: .destructive) {
                if let rule = pendingDeleteRule {
                    pendingDeleteRule = nil
                    Task { await store.deleteRule(id: rule.id) }
                }
            }
        } message: {
            Text("将从 Skill King 规则库中移除此规则块（不会立即改动各客户端本地文件，仅在下次执行正向同步时生效）。此操作不可撤销。")
        }
    }

    private var targetsSection: some View {
        VStack(spacing: 0) {
            HStack {
                Text("各客户端规则文件生效状态")
                    .font(SKFont.secondary.weight(.bold))
                    .foregroundStyle(.secondary)
                Spacer()
                Text("点击「反向收编」打开三栏行级对比")
                    .font(SKFont.secondary)
                    .foregroundStyle(.tertiary)
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 11)
            .background(Color.primary.opacity(0.045))

            Divider()

            VStack(spacing: 6) {
                ForEach(store.ruleTargets) { target in
                    HStack(spacing: 12) {
                        HarnessLogoView(harnessID: target.id, label: target.label, isEnabled: target.exists, size: 24)
                            .frame(width: 34, height: 34)
                            .background(.quaternary.opacity(0.45), in: RoundedRectangle(cornerRadius: 8))

                        VStack(alignment: .leading, spacing: 4) {
                            HStack(spacing: 7) {
                                Text(target.label).font(SKFont.rowTitle)
                                StatusTag(
                                    text: target.status == "synced" ? "已同步" : (target.status == "missing" ? "缺失文件" : (target.status == "unmanaged" ? "仅本地" : "待同步")),
                                    color: target.status == "synced" ? .green : (target.status == "missing" ? .red : (target.status == "unmanaged" ? .secondary : .orange))
                                )
                                StatusTag(
                                    text: (target.id == "antigravity" || target.id == "cursor") ? "桌面应用" : "AI CLI",
                                    color: .secondary
                                )
                            }
                            HStack(spacing: 6) {
                                Text(target.path)
                                    .font(SKFont.mono)
                                    .foregroundStyle(.secondary)
                                    .lineLimit(1)
                                    .truncationMode(.middle)
                                if target.status != "synced", !target.note.isEmpty {
                                    Text("· \(target.note)")
                                        .font(SKFont.secondary)
                                        .foregroundStyle(.tertiary)
                                        .lineLimit(1)
                                }
                            }
                        }
                        Spacer()

                        if target.activeRuleCount > 1 {
                            Button("编排顺序 (\(target.activeRuleCount))\(target.customOrder == true ? " · 已自定义" : "")") {
                                orderingTarget = target
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.regular)
                            .pointingHand()
                        }

                        if !target.discoveredBlocks.isEmpty {
                            Button("反向收编 (\(target.discoveredBlocks.count))") {
                                adoptTarget = target
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.regular)
                            .pointingHand()
                        }

                        Button("预览 Diff") {
                            diffTargetID = target.id
                        }
                        .buttonStyle(.borderedProminent)
                        .controlSize(.regular)
                        .pointingHand()
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 11)
                }
            }
            .padding(8)
        }
        .background(Color.secondary.opacity(0.08))
        .clipShape(RoundedRectangle(cornerRadius: 14))
        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
    }

    private var rulesSection: some View {
        Group {
            if filteredRules.isEmpty {
                VStack(spacing: 12) {
                    Image(systemName: "text.badge.checkmark")
                        .font(.system(size: 32))
                        .foregroundStyle(.secondary)
                    Text("暂无\(store.rulesTab == "base" ? "通用基线" : "工具专属")规则")
                        .font(SKFont.cardTitle)
                    Text("你可以新建规则块，或前往「各端生效状态」从 Codex / Antigravity 等本地文件反向收编。")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                    HStack(spacing: 10) {
                        Button("去各端反向收编") {
                            store.rulesTab = "targets"
                        }
                        .buttonStyle(.bordered)
                        Button("+ 新建规则块") {
                            editorSession = RuleEditorSession(existing: nil)
                        }
                        .buttonStyle(.borderedProminent)
                    }
                }
                .frame(maxWidth: .infinity)
                .padding(.vertical, 48)
                .background(Color.secondary.opacity(0.08), in: RoundedRectangle(cornerRadius: 14))
                .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
            } else {
                ForEach(Array(filteredRules.enumerated()), id: \.element.id) { idx, rule in
                    RuleCardView(
                        store: store,
                        rule: rule,
                        index: idx,
                        total: filteredRules.count,
                        onMoveUp: {
                            moveRule(at: idx, delta: -1)
                        },
                        onMoveDown: {
                            moveRule(at: idx, delta: 1)
                        },
                        onDropReorder: { draggedID in
                            moveRuleByID(draggedID: draggedID, onto: rule.id)
                        },
                        onEdit: {
                            editorSession = RuleEditorSession(existing: rule)
                        },
                        onDelete: {
                            pendingDeleteRule = rule
                        }
                    )
                }
            }
        }
    }

    private func moveRule(at index: Int, delta: Int) {
        let list = filteredRules
        let target = index + delta
        guard target >= 0 && target < list.count else { return }
        var ids = list.map(\.id)
        let moved = ids.remove(at: index)
        ids.insert(moved, at: target)
        let scope = store.rulesTab == "harness" ? "harness" : "base"
        Task { await store.reorderRules(scope: scope, ids: ids) }
    }

    private func moveRuleByID(draggedID: String, onto targetID: String) {
        guard draggedID != targetID else { return }
        var ids = filteredRules.map(\.id)
        guard let fromIdx = ids.firstIndex(of: draggedID), let toIdx = ids.firstIndex(of: targetID) else { return }
        let moved = ids.remove(at: fromIdx)
        ids.insert(moved, at: toIdx)
        let scope = store.rulesTab == "harness" ? "harness" : "base"
        Task { await store.reorderRules(scope: scope, ids: ids) }
    }
}

// MARK: - Rule Card with Preview / Source / Split & Collapsible Height

private struct RuleCardView: View {
    @Bindable var store: AppStore
    let rule: RuleItemDTO
    let index: Int
    let total: Int
    let onMoveUp: () -> Void
    let onMoveDown: () -> Void
    let onDropReorder: (String) -> Void
    let onEdit: () -> Void
    let onDelete: () -> Void

    @State private var viewMode: String = "preview" // preview | source | split
    @State private var isExpanded = false
    @State private var isDropTargeted = false

    private var lineCount: Int {
        rule.body.split(separator: "\n", omittingEmptySubsequences: false).count
    }

    private var isLong: Bool {
        lineCount > 6 || rule.body.count > 260
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .center) {
                HStack(spacing: 7) {
                    Image(systemName: "line.3.horizontal")
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(.tertiary)
                        .help("拖拽卡片可调整写入顺序")
                    Text("#\(index + 1)")
                        .font(.system(size: 11, weight: .bold, design: .monospaced))
                        .foregroundStyle(.secondary)
                        .padding(.horizontal, 6)
                        .padding(.vertical, 2)
                        .background(Color.secondary.opacity(0.14), in: RoundedRectangle(cornerRadius: 5))
                    Text(rule.title).font(SKFont.cardTitle)
                    StatusTag(
                        text: rule.scope == "base" ? "通用基线" : "仅 \(rule.harness ?? "工具专属")",
                        color: rule.scope == "base" ? .green : .purple
                    )
                }
                Spacer()
                HStack(spacing: 6) {
                    HStack(spacing: 2) {
                        Button(action: onMoveUp) {
                            Image(systemName: "arrow.up")
                                .font(.system(size: 11, weight: .semibold))
                        }
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                        .disabled(index == 0)
                        .pointingHand(index > 0)
                        .help("上移一位")

                        Button(action: onMoveDown) {
                            Image(systemName: "arrow.down")
                                .font(.system(size: 11, weight: .semibold))
                        }
                        .buttonStyle(.bordered)
                        .controlSize(.small)
                        .disabled(index >= total - 1)
                        .pointingHand(index < total - 1)
                        .help("下移一位")
                    }

                    Picker("展示模式", selection: $viewMode) {
                        Text("预览").tag("preview")
                        Text("源码").tag("source")
                        Text("对照").tag("split")
                    }
                    .pickerStyle(.segmented)
                    .labelsHidden()
                    .controlSize(.small)
                    .frame(width: 150)
                    .pointingHand()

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
                let limit: Int? = isExpanded ? nil : 10
                if viewMode == "source" {
                    bodyBox {
                        RuleSourceLinesView(text: rule.body, maxLines: limit)
                    }
                } else if viewMode == "preview" {
                    bodyBox {
                        RuleMarkdownView(text: rule.body, showLineNumbers: false, maxLines: limit)
                    }
                } else {
                    HStack(alignment: .top, spacing: 0) {
                        VStack(spacing: 0) {
                            splitHeader("Markdown 源码")
                            bodyBox {
                                RuleSourceLinesView(text: rule.body, maxLines: limit)
                            }
                        }
                        .frame(maxWidth: .infinity)

                        Divider()

                        VStack(spacing: 0) {
                            splitHeader("渲染预览")
                            bodyBox {
                                RuleMarkdownView(text: rule.body, showLineNumbers: true, maxLines: limit)
                            }
                        }
                        .frame(maxWidth: .infinity)
                    }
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
                Text("分发目标：")
                    .font(SKFont.secondary)
                    .foregroundStyle(.tertiary)
                ForEach(ruleHarnessIDs, id: \.self) { hid in
                    let on = rule.targets[hid] ?? false
                    Button(hid) {
                        var next = rule.targets
                        next[hid] = !on
                        let updated = RuleItemDTO(
                            id: rule.id,
                            scope: rule.scope,
                            harness: rule.harness,
                            order: rule.order,
                            title: rule.title,
                            summary: rule.summary,
                            body: rule.body,
                            targets: next,
                            updatedAt: rule.updatedAt
                        )
                        Task { await store.saveRule(updated) }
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
        .overlay(
            RoundedRectangle(cornerRadius: 14)
                .stroke(isDropTargeted ? Color.accentColor : Color.secondary.opacity(0.18), lineWidth: isDropTargeted ? 2 : 1)
        )
        .draggable(rule.id)
        .dropDestination(for: String.self) { items, _ in
            guard let draggedID = items.first else { return false }
            onDropReorder(draggedID)
            return true
        } isTargeted: { targeted in
            isDropTargeted = targeted
        }
    }

    @ViewBuilder
    private func bodyBox<Content: View>(@ViewBuilder content: () -> Content) -> some View {
        if isExpanded || !isLong {
            content()
                .padding(12)
                .frame(maxWidth: .infinity, alignment: .leading)
        } else {
            ScrollView {
                content()
                    .padding(12)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .frame(height: 170)
        }
    }

    private func splitHeader(_ title: String) -> some View {
        Text(title)
            .font(.system(size: 11, weight: .semibold))
            .foregroundStyle(.secondary)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .background(Color.primary.opacity(0.04))
    }
}

private struct RuleSourceLinesView: View {
    let text: String
    var maxLines: Int? = nil

    var body: some View {
        let all = text.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
        let lines = maxLines.map { Array(all.prefix($0)) } ?? all
        LazyVStack(alignment: .leading, spacing: 4) {
            ForEach(Array(lines.enumerated()), id: \.offset) { idx, line in
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    Text("\(idx + 1)")
                        .font(.system(size: 11, design: .monospaced))
                        .foregroundStyle(.tertiary)
                        .frame(width: 24, alignment: .trailing)
                    Text(line.isEmpty ? " " : line)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

private struct RuleMarkdownView: View {
    let text: String
    var showLineNumbers: Bool = false
    var maxLines: Int? = nil

    var body: some View {
        let all = text.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
        let lines = maxLines.map { Array(all.prefix($0)) } ?? all
        LazyVStack(alignment: .leading, spacing: 4) {
            ForEach(Array(lines.enumerated()), id: \.offset) { idx, raw in
                HStack(alignment: .firstTextBaseline, spacing: 10) {
                    if showLineNumbers {
                        Text("\(idx + 1)")
                            .font(.system(size: 11, design: .monospaced))
                            .foregroundStyle(.tertiary)
                            .frame(width: 24, alignment: .trailing)
                    }
                    markdownLineView(raw)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder
    private func markdownLineView(_ raw: String) -> some View {
        let trimmed = raw.trimmingCharacters(in: .whitespaces)
        if trimmed.isEmpty {
            Text(" ").font(.system(size: 12))
        } else if trimmed.hasPrefix("<!--") && trimmed.hasSuffix("-->") {
            Text(trimmed)
                .font(.system(size: 11, design: .monospaced))
                .foregroundStyle(.tertiary)
        } else if trimmed == "---" || trimmed == "***" {
            Divider().padding(.vertical, 3)
        } else if trimmed.hasPrefix("### ") {
            inlineText(String(trimmed.dropFirst(4)))
                .font(.system(size: 12.5, weight: .bold))
                .foregroundStyle(.primary)
        } else if trimmed.hasPrefix("## ") {
            inlineText(String(trimmed.dropFirst(3)))
                .font(.system(size: 13.5, weight: .bold))
                .foregroundStyle(.primary)
        } else if trimmed.hasPrefix("# ") {
            inlineText(String(trimmed.dropFirst(2)))
                .font(.system(size: 15, weight: .bold))
                .foregroundStyle(.primary)
        } else if trimmed.hasPrefix("- ") || trimmed.hasPrefix("* ") {
            let isNested = raw.hasPrefix("  ") || raw.hasPrefix("\t")
            HStack(alignment: .top, spacing: 6) {
                Text("•").foregroundStyle(.secondary)
                inlineText(String(trimmed.dropFirst(2)))
                    .font(.system(size: 12.5))
                    .foregroundStyle(.primary.opacity(0.88))
            }
            .padding(.leading, isNested ? 16 : 4)
        } else {
            inlineText(trimmed)
                .font(.system(size: 12.5))
                .foregroundStyle(.primary.opacity(0.88))
        }
    }

    private func inlineText(_ source: String) -> Text {
        if let attr = try? AttributedString(
            markdown: source,
            options: AttributedString.MarkdownParsingOptions(interpretedSyntax: .inlineOnlyPreservingWhitespace)
        ) {
            return Text(attr)
        }
        return Text(source)
    }
}

// MARK: - WebStorm 3-Pane Merge Workbench Sheet

private struct MergeLineItem: Identifiable {
    let id = UUID()
    let text: String
    var picked: Bool
}

private struct MergeBlockModel: Identifiable {
    let id: String
    let title: String
    let status: String
    var choice: String // base | harness | use_base | ignore
    var localLines: [MergeLineItem]
    var baseLines: [MergeLineItem]
    var mergedText: String
}

private struct RuleMergeSheet: View {
    @Bindable var store: AppStore
    let target: RuleTargetStatusDTO
    let onFinish: () -> Void

    @State private var blocks: [MergeBlockModel] = []
    @State private var activeID: String = ""
    @State private var isSaving = false

    private var activeIndex: Int? {
        blocks.firstIndex(where: { $0.id == activeID }) ?? (blocks.isEmpty ? nil : 0)
    }

    private var selectedCount: Int {
        blocks.filter { $0.choice != "ignore" }.count
    }

    private var discardCount: Int {
        blocks.filter { $0.choice == "discard" }.count
    }

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text("三栏对比与反向收编 · \(target.label)")
                        .font(.title3.bold())
                    Text("\(target.path) · 勾选顶部段落批量收编，点段落名进入三栏逐行微调")
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Button("取消") { onFinish() }
                    .keyboardShortcut(.cancelAction)
            }
            .padding(16)

            Divider()

            // Block Switcher Strip with direct checkboxes
            HStack(spacing: 8) {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 6) {
                        ForEach(Array(blocks.enumerated()), id: \.element.id) { idx, blk in
                            let isViewing = blk.id == (activeIndex.map { blocks[$0].id } ?? "")
                            let isChecked = blk.choice != "ignore"
                            HStack(spacing: 6) {
                                Button {
                                    toggleBlockCheck(idx: idx)
                                } label: {
                                    Image(systemName: isChecked ? "checkmark.square.fill" : "square")
                                        .font(.system(size: 13))
                                        .foregroundStyle(isChecked ? Color.green : Color.secondary)
                                }
                                .buttonStyle(.plain)
                                .pointingHand()
                                .help(isChecked ? "取消勾选（保留本地不管）" : "勾选收编到通用基线")

                                Button {
                                    activeID = blk.id
                                } label: {
                                    HStack(spacing: 5) {
                                        Text((blk.status == "conflict" ? "⚠ " : "") + blk.title)
                                            .font(.system(size: 12, weight: .semibold))
                                        if isChecked {
                                            Text(blk.choice == "discard" ? "删除" : (blk.choice == "harness" ? "专属" : "基线"))
                                                .font(.system(size: 10, weight: .semibold))
                                                .padding(.horizontal, 5)
                                                .padding(.vertical, 1)
                                                .background((blk.choice == "discard" ? Color.red : Color.green).opacity(0.20), in: Capsule())
                                                .foregroundStyle(blk.choice == "discard" ? .red : .green)
                                        }
                                    }
                                }
                                .buttonStyle(.plain)
                                .pointingHand()
                            }
                            .padding(.horizontal, 10)
                            .padding(.vertical, 6)
                            .background(isViewing ? Color.accentColor.opacity(0.20) : Color.secondary.opacity(0.10), in: RoundedRectangle(cornerRadius: 8))
                            .overlay(
                                RoundedRectangle(cornerRadius: 8)
                                    .stroke(isViewing ? Color.accentColor.opacity(0.6) : Color.clear, lineWidth: 1)
                            )
                            .foregroundStyle(isViewing ? Color.accentColor : Color.primary.opacity(0.85))
                        }
                    }
                    .padding(.vertical, 9)
                }

                Button(selectedCount < blocks.count ? "全选" : "全不选") {
                    toggleAllBlocks()
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                .pointingHand()
            }
            .padding(.horizontal, 16)
            .background(Color.primary.opacity(0.03))

            Divider()

            if let idx = activeIndex {
                // One-Click Disposition Bar
                HStack(spacing: 8) {
                    Text("本段去向：").font(SKFont.secondary).foregroundStyle(.secondary)
                    choicePill(idx: idx, value: "base", label: "收录到通用基线")
                    choicePill(idx: idx, value: "harness", label: "收录为 \(target.label) 专属")
                    if blocks[idx].status == "conflict" {
                        choicePill(idx: idx, value: "use_base", label: "以通用基线为准")
                    }
                    choicePill(idx: idx, value: "ignore", label: "保留本地不管")
                    choicePill(idx: idx, value: "discard", label: "从本地删除（丢弃）", destructive: true)
                    Spacer()
                    Button("全选左侧 »") { pickAll(idx: idx, mode: "left") }.controlSize(.small)
                    Button("两边合并") { pickAll(idx: idx, mode: "both") }.controlSize(.small)
                    if !blocks[idx].baseLines.isEmpty {
                        Button("« 全选右侧") { pickAll(idx: idx, mode: "right") }.controlSize(.small)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 9)

                Divider()

                // 3-Pane Merge Grid
                HStack(spacing: 0) {
                    // Left: Local File
                    VStack(spacing: 0) {
                        paneHeader("本地文件", count: "\(blocks[idx].localLines.count) 行")
                        ScrollView {
                            LazyVStack(spacing: 0) {
                                ForEach(Array(blocks[idx].localLines.enumerated()), id: \.element.id) { lineIdx, line in
                                    HStack(alignment: .top, spacing: 6) {
                                        Text("\(lineIdx + 1)")
                                            .font(.system(size: 11, design: .monospaced))
                                            .foregroundStyle(.tertiary)
                                            .frame(width: 22, alignment: .trailing)
                                        Text(line.text)
                                            .font(.system(size: 12, design: .monospaced))
                                            .strikethrough(!line.picked)
                                            .opacity(line.picked ? 1 : 0.45)
                                            .frame(maxWidth: .infinity, alignment: .leading)
                                        Button(line.picked ? "✓" : "»") {
                                            toggleLine(idx: idx, side: "left", lineIdx: lineIdx)
                                        }
                                        .buttonStyle(.bordered)
                                        .controlSize(.mini)
                                    }
                                    .padding(.horizontal, 8)
                                    .padding(.vertical, 4)
                                    .background(line.picked ? Color.green.opacity(0.11) : Color.clear)
                                }
                            }
                        }
                    }
                    .frame(maxWidth: .infinity)

                    Divider()

                    // Middle: Final Result
                    VStack(spacing: 0) {
                        paneHeader(
                            "最终留存结果（实时合成 · 可微调）",
                            count: blocks[idx].choice == "discard" ? "将从本地删除" : (blocks[idx].choice == "ignore" ? "保留本地不管" : "\(blocks[idx].mergedText.split(separator: "\n").count) 行"),
                            accent: blocks[idx].choice != "discard"
                        )
                        if blocks[idx].choice == "ignore" {
                            Text("已选择「保留本地不管」\n该段落将留在托管区之外，同步时原封不动保留。")
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                                .multilineTextAlignment(.center)
                                .frame(maxWidth: .infinity, maxHeight: .infinity)
                                .padding()
                        } else if blocks[idx].choice == "discard" {
                            Text("已选择「从本地删除（丢弃）」\n确认后将先自动备份本地文件，再从此文件中精准移除该段落。")
                                .font(SKFont.secondary)
                                .foregroundStyle(.red)
                                .multilineTextAlignment(.center)
                                .frame(maxWidth: .infinity, maxHeight: .infinity)
                                .padding()
                        } else {
                            TextEditor(text: Binding(
                                get: { blocks[idx].mergedText },
                                set: { blocks[idx].mergedText = $0 }
                            ))
                            .font(.system(size: 12, design: .monospaced))
                            .padding(8)
                        }
                    }
                    .frame(maxWidth: .infinity)

                    Divider()

                    // Right: Current Baseline
                    VStack(spacing: 0) {
                        paneHeader("当前通用基线（真源）", count: "\(blocks[idx].baseLines.count) 行")
                        if blocks[idx].baseLines.isEmpty {
                            Text("通用基线中尚无此规则段\n可在左侧点 » 逐行收录")
                                .font(SKFont.secondary)
                                .foregroundStyle(.tertiary)
                                .multilineTextAlignment(.center)
                                .frame(maxWidth: .infinity, maxHeight: .infinity)
                                .padding()
                        } else {
                            ScrollView {
                                LazyVStack(spacing: 0) {
                                    ForEach(Array(blocks[idx].baseLines.enumerated()), id: \.element.id) { lineIdx, line in
                                        HStack(alignment: .top, spacing: 6) {
                                            Button(line.picked ? "✓" : "«") {
                                                toggleLine(idx: idx, side: "right", lineIdx: lineIdx)
                                            }
                                            .buttonStyle(.bordered)
                                            .controlSize(.mini)
                                            Text("\(lineIdx + 1)")
                                                .font(.system(size: 11, design: .monospaced))
                                                .foregroundStyle(.tertiary)
                                                .frame(width: 22, alignment: .trailing)
                                            Text(line.text)
                                                .font(.system(size: 12, design: .monospaced))
                                                .strikethrough(!line.picked)
                                                .opacity(line.picked ? 1 : 0.45)
                                                .frame(maxWidth: .infinity, alignment: .leading)
                                        }
                                        .padding(.horizontal, 8)
                                        .padding(.vertical, 4)
                                        .background(line.picked ? Color.green.opacity(0.11) : Color.clear)
                                    }
                                }
                            }
                        }
                    }
                    .frame(maxWidth: .infinity)
                }
                .frame(maxHeight: .infinity)
            }

            Divider()

            HStack(spacing: 10) {
                Text(
                    discardCount > 0
                        ? "已选 \(selectedCount) / \(blocks.count) 段（其中 \(discardCount) 段将从本地文件删除，可选是否备份）"
                        : "已勾选 \(selectedCount) / \(blocks.count) 段将收编至规则库（不会改动本地文件）"
                )
                .font(SKFont.secondary)
                .foregroundStyle(discardCount > 0 ? .red : .secondary)
                Spacer()
                Button("取消") { onFinish() }.pointingHand()
                if discardCount > 0 {
                    Button(isSaving ? "处理中…" : "备份并处理") {
                        submitAdopt(skipBackup: false)
                    }
                    .buttonStyle(.bordered)
                    .disabled(isSaving || selectedCount == 0)
                    .pointingHand(!isSaving && selectedCount > 0)

                    Button(isSaving ? "处理中…" : "直接处理（不备份删除 \(discardCount) 段）", role: .destructive) {
                        submitAdopt(skipBackup: true)
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.red)
                    .disabled(isSaving || selectedCount == 0)
                    .pointingHand(!isSaving && selectedCount > 0)
                } else {
                    Button(isSaving ? "处理中…" : "确认收编（已选 \(selectedCount) 段）") {
                        submitAdopt(skipBackup: false)
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(isSaving || selectedCount == 0)
                    .pointingHand(!isSaving && selectedCount > 0)
                }
            }
            .padding(14)
        }
        .frame(width: 1080, height: 660)
        .onAppear {
            if blocks.isEmpty {
                blocks = target.discoveredBlocks.map { blk in
                    let lLines = blk.localText.split(separator: "\n").map {
                        MergeLineItem(text: String($0), picked: false)
                    }
                    let rLines = (blk.baseText ?? "").split(separator: "\n").map {
                        MergeLineItem(text: String($0), picked: false)
                    }
                    return MergeBlockModel(id: blk.id, title: blk.title, status: blk.status, choice: "ignore", localLines: lLines, baseLines: rLines, mergedText: "")
                }
                activeID = blocks.first(where: { $0.status == "conflict" })?.id ?? blocks.first?.id ?? ""
            }
        }
    }

    private func toggleBlockCheck(idx: Int) {
        if blocks[idx].choice == "ignore" {
            blocks[idx].choice = "base"
            for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = true }
            for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
            recompute(idx: idx)
        } else {
            blocks[idx].choice = "ignore"
            for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = false }
            for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
            blocks[idx].mergedText = ""
        }
    }

    private func submitAdopt(skipBackup: Bool) {
        isSaving = true
        let count = selectedCount
        let discarded = discardCount
        let decisions = blocks.map {
            let text = $0.choice == "discard"
                ? $0.localLines.map(\.text).joined(separator: "\n")
                : $0.mergedText
            return RuleAdoptDecisionBody(blockId: $0.id, title: $0.title, choice: $0.choice, mergedText: text)
        }
        Task {
            let ok = await store.adoptRuleBlocks(targetId: target.id, decisions: decisions, skipBackup: skipBackup)
            isSaving = false
            if ok {
                if discarded > 0 {
                    store.notify(
                        skipBackup
                            ? "已处理 \(count) 段规则（已直接从本地删除 \(discarded) 段，未备份）"
                            : "已处理 \(count) 段规则（含备份并从本地删除 \(discarded) 段）"
                    )
                } else {
                    store.notify("已将 \(count) 段规则收编至规则库（未改动本地文件）")
                }
                onFinish()
            }
        }
    }

    private func toggleAllBlocks() {
        let shouldSelect = selectedCount < blocks.count
        for idx in blocks.indices {
            if shouldSelect {
                if blocks[idx].choice == "ignore" {
                    blocks[idx].choice = "base"
                    for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = true }
                    for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
                    recompute(idx: idx)
                }
            } else {
                blocks[idx].choice = "ignore"
                for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = false }
                for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
                blocks[idx].mergedText = ""
            }
        }
    }

    private func paneHeader(_ title: String, count: String, accent: Bool = false) -> some View {
        HStack {
            Text(title).font(SKFont.secondary.weight(.semibold))
            Spacer()
            Text(count).font(SKFont.mono).foregroundStyle(.secondary)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
        .background(accent ? Color.green.opacity(0.09) : Color.primary.opacity(0.05))
    }

    private func choicePill(idx: Int, value: String, label: String, destructive: Bool = false) -> some View {
        let active = blocks[idx].choice == value
        return Button(label) {
            blocks[idx].choice = value
            if value == "ignore" {
                for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = false }
                for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
                blocks[idx].mergedText = ""
            } else if value == "discard" {
                for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = false }
                for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = false }
                blocks[idx].mergedText = blocks[idx].localLines.map(\.text).joined(separator: "\n")
            } else if value == "use_base" {
                for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = false }
                for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = true }
                recompute(idx: idx)
            } else if !blocks[idx].localLines.contains(where: \.picked) && !blocks[idx].baseLines.contains(where: \.picked) {
                for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = true }
                recompute(idx: idx)
            }
        }
        .buttonStyle(.bordered)
        .tint(active ? (destructive ? .red : .accentColor) : (destructive ? .red.opacity(0.6) : .secondary))
        .controlSize(.small)
        .pointingHand()
    }

    private func toggleLine(idx: Int, side: String, lineIdx: Int) {
        if side == "left" {
            blocks[idx].localLines[lineIdx].picked.toggle()
        } else {
            blocks[idx].baseLines[lineIdx].picked.toggle()
        }
        if blocks[idx].choice == "ignore" { blocks[idx].choice = "base" }
        recompute(idx: idx)
    }

    private func pickAll(idx: Int, mode: String) {
        for i in blocks[idx].localLines.indices { blocks[idx].localLines[i].picked = (mode == "left" || mode == "both") }
        for i in blocks[idx].baseLines.indices { blocks[idx].baseLines[i].picked = (mode == "right" || mode == "both") }
        blocks[idx].choice = (mode == "right") ? "use_base" : "base"
        recompute(idx: idx)
    }

    private func recompute(idx: Int) {
        let left = blocks[idx].localLines.filter(\.picked).map(\.text)
        let right = blocks[idx].baseLines.filter(\.picked).map(\.text)
        blocks[idx].mergedText = (left + right).joined(separator: "\n")
    }
}

// MARK: - File Diff Preview Sheet

private struct RuleDiffPreviewSheet: View {
    @Bindable var store: AppStore
    let targetID: String
    let onClose: () -> Void
    @State private var preview: TargetDiffPreviewDTO?
    @State private var syncing = false

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text("文件写入 Diff 预览 · \(preview?.label ?? targetID)")
                        .font(.title3.bold())
                    if let p = preview {
                        Text("\(p.path) · 写入前将自动备份至：\(p.backupPath)")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                            .truncationMode(.middle)
                    }
                }
                Spacer()
                Button("关闭", action: onClose).keyboardShortcut(.cancelAction)
            }
            .padding(16)

            Divider()

            if let preview {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 2) {
                        ForEach(Array(preview.lines.enumerated()), id: \.offset) { _, line in
                            HStack(alignment: .top, spacing: 8) {
                                Text(line.type == "add" ? "+" : (line.type == "del" ? "-" : (line.type == "meta" ? "@" : " ")))
                                    .frame(width: 12)
                                Text(line.text)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .textSelection(.enabled)
                            }
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundStyle(diffFg(line.type))
                            .padding(.horizontal, 12)
                            .padding(.vertical, 2.5)
                            .background(diffBg(line.type))
                        }
                    }
                    .padding(.vertical, 8)
                }
                .background(Color.black.opacity(0.30))
            } else {
                ProgressView("正在生成行级 Diff…")
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
            }

            Divider()

            HStack {
                Spacer()
                Button("取消", action: onClose)
                Button(syncing ? "同步中…" : "备份并同步此文件") {
                    syncing = true
                    Task {
                        await store.syncRules(targetIds: [targetID])
                        syncing = false
                        onClose()
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(syncing || preview == nil)
            }
            .padding(14)
        }
        .frame(width: 780, height: 540)
        .task {
            preview = await store.previewRuleDiff(targetId: targetID)
        }
    }

    private func diffFg(_ type: String) -> Color {
        switch type {
        case "add": return .green
        case "del": return .red
        case "meta": return .cyan
        default: return .secondary
        }
    }

    private func diffBg(_ type: String) -> Color {
        switch type {
        case "add": return Color.green.opacity(0.11)
        case "del": return Color.red.opacity(0.12)
        case "meta": return Color.blue.opacity(0.10)
        default: return .clear
        }
    }
}

// MARK: - Per-Target Effective Order Sheet

private struct TargetRuleOrderSheet: View {
    @Bindable var store: AppStore
    let target: RuleTargetStatusDTO
    let onClose: () -> Void

    @State private var orderedRules: [RuleItemDTO] = []
    @State private var dropTargetID: String?
    @State private var saving = false

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading, spacing: 3) {
                    Text("编排生效顺序 · \(target.label)")
                        .font(.title3.bold())
                    Text("以下顺序即写入 \(target.path) 的最终顺序，可自由穿插「通用基线」与「工具专属」")
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                Spacer()
                Button("取消", action: onClose).keyboardShortcut(.cancelAction)
            }
            .padding(16)

            Divider()

            ScrollView {
                VStack(spacing: 8) {
                    ForEach(Array(orderedRules.enumerated()), id: \.element.id) { idx, item in
                        HStack(spacing: 10) {
                            Image(systemName: "line.3.horizontal")
                                .font(.system(size: 11, weight: .semibold))
                                .foregroundStyle(.tertiary)
                            Text("#\(idx + 1)")
                                .font(.system(size: 11, weight: .bold, design: .monospaced))
                                .foregroundStyle(.secondary)
                                .frame(width: 28)
                                .padding(.vertical, 3)
                                .background(Color.secondary.opacity(0.14), in: RoundedRectangle(cornerRadius: 5))
                            Text(item.title)
                                .font(SKFont.rowTitle)
                                .lineLimit(1)
                            Spacer()
                            StatusTag(
                                text: item.scope == "base" ? "通用基线" : "仅 \(item.harness ?? "工具专属")",
                                color: item.scope == "base" ? .green : .purple
                            )
                            HStack(spacing: 2) {
                                Button {
                                    move(at: idx, delta: -1)
                                } label: {
                                    Image(systemName: "arrow.up").font(.system(size: 11, weight: .semibold))
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.small)
                                .disabled(idx == 0)
                                .pointingHand(idx > 0)

                                Button {
                                    move(at: idx, delta: 1)
                                } label: {
                                    Image(systemName: "arrow.down").font(.system(size: 11, weight: .semibold))
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.small)
                                .disabled(idx >= orderedRules.count - 1)
                                .pointingHand(idx < orderedRules.count - 1)
                            }
                        }
                        .padding(.horizontal, 12)
                        .padding(.vertical, 10)
                        .background(Color.secondary.opacity(0.09), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(
                            RoundedRectangle(cornerRadius: 10)
                                .stroke(dropTargetID == item.id ? Color.accentColor : Color.secondary.opacity(0.16), lineWidth: dropTargetID == item.id ? 2 : 1)
                        )
                        .draggable(item.id)
                        .dropDestination(for: String.self) { items, _ in
                            guard let dragged = items.first else { return false }
                            moveByID(draggedID: dragged, onto: item.id)
                            return true
                        } isTargeted: { targeted in
                            dropTargetID = targeted ? item.id : (dropTargetID == item.id ? nil : dropTargetID)
                        }
                    }
                }
                .padding(16)
            }

            Divider()

            HStack {
                if target.customOrder == true {
                    Button("恢复默认顺序") {
                        saving = true
                        Task {
                            let ok = await store.setTargetRuleOrder(targetId: target.id, ids: [])
                            saving = false
                            if ok { onClose() }
                        }
                    }
                    .buttonStyle(.bordered)
                    .disabled(saving)
                    .pointingHand(!saving)
                } else {
                    Text("默认顺序：通用基线在前，工具专属在后")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                Button("取消", action: onClose).pointingHand()
                Button(saving ? "保存中…" : "保存顺序") {
                    saving = true
                    let ids = orderedRules.map(\.id)
                    Task {
                        let ok = await store.setTargetRuleOrder(targetId: target.id, ids: ids)
                        saving = false
                        if ok { onClose() }
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(saving)
                .pointingHand(!saving)
            }
            .padding(14)
        }
        .frame(width: 640, height: 480)
        .onAppear {
            if orderedRules.isEmpty {
                let byID = Dictionary(uniqueKeysWithValues: store.rules.map { ($0.id, $0) })
                var list: [RuleItemDTO] = []
                for id in (target.effectiveOrder ?? []) {
                    if let r = byID[id] { list.append(r) }
                }
                for r in store.rules where (r.targets[target.id] ?? false) && !list.contains(where: { $0.id == r.id }) {
                    list.append(r)
                }
                orderedRules = list
            }
        }
    }

    private func move(at index: Int, delta: Int) {
        let next = index + delta
        guard next >= 0 && next < orderedRules.count else { return }
        let moved = orderedRules.remove(at: index)
        orderedRules.insert(moved, at: next)
    }

    private func moveByID(draggedID: String, onto targetID: String) {
        guard draggedID != targetID,
              let fromIdx = orderedRules.firstIndex(where: { $0.id == draggedID }),
              let toIdx = orderedRules.firstIndex(where: { $0.id == targetID })
        else { return }
        let moved = orderedRules.remove(at: fromIdx)
        orderedRules.insert(moved, at: toIdx)
    }
}

// MARK: - Rule Editor Sheet

private struct RuleEditorSheet: View {
    @Bindable var store: AppStore
    let existing: RuleItemDTO?
    let onClose: () -> Void

    @State private var title: String
    @State private var scope: String
    @State private var bodyText: String

    init(store: AppStore, existing: RuleItemDTO?, onClose: @escaping () -> Void) {
        self.store = store
        self.existing = existing
        self.onClose = onClose
        _title = State(initialValue: existing?.title ?? "")
        _scope = State(initialValue: existing?.scope ?? "base")
        _bodyText = State(initialValue: existing?.body ?? "")
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                Text(existing == nil ? "新建规则块" : "编辑规则块").font(.title3.bold())
                Spacer()
                Button("取消", action: onClose).keyboardShortcut(.cancelAction)
            }
            .padding(16)
            Divider()
            VStack(alignment: .leading, spacing: 12) {
                TextField("规则标题（例如：防御性编程底线）", text: $title)
                    .textFieldStyle(.roundedBorder)
                Picker("层级", selection: $scope) {
                    Text("通用基线").tag("base")
                    Text("工具专属").tag("harness")
                }
                .pickerStyle(.segmented)
                .frame(width: 220)
                TextEditor(text: $bodyText)
                    .font(.system(size: 13, design: .monospaced))
                    .frame(minHeight: 200)
                    .padding(6)
                    .background(.quaternary.opacity(0.3), in: RoundedRectangle(cornerRadius: 8))
            }
            .padding(16)
            Divider()
            HStack {
                Spacer()
                Button("取消", action: onClose)
                Button("保存规则块") {
                    let targets = existing?.targets ?? Dictionary(uniqueKeysWithValues: ruleHarnessIDs.map { ($0, true) })
                    let item = RuleItemDTO(
                        id: existing?.id ?? "",
                        scope: scope,
                        harness: existing?.harness,
                        order: existing?.order,
                        title: title.trimmingCharacters(in: .whitespacesAndNewlines),
                        summary: "",
                        body: bodyText.trimmingCharacters(in: .whitespacesAndNewlines),
                        targets: targets,
                        updatedAt: nil
                    )
                    Task {
                        await store.saveRule(item)
                        onClose()
                    }
                }
                .buttonStyle(.borderedProminent)
                .disabled(title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
            }
            .padding(14)
        }
        .frame(width: 600, height: 420)
        .onAppear {
            if let existing {
                title = existing.title
                scope = existing.scope
                bodyText = existing.body
            }
        }
    }
}
