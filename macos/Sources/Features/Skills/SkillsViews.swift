import AppKit
import SkillKingCore
import SwiftUI

private struct SkillRowDisplayModel: Equatable {
    enum StateKind: Equatable {
        case managed
        case candidate
        case plugin
        case other(String)

        var label: String {
            switch self {
            case .managed: return "已接管"
            case .candidate: return "待确认接管"
            case .plugin: return "来自 Plugin"
            case .other(let raw): return raw
            }
        }

        var color: Color {
            switch self {
            case .managed: return .green
            case .candidate: return .orange
            case .plugin: return .purple
            case .other: return .secondary
            }
        }
    }

    let id: String
    let name: String
    let version: String?
    let description: String?
    let state: StateKind
    let customGroupRepoLabel: String?
    let isModified: Bool
    let enabledHarnessMask: UInt8
    let enabledCount: Int
    let canDelete: Bool

    init(skill: SkillItemDTO) {
        self.id = skill.id
        self.name = skill.name
        self.version = (skill.version?.isEmpty == false) ? skill.version : nil
        self.description = (skill.description?.isEmpty == false) ? skill.description : nil
        switch skill.managementState {
        case "managed": self.state = .managed
        case "candidate": self.state = .candidate
        case "plugin_component": self.state = .plugin
        default: self.state = .other(skill.managementState ?? "未知")
        }
        if let customGroup = skill.customGroup, !customGroup.isEmpty,
           let repoLabel = skill.provenance?.repositoryLabel, !repoLabel.isEmpty {
            self.customGroupRepoLabel = repoLabel
        } else {
            self.customGroupRepoLabel = nil
        }
        self.isModified = skill.customizationState == "modified"
        self.canDelete = skill.managementState == "managed" || skill.managementState == "candidate"

        var mask: UInt8 = 0
        var count = 0
        if let bindings = skill.bindings {
            for b in bindings where b.isEnabled {
                count += 1
                if let idx = Self.harnessIndex(b.harness) {
                    mask |= (1 << idx)
                }
            }
        }
        self.enabledHarnessMask = mask
        self.enabledCount = count
    }

    @inline(__always)
    static func harnessIndex(_ id: String) -> UInt8? {
        switch id {
        case "codex": return 0
        case "claude_code": return 1
        case "cursor": return 2
        case "opencode": return 3
        case "openclaw": return 4
        case "antigravity": return 5
        default: return nil
        }
    }
}

private enum GroupedSkillListEntry: Identifiable {
    case groupHeader(group: SkillSourceGroupDTO, isCollapsed: Bool, isFirstGroup: Bool)
    case skillRow(
        groupID: String,
        model: SkillRowDisplayModel,
        skill: SkillItemDTO,
        isFirstInGroup: Bool,
        isLastInGroup: Bool
    )

    var id: String {
        switch self {
        case .groupHeader(let group, _, _):
            return "hdr:\(group.id)"
        case .skillRow(let groupID, let model, _, _, _):
            return "row:\(groupID):\(model.id)"
        }
    }
}

struct SkillsWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var collapsedGroupIDs: Set<String> = []

    private static let homeDirectoryPath = FileManager.default.homeDirectoryForCurrentUser.path

    private func buildPresentationGroups() -> [SkillSourceGroupDTO] {
        var order: [String] = []
        var grouped: [String: (source: SkillSourceDTO, skills: [SkillItemDTO])] = [:]

        for group in store.skillGroups {
            for skill in group.skills {
                let effectiveSource = resolvePresentationSource(base: group.source, skill: skill)
                if grouped[effectiveSource.id] == nil {
                    order.append(effectiveSource.id)
                    grouped[effectiveSource.id] = (effectiveSource, [skill])
                } else {
                    grouped[effectiveSource.id]?.skills.append(skill)
                }
            }
        }
        return order.compactMap { id in
            guard let entry = grouped[id] else { return nil }
            return SkillSourceGroupDTO(source: entry.source, skills: entry.skills)
        }
    }

    private func resolvePresentationSource(base: SkillSourceDTO, skill: SkillItemDTO) -> SkillSourceDTO {
        // 1. 已托管 Skill：允许自定义分组优先覆盖，其次 Plugin、GitHub 仓库，最后统一归入「本地自定义」
        if base.kind == "canonical" || skill.managementState == "managed" {
            if let customGroup = skill.customGroup?.trimmingCharacters(in: .whitespacesAndNewlines), !customGroup.isEmpty {
                return SkillSourceDTO(
                    id: "custom_group:\(customGroup)",
                    name: customGroup,
                    label: customGroup,
                    kind: "custom_group",
                    repository: nil,
                    repositoryUrl: nil
                )
            }
            if let pluginId = skill.originPluginId, !pluginId.isEmpty {
                return SkillSourceDTO(
                    id: "plugin:\(pluginId)",
                    name: pluginId,
                    label: pluginId,
                    kind: "plugin",
                    repository: skill.provenance?.repositoryLabel,
                    repositoryUrl: skill.provenance?.repositoryUrl
                )
            }
            if let repoIdentity = skill.provenance?.repositoryId ?? skill.provenance?.repositoryUrl, !repoIdentity.isEmpty {
                let repoName = skill.provenance?.repositoryLabel ?? skill.provenance?.repositoryUrl ?? base.displayName
                return SkillSourceDTO(
                    id: repoIdentity,
                    name: repoName,
                    label: repoName,
                    kind: "external",
                    repository: skill.provenance?.repositoryLabel,
                    repositoryUrl: skill.provenance?.repositoryUrl
                )
            }
            return SkillSourceDTO(
                id: "local_custom",
                name: "本地自定义",
                label: "本地自定义",
                kind: "local_custom",
                repository: nil,
                repositoryUrl: nil
            )
        }

        // 2. 待确认外部 Skill 且未识别出仓库：按发现的 AI 工具 / 目录聚合，避免一 Skill 一卡片
        let hasKnownRepo = !(skill.provenance?.repositoryId ?? "").isEmpty ||
            !(skill.provenance?.repositoryUrl ?? "").isEmpty ||
            !(base.repositoryUrl ?? "").isEmpty
        if base.kind == "external" && !hasKnownRepo {
            if let discoveredHarness = primaryDiscoveredHarness(for: skill) {
                let label = KnownHarness.all.first(where: { $0.id == discoveredHarness })?.label ?? discoveredHarness
                return SkillSourceDTO(
                    id: "discovered_harness:\(discoveredHarness)",
                    name: label,
                    label: label,
                    kind: "discovered_harness",
                    repository: nil,
                    repositoryUrl: nil
                )
            }
            if let dirLabel = primaryDiscoveredDirectoryLabel(for: skill) {
                return SkillSourceDTO(
                    id: "discovered_dir:\(dirLabel)",
                    name: dirLabel,
                    label: dirLabel,
                    kind: "discovered_harness",
                    repository: nil,
                    repositoryUrl: nil
                )
            }
            return SkillSourceDTO(
                id: "discovered_unknown",
                name: "未识别来源",
                label: "未识别来源",
                kind: "discovered_harness",
                repository: nil,
                repositoryUrl: nil
            )
        }

        return base
    }

    private func primaryDiscoveredHarness(for skill: SkillItemDTO) -> String? {
        guard let bindings = skill.bindings, !bindings.isEmpty else { return nil }
        if let direct = bindings.first(where: { $0.availabilityState == "direct" || $0.isEnabled }) {
            return direct.harness
        }
        if let indirect = bindings.first(where: { $0.availabilityState == "indirect" }) {
            return indirect.harness
        }
        return nil
    }

    private func primaryDiscoveredDirectoryLabel(for skill: SkillItemDTO) -> String? {
        guard let rawPath = skill.physicalLocations?.first?.path, !rawPath.isEmpty else { return nil }
        let parent = (rawPath as NSString).deletingLastPathComponent
        guard !parent.isEmpty else { return nil }
        let home = Self.homeDirectoryPath
        if parent.hasPrefix(home) {
            return "~" + parent.dropFirst(home.count)
        }
        return parent
    }

    private func computeFilteredGroups() -> [SkillSourceGroupDTO] {
        let q = store.skillSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        let harnessFilter = store.skillHarnessFilter
        let statusFilter = store.skillStatusFilter
        let sortBy = store.skillSortBy

        return buildPresentationGroups().compactMap { group -> SkillSourceGroupDTO? in
            let groupLabelMatches = !q.isEmpty && group.label.lowercased().contains(q)
            var hits = group.skills.filter { skill in
                let matchesHarness = harnessFilter == "all" ||
                    (skill.bindings?.contains(where: { $0.harness == harnessFilter && ($0.isEnabled || $0.availabilityState == "direct" || $0.availabilityState == "indirect") }) ?? false)
                guard matchesHarness else { return false }

                if statusFilter != "all" {
                    let enabledCnt = skill.bindings?.reduce(0) { $0 + ($1.isEnabled ? 1 : 0) } ?? 0
                    switch statusFilter {
                    case "enabled": guard enabledCnt > 0 else { return false }
                    case "disabled": guard enabledCnt == 0 else { return false }
                    case "modified": guard skill.customizationState == "modified" else { return false }
                    default: break
                    }
                }

                if q.isEmpty || groupLabelMatches {
                    return true
                }
                return skill.name.lowercased().contains(q) ||
                    (skill.description?.lowercased().contains(q) ?? false)
            }
            if sortBy == "bindings" {
                hits.sort {
                    ($0.bindings?.reduce(0) { $0 + ($1.isEnabled ? 1 : 0) } ?? 0) >
                    ($1.bindings?.reduce(0) { $0 + ($1.isEnabled ? 1 : 0) } ?? 0)
                }
            } else {
                hits.sort { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
            }
            return hits.isEmpty ? nil : SkillSourceGroupDTO(source: group.source, skills: hits)
        }
    }

    private func computeFlatSkills(from groups: [SkillSourceGroupDTO]) -> [SkillItemDTO] {
        let all = groups.flatMap(\.skills)
        if store.skillSortBy == "bindings" {
            return all.sorted {
                ($0.bindings?.reduce(0) { $0 + ($1.isEnabled ? 1 : 0) } ?? 0) >
                ($1.bindings?.reduce(0) { $0 + ($1.isEnabled ? 1 : 0) } ?? 0)
            }
        }
        return all.sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
    }

    private func buildGroupedListEntries(from groups: [SkillSourceGroupDTO]) -> [GroupedSkillListEntry] {
        var entries: [GroupedSkillListEntry] = []
        entries.reserveCapacity(groups.reduce(groups.count) { $0 + $1.skills.count })
        for (groupIndex, group) in groups.enumerated() {
            let isCollapsed = collapsedGroupIDs.contains(group.id)
            entries.append(.groupHeader(group: group, isCollapsed: isCollapsed, isFirstGroup: groupIndex == 0))
            if !isCollapsed {
                let lastIndex = group.skills.count - 1
                for (skillIndex, skill) in group.skills.enumerated() {
                    entries.append(.skillRow(
                        groupID: group.id,
                        model: SkillRowDisplayModel(skill: skill),
                        skill: skill,
                        isFirstInGroup: skillIndex == 0,
                        isLastInGroup: skillIndex == lastIndex
                    ))
                }
            }
        }
        return entries
    }

    var body: some View {
        let groups = computeFilteredGroups()
        let totalSkillCount = groups.reduce(0) { $0 + $1.skills.count }
        let selectedSkillID = store.selectedSkillID
        let bulkSelectedIDs = store.bulkSelectedSkillIDs

        ZStack(alignment: .bottom) {
            VStack(spacing: 0) {
                nativeFilterBar(skillCount: totalSkillCount, groupCount: groups.count)
                Divider()
                Group {
                    if store.skillsLoading || ((store.isInitialLoading || store.isRefreshing) && groups.isEmpty) {
                        SkillsSkeletonView(viewMode: store.skillViewMode)
                    } else if groups.isEmpty {
                        ContentUnavailableView(
                            "暂无匹配的 Skill",
                            systemImage: "sparkles",
                            description: Text("切换上方「使用中 / 待确认」或调整筛选条件。")
                        )
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                    } else if store.skillGroupBySource && store.skillViewMode != "grid" {
                        let entries = buildGroupedListEntries(from: groups)
                        ScrollView {
                            LazyVStack(spacing: 0) {
                                ForEach(entries) { entry in
                                    switch entry {
                                    case .groupHeader(let group, let isCollapsed, let isFirstGroup):
                                        SkillGroupHeaderRow(
                                            group: group,
                                            isCollapsed: isCollapsed,
                                            onToggleCollapse: {
                                                withAnimation(.easeInOut(duration: 0.18)) {
                                                    if collapsedGroupIDs.contains(group.id) {
                                                        collapsedGroupIDs.remove(group.id)
                                                    } else {
                                                        collapsedGroupIDs.insert(group.id)
                                                    }
                                                }
                                            }
                                        )
                                        .padding(.top, isFirstGroup ? 0 : 14)

                                    case .skillRow(_, let model, let skill, let isFirstInGroup, let isLastInGroup):
                                        GroupedSkillRowContainer(
                                            isFirstInGroup: isFirstInGroup,
                                            isLastInGroup: isLastInGroup
                                        ) {
                                            SkillCardRowView(
                                                model: model,
                                                selected: selectedSkillID == model.id,
                                                checked: bulkSelectedIDs.contains(model.id),
                                                onToggleCheck: { store.toggleBulkSelection(model.id) },
                                                onSelect: { store.selectedSkillID = model.id },
                                                onOpenDetail: { store.openSkillDetail(id: model.id) },
                                                onDelete: { Task { await store.requestSkillDelete(skill: skill) } }
                                            )
                                            .equatable()
                                        }
                                    }
                                }
                            }
                            .padding(20)
                            .padding(.bottom, bulkSelectedIDs.isEmpty ? 0 : 72)
                        }
                    } else if store.skillGroupBySource {
                        ScrollView {
                            LazyVStack(spacing: 14) {
                                ForEach(groups) { group in
                                    SkillSourceGroupCard(
                                        group: group,
                                        viewMode: store.skillViewMode,
                                        isCollapsed: collapsedGroupIDs.contains(group.id),
                                        selectedSkillID: selectedSkillID,
                                        checkedIDs: bulkSelectedIDs,
                                        onToggleCollapse: {
                                            withAnimation(.easeInOut(duration: 0.18)) {
                                                if collapsedGroupIDs.contains(group.id) {
                                                    collapsedGroupIDs.remove(group.id)
                                                } else {
                                                    collapsedGroupIDs.insert(group.id)
                                                }
                                            }
                                        },
                                        onToggleCheck: { skill in store.toggleBulkSelection(skill.id) },
                                        onSelectSkill: { skill in store.selectedSkillID = skill.id },
                                        onOpenDetail: { skill in store.openSkillDetail(id: skill.id) },
                                        onDeleteSkill: { skill in Task { await store.requestSkillDelete(skill: skill) } }
                                    )
                                }
                            }
                            .padding(20)
                            .padding(.bottom, bulkSelectedIDs.isEmpty ? 0 : 72)
                        }
                    } else if store.skillViewMode == "grid" {
                        let flat = computeFlatSkills(from: groups)
                        ScrollView {
                            LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 14)], spacing: 14) {
                                ForEach(flat) { skill in
                                    SkillGridCardView(
                                        skill: skill,
                                        selected: selectedSkillID == skill.id,
                                        checked: bulkSelectedIDs.contains(skill.id),
                                        onToggleCheck: { store.toggleBulkSelection(skill.id) },
                                        onSelect: { store.selectedSkillID = skill.id },
                                        onOpenDetail: { store.openSkillDetail(id: skill.id) },
                                        onDelete: { Task { await store.requestSkillDelete(skill: skill) } }
                                    )
                                }
                            }
                            .padding(20)
                            .padding(.bottom, bulkSelectedIDs.isEmpty ? 0 : 72)
                        }
                    } else {
                        let flat = computeFlatSkills(from: groups)
                        ScrollView {
                            LazyVStack(spacing: 8) {
                                ForEach(flat) { skill in
                                    let model = SkillRowDisplayModel(skill: skill)
                                    SkillCardRowView(
                                        model: model,
                                        selected: selectedSkillID == model.id,
                                        checked: bulkSelectedIDs.contains(model.id),
                                        onToggleCheck: { store.toggleBulkSelection(model.id) },
                                        onSelect: { store.selectedSkillID = model.id },
                                        onOpenDetail: { store.openSkillDetail(id: model.id) },
                                        onDelete: { Task { await store.requestSkillDelete(skill: skill) } }
                                    )
                                    .equatable()
                                    .background(Color.secondary.opacity(0.08), in: RoundedRectangle(cornerRadius: 12))
                                    .overlay(
                                        RoundedRectangle(cornerRadius: 12)
                                            .stroke(Color.primary.opacity(selectedSkillID == model.id ? 0.18 : 0.08), lineWidth: 1)
                                    )
                                }
                            }
                            .padding(20)
                            .padding(.bottom, bulkSelectedIDs.isEmpty ? 0 : 72)
                        }
                    }
                }
            }

            if !bulkSelectedIDs.isEmpty {
                SkillBulkDock(store: store)
                    .padding(.bottom, 18)
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.easeOut(duration: 0.18), value: bulkSelectedIDs.isEmpty)
    }

    private func nativeFilterBar(skillCount: Int, groupCount: Int) -> some View {
        HStack(spacing: 10) {
            Picker("状态", selection: $store.skillStatusFilter) {
                Text("全部状态").tag("all")
                Text("已启用").tag("enabled")
                Text("未启用").tag("disabled")
                Text("有本地修改").tag("modified")
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Picker("Harness", selection: $store.skillHarnessFilter) {
                Text("全部 Harness").tag("all")
                ForEach(KnownHarness.all) { h in
                    Text(h.label).tag(h.id)
                }
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Picker("排序", selection: $store.skillSortBy) {
                Text("按名称").tag("name")
                Text("按已启用数").tag("bindings")
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Spacer()

            Text("\(skillCount) 个 Skill · \(groupCount) 来源")
                .font(SKFont.secondary)
                .foregroundStyle(.secondary)
                .lineLimit(1)

            Picker("分组", selection: $store.skillGroupBySource) {
                Text("不分组").tag(false)
                Text("按来源").tag(true)
            }
            .labelsHidden()
            .pickerStyle(.segmented)
            .fixedSize()
            .pointingHand()

            Picker("视图", selection: $store.skillViewMode) {
                Image(systemName: "list.bullet").tag("list")
                Image(systemName: "square.grid.2x2").tag("grid")
            }
            .labelsHidden()
            .pickerStyle(.segmented)
            .fixedSize()
            .pointingHand()
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 10)
    }
}

private struct SkillGroupHeaderRow: View {
    let group: SkillSourceGroupDTO
    let isCollapsed: Bool
    let onToggleCollapse: () -> Void

    private var sourceKindText: String {
        switch group.source.kind {
        case "custom_group": return "自定义分组"
        case "local_custom": return "本地自定义"
        case "discovered_harness": return "外部发现"
        case "external", "github", "marketplace": return "外部来源"
        case "plugin": return "Plugin 来源"
        default: return "本地来源"
        }
    }

    private var sourceKindColor: Color {
        switch group.source.kind {
        case "custom_group": return .indigo
        case "local_custom": return .teal
        case "discovered_harness": return .orange
        case "external", "github", "marketplace": return .orange
        case "plugin": return .purple
        default: return .secondary
        }
    }

    var body: some View {
        let shape = UnevenRoundedRectangle(
            topLeadingRadius: 14,
            bottomLeadingRadius: isCollapsed ? 14 : 0,
            bottomTrailingRadius: isCollapsed ? 14 : 0,
            topTrailingRadius: 14
        )
        VStack(spacing: 0) {
            Button(action: onToggleCollapse) {
                HStack(spacing: 10) {
                    SourceAvatarView(kind: group.source.kind, repositoryUrl: group.source.repositoryUrl, size: 32)

                    Text(group.label)
                        .font(SKFont.cardTitle)
                        .foregroundStyle(.primary)

                    StatusTag(text: sourceKindText, color: sourceKindColor)

                    Text("\(group.skills.count) 个 Skill")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                        .padding(.horizontal, 8)
                        .padding(.vertical, 2)
                        .background(Color.secondary.opacity(0.14), in: Capsule())

                    Spacer()

                    Image(systemName: isCollapsed ? "chevron.down" : "chevron.up")
                        .font(.system(size: 12, weight: .semibold))
                        .foregroundStyle(.secondary)
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 12)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)

            if !isCollapsed {
                Divider()
            }
        }
        .background(Color.secondary.opacity(0.08), in: shape)
        .background(Color.primary.opacity(0.045), in: shape)
        .overlay(
            shape.stroke(Color.secondary.opacity(0.18), lineWidth: 1)
        )
    }
}

private struct GroupedSkillRowContainer<Content: View>: View {
    let isFirstInGroup: Bool
    let isLastInGroup: Bool
    @ViewBuilder let content: () -> Content

    var body: some View {
        let bottomRadius: CGFloat = isLastInGroup ? 14 : 0
        let shape = UnevenRoundedRectangle(
            topLeadingRadius: 0,
            bottomLeadingRadius: bottomRadius,
            bottomTrailingRadius: bottomRadius,
            topTrailingRadius: 0
        )
        content()
            .padding(.horizontal, 8)
            .padding(.top, isFirstInGroup ? 8 : 3)
            .padding(.bottom, isLastInGroup ? 8 : 3)
            .background(Color.black.opacity(0.14), in: shape)
            .overlay(alignment: .leading) {
                Rectangle()
                    .fill(Color.secondary.opacity(0.18))
                    .frame(width: 1)
                    .padding(.bottom, isLastInGroup ? 14 : 0)
            }
            .overlay(alignment: .trailing) {
                Rectangle()
                    .fill(Color.secondary.opacity(0.18))
                    .frame(width: 1)
                    .padding(.bottom, isLastInGroup ? 14 : 0)
            }
            .overlay {
                if isLastInGroup {
                    BottomRoundedBorderShape(radius: 14)
                        .stroke(Color.secondary.opacity(0.18), lineWidth: 1)
                }
            }
    }
}

private struct BottomRoundedBorderShape: Shape {
    let radius: CGFloat

    func path(in rect: CGRect) -> Path {
        var path = Path()
        let r = min(radius, rect.width * 0.5, rect.height)
        path.move(to: CGPoint(x: rect.minX + 0.5, y: rect.maxY - r))
        path.addArc(
            center: CGPoint(x: rect.minX + r, y: rect.maxY - r),
            radius: r - 0.5,
            startAngle: .degrees(180),
            endAngle: .degrees(90),
            clockwise: true
        )
        path.addLine(to: CGPoint(x: rect.maxX - r, y: rect.maxY - 0.5))
        path.addArc(
            center: CGPoint(x: rect.maxX - r, y: rect.maxY - r),
            radius: r - 0.5,
            startAngle: .degrees(90),
            endAngle: .degrees(0),
            clockwise: true
        )
        return path
    }
}

private struct SkillSourceGroupCard: View {
    let group: SkillSourceGroupDTO
    let viewMode: String
    let isCollapsed: Bool
    let selectedSkillID: String?
    let checkedIDs: Set<String>
    let onToggleCollapse: () -> Void
    let onToggleCheck: (SkillItemDTO) -> Void
    let onSelectSkill: (SkillItemDTO) -> Void
    let onOpenDetail: (SkillItemDTO) -> Void
    let onDeleteSkill: (SkillItemDTO) -> Void

    var body: some View {
        VStack(spacing: 0) {
            SkillGroupHeaderRow(
                group: group,
                isCollapsed: isCollapsed,
                onToggleCollapse: onToggleCollapse
            )

            if !isCollapsed {
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 12)], spacing: 12) {
                    ForEach(group.skills) { skill in
                        SkillGridCardView(
                            skill: skill,
                            selected: selectedSkillID == skill.id,
                            checked: checkedIDs.contains(skill.id),
                            onToggleCheck: { onToggleCheck(skill) },
                            onSelect: { onSelectSkill(skill) },
                            onOpenDetail: { onOpenDetail(skill) },
                            onDelete: { onDeleteSkill(skill) }
                        )
                    }
                }
                .padding(12)
                .background(
                    Color.black.opacity(0.14),
                    in: UnevenRoundedRectangle(
                        topLeadingRadius: 0,
                        bottomLeadingRadius: 14,
                        bottomTrailingRadius: 14,
                        topTrailingRadius: 0
                    )
                )
                .overlay(
                    UnevenRoundedRectangle(
                        topLeadingRadius: 0,
                        bottomLeadingRadius: 14,
                        bottomTrailingRadius: 14,
                        topTrailingRadius: 0
                    )
                    .stroke(Color.secondary.opacity(0.18), lineWidth: 1)
                )
            }
        }
    }
}

private struct SkillCardRowView: View, Equatable {
    let model: SkillRowDisplayModel
    let selected: Bool
    let checked: Bool
    let onToggleCheck: () -> Void
    let onSelect: () -> Void
    let onOpenDetail: () -> Void
    let onDelete: () -> Void

    nonisolated static func == (lhs: SkillCardRowView, rhs: SkillCardRowView) -> Bool {
        lhs.model == rhs.model &&
        lhs.selected == rhs.selected &&
        lhs.checked == rhs.checked
    }

    var body: some View {
        HStack(spacing: 12) {
            Button(action: onToggleCheck) {
                Image(systemName: checked ? "checkmark.square.fill" : "square")
                    .font(.system(size: 16, weight: .medium))
                    .foregroundStyle(checked ? Color.green : Color.secondary.opacity(0.6))
                    .frame(width: 22, height: 22)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)

            VStack(alignment: .leading, spacing: 5) {
                HStack(spacing: 8) {
                    Text(model.name)
                        .font(SKFont.rowTitle)
                        .foregroundStyle(.primary)
                        .lineLimit(1)
                    if let ver = model.version {
                        Text("v\(ver)")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    }
                    StatusTag(text: model.state.label, color: model.state.color)
                    if let repoLabel = model.customGroupRepoLabel {
                        StatusTag(text: repoLabel, color: .secondary)
                    }
                    if model.isModified {
                        StatusTag(text: "有本地修改", color: .orange)
                    }
                }
                if let desc = model.description {
                    Text(desc)
                        .font(SKFont.body)
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }
            }
            Spacer(minLength: 12)
            HStack(spacing: 7) {
                ForEach(0..<KnownHarness.all.count, id: \.self) { idx in
                    let h = KnownHarness.all[idx]
                    let isOn = (model.enabledHarnessMask & (1 << UInt8(idx))) != 0
                    HarnessLogoView(harnessID: h.id, label: h.label, isEnabled: isOn, size: 20, showTooltip: false)
                }
            }
            Text("\(model.enabledCount)/6")
                .font(SKFont.mono.bold())
                .foregroundStyle(model.enabledCount > 0 ? Color.green : Color.secondary)
                .frame(width: 32, alignment: .trailing)

            Button(action: onOpenDetail) {
                Text("详情")
                    .font(SKFont.secondary.weight(.medium))
                    .foregroundStyle(.primary)
                    .padding(.horizontal, 10)
                    .padding(.vertical, 5)
                    .background(Color.primary.opacity(0.08), in: RoundedRectangle(cornerRadius: 6))
                    .overlay(
                        RoundedRectangle(cornerRadius: 6)
                            .stroke(Color.primary.opacity(0.12), lineWidth: 0.75)
                    )
            }
            .buttonStyle(.plain)

            if model.canDelete {
                Button(action: onDelete) {
                    Image(systemName: "trash")
                        .font(.system(size: 12.5, weight: .medium))
                        .foregroundStyle(.red)
                        .frame(width: 28, height: 26)
                        .background(Color.red.opacity(0.12), in: RoundedRectangle(cornerRadius: 6))
                        .overlay(
                            RoundedRectangle(cornerRadius: 6)
                                .stroke(Color.red.opacity(0.24), lineWidth: 0.75)
                        )
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 11)
        .background(
            selected
                ? AnyShapeStyle(Color.primary.opacity(0.065))
                : AnyShapeStyle(Color.clear),
            in: RoundedRectangle(cornerRadius: 10)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 10)
                .stroke(selected ? Color.primary.opacity(0.11) : Color.clear, lineWidth: 1)
        )
        .contentShape(Rectangle())
        .onTapGesture(perform: onSelect)
    }
}

private struct SkillRowView: View {
    let skill: SkillItemDTO
    let onOpenDetail: () -> Void

    var body: some View {
        HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 5) {
                HStack(spacing: 8) {
                    Text(skill.name)
                        .font(SKFont.rowTitle)
                    if let ver = skill.version, !ver.isEmpty {
                        Text("v\(ver)")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                    }
                    StatusTag(text: stateLabel, color: stateColor)
                    if let customGroup = skill.customGroup, !customGroup.isEmpty,
                       let repoLabel = skill.provenance?.repositoryLabel, !repoLabel.isEmpty {
                        StatusTag(text: repoLabel, color: .secondary)
                    }
                    if skill.customizationState == "modified" {
                        StatusTag(text: "有本地修改", color: .orange)
                    }
                }
                if let desc = skill.description, !desc.isEmpty {
                    Text(desc)
                        .font(SKFont.body)
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }
            }
            Spacer()
            Text("\(skill.bindings?.filter(\.isEnabled).count ?? 0)/6 已启用")
                .font(SKFont.secondary)
                .foregroundStyle(.secondary)
            Button("完整详情", action: onOpenDetail)
                .buttonStyle(.bordered)
                .controlSize(.regular)
        }
        .padding(.vertical, 6)
        .contentShape(Rectangle())
        .pointingHand()
    }

    private var stateLabel: String {
        switch skill.managementState {
        case "managed": return "已接管"
        case "candidate": return "待确认接管"
        case "plugin_component": return "来自 Plugin"
        default: return skill.managementState ?? "未知"
        }
    }

    private var stateColor: Color {
        switch skill.managementState {
        case "managed": return .green
        case "candidate": return .orange
        case "plugin_component": return .purple
        default: return .secondary
        }
    }
}

struct SkillBulkDock: View {
    @Bindable var store: AppStore
    @State private var confirmBulkDelete = false

    var body: some View {
        HStack(spacing: 10) {
            Text("已选择 \(store.bulkSelectedSkillIDs.count) 个")
                .font(SKFont.body.weight(.semibold))
                .foregroundStyle(.primary)
                .padding(.horizontal, 4)

            if store.skillFilter == "review" {
                Button("全部接管") {
                    Task { await store.bulkAdoptSelected() }
                }
                .buttonStyle(.borderedProminent)
                .tint(.green)
                .disabled(store.isBulkOperating)
            } else {
                Button("全部启用") {
                    Task { await store.bulkSetBindingSelected(enable: true) }
                }
                .buttonStyle(.borderedProminent)
                .tint(.green)
                .disabled(store.isBulkOperating)

                Button("全部停用") {
                    Task { await store.bulkSetBindingSelected(enable: false) }
                }
                .buttonStyle(.bordered)
                .disabled(store.isBulkOperating)
            }

            Button(role: .destructive) {
                confirmBulkDelete = true
            } label: {
                Image(systemName: "trash")
            }
            .buttonStyle(.bordered)
            .tint(.red)
            .disabled(store.isBulkOperating)
            .help("删除所选 Skill")

            Button {
                store.bulkSelectedSkillIDs.removeAll()
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: 12, weight: .semibold))
            }
            .buttonStyle(.bordered)
            .help("清空选择")
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 9)
        .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 14))
        .overlay(
            RoundedRectangle(cornerRadius: 14)
                .stroke(Color.primary.opacity(0.14), lineWidth: 1)
        )
        .shadow(color: .black.opacity(0.28), radius: 18, y: 8)
        .alert("确认批量删除 \(store.bulkSelectedSkillIDs.count) 个 Skill？", isPresented: $confirmBulkDelete) {
            Button("直接删除（不备份）", role: .destructive) {
                Task { await store.bulkDeleteSelected(skipBackup: true) }
            }
            Button("备份并删除") {
                Task { await store.bulkDeleteSelected(skipBackup: false) }
            }
            Button("取消", role: .cancel) {}
        } message: {
            Text("将删除所选 Skill 及其相关绑定/外部发现目录。如不需要留存副本，可直接删除以节省磁盘空间。")
        }
    }
}

struct SkillGridCardView: View {
    let skill: SkillItemDTO
    let selected: Bool
    let checked: Bool
    let onToggleCheck: () -> Void
    let onSelect: () -> Void
    let onOpenDetail: () -> Void
    let onDelete: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                Button(action: onToggleCheck) {
                    Image(systemName: checked ? "checkmark.square.fill" : "square")
                        .font(.system(size: 15, weight: .medium))
                        .foregroundStyle(checked ? Color.green : Color.secondary.opacity(0.6))
                }
                .buttonStyle(.plain)
                Text(skill.name).font(SKFont.cardTitle).lineLimit(1)
                Spacer()
                StatusTag(
                    text: skill.managementState == "managed" ? "已接管" : (skill.managementState == "candidate" ? "待确认" : "Plugin"),
                    color: skill.managementState == "managed" ? .green : (skill.managementState == "candidate" ? .orange : .purple)
                )
            }
            Text(skill.description ?? "暂无简介")
                .font(SKFont.body)
                .foregroundStyle(.secondary)
                .lineLimit(3)
            Spacer(minLength: 2)
            HStack {
                Text("\(skill.bindings?.filter(\.isEnabled).count ?? 0)/6 已启用")
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
                Spacer()
                Button("详情", action: onOpenDetail)
                    .buttonStyle(.bordered)
                    .controlSize(.regular)
                if skill.managementState == "managed" || skill.managementState == "candidate" {
                    Button(role: .destructive, action: onDelete) {
                        Image(systemName: "trash")
                    }
                    .buttonStyle(.bordered)
                    .tint(.red)
                    .controlSize(.regular)
                    .help("删除 Skill")
                }
            }
        }
        .padding(16)
        .background((selected ? Color.primary.opacity(0.08) : Color.secondary.opacity(0.10)), in: RoundedRectangle(cornerRadius: 12))
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(Color.primary.opacity(selected ? 0.22 : 0.08), lineWidth: 1)
        )
        .contentShape(Rectangle())
        .pointingHand()
        .onTapGesture(perform: onSelect)
    }
}

struct SkillDetailSheet: View {
    @Bindable var store: AppStore
    var parentWindowSize: CGSize = CGSize(width: 1280, height: 800)
    @State private var isEditing = false
    @State private var isReadingFullscreen = false
    @State private var docViewMode: String = "preview" // preview | source
    @State private var draftRaw = ""
    @State private var repoInput = ""
    @State private var customGroupInput = ""
    @State private var lastHydratedSkillID: String?

    private var skill: SkillItemDTO? { store.selectedSkill }

    private var sheetWidth: CGFloat {
        let margin: CGFloat = isReadingFullscreen ? 64 : 120
        let cap: CGFloat = isReadingFullscreen ? 1360 : 1120
        return min(cap, max(760, parentWindowSize.width - margin))
    }

    private var sheetHeight: CGFloat {
        // Reserve equal top & bottom inset (~52pt each) so the sheet never overflows the parent window.
        let verticalMargin: CGFloat = isReadingFullscreen ? 72 : 112
        return max(480, parentWindowSize.height - verticalMargin)
    }

    var body: some View {
        if let skill {
            VStack(spacing: 0) {
                DetailBreadcrumbBar(sectionTitle: "Skills", itemTitle: skill.name) {
                    store.skillDetailSheetPresented = false
                }
                Divider()
                header(for: skill)
                Divider()
                if isReadingFullscreen {
                    documentPanel(for: skill)
                        .padding(22)
                        .frame(maxHeight: .infinity)
                } else {
                    ScrollView {
                        VStack(alignment: .leading, spacing: 20) {
                            HStack(alignment: .top, spacing: 20) {
                                documentPanel(for: skill)
                                    .frame(maxWidth: .infinity)
                                harnessPanel(for: skill)
                                    .frame(width: 340)
                            }
                            Divider()
                            sourceAttributionPanel(for: skill)
                            Divider()
                            locationsPanel(for: skill)
                        }
                        .padding(22)
                    }
                    .frame(maxHeight: .infinity)
                    .onAppear { hydrateSourceInputs(for: skill) }
                    .onChange(of: skill.id) { _, _ in hydrateSourceInputs(for: skill) }
                    .onChange(of: skill.customGroup) { _, newVal in customGroupInput = newVal ?? "" }
                    .onChange(of: skill.provenance?.repositoryUrl) { _, newVal in
                        if let newVal, !newVal.isEmpty { repoInput = newVal }
                    }
                }
                if !isReadingFullscreen {
                    Divider()
                    footer(for: skill)
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            ProgressView("加载 Skill 详情…")
                .font(SKFont.body)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }

    private func normalizedDescription(_ raw: String) -> String {
        raw
            .replacingOccurrences(of: "\r\n", with: "\n")
            .split(separator: "\n", omittingEmptySubsequences: false)
            .map { $0.trimmingCharacters(in: .whitespaces) }
            .filter { !$0.isEmpty }
            .joined(separator: " ")
    }

    private func header(for skill: SkillItemDTO) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 10) {
                Text(skill.name)
                    .font(.system(size: 22, weight: .bold))
                if let ver = skill.version, !ver.isEmpty {
                    Text("v\(ver)")
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                }
                StatusTag(
                    text: skill.managementState == "managed" ? "已接管" : (skill.managementState == "candidate" ? "待确认接管" : "来自 Plugin"),
                    color: skill.managementState == "managed" ? .green : .orange
                )
                Spacer()
            }
            if !isReadingFullscreen {
                let hasRepo = (skill.repositoryUrl ?? skill.provenance?.repositoryUrl) != nil
                let hasSrc = skill.provenance?.sourceUrl != nil
                if hasRepo || hasSrc {
                    HStack(spacing: 10) {
                        if let repoURL = skill.repositoryUrl ?? skill.provenance?.repositoryUrl, let url = URL(string: repoURL) {
                            Link(destination: url) {
                                Label(skill.repositoryLabel ?? skill.provenance?.repositoryLabel ?? repoURL, systemImage: "arrow.up.right.square")
                                    .font(SKFont.secondary)
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.regular)
                        }
                        if let srcURL = skill.provenance?.sourceUrl, let url = URL(string: srcURL) {
                            Link(destination: url) {
                                Label("查看 Skill 源码", systemImage: "doc.text.magnifyingglass")
                                    .font(SKFont.secondary)
                            }
                            .buttonStyle(.bordered)
                            .controlSize(.regular)
                        }
                    }
                }
                if let desc = skill.description, !desc.isEmpty {
                    VStack(alignment: .leading, spacing: 6) {
                        Text("简介")
                            .font(.system(size: 12, weight: .semibold))
                            .foregroundStyle(.secondary)
                        Text(normalizedDescription(desc))
                            .font(.system(size: 13.5))
                            .foregroundStyle(.primary.opacity(0.84))
                            .lineSpacing(4)
                            .lineLimit(4)
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 11)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.primary.opacity(0.035), in: RoundedRectangle(cornerRadius: 10))
                    .overlay(
                        RoundedRectangle(cornerRadius: 10)
                            .stroke(Color.primary.opacity(0.08), lineWidth: 1)
                    )
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 24)
        .padding(.vertical, 16)
    }

    private func documentPanel(for skill: SkillItemDTO) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("SKILL.md")
                    .font(.system(size: 13.5, weight: .bold, design: .monospaced))
                    .foregroundStyle(.secondary)
                Spacer()
                if !isEditing {
                    Picker("展示模式", selection: $docViewMode) {
                        Text("预览").tag("preview")
                        Text("源码").tag("source")
                    }
                    .pickerStyle(.segmented)
                    .labelsHidden()
                    .controlSize(.small)
                    .frame(width: 112)
                    .pointingHand()
                }
                if skill.managementState == "managed" {
                    if isEditing {
                        Button("取消") { isEditing = false }
                            .controlSize(.regular)
                        Button("生成保存 Plan") {
                            isEditing = false
                            Task { await store.requestSkillEdit(skill: skill, raw: draftRaw) }
                        }
                        .buttonStyle(.borderedProminent)
                        .controlSize(.regular)
                    } else {
                        Button {
                            draftRaw = skill.document?.raw ?? ""
                            isEditing = true
                        } label: {
                            Label("编辑", systemImage: "pencil")
                        }
                        .controlSize(.regular)
                        .disabled(store.skillDetailLoading)
                    }
                }
                Button {
                    isReadingFullscreen.toggle()
                } label: {
                    Label(isReadingFullscreen ? "退出全屏" : "全屏阅读", systemImage: isReadingFullscreen ? "arrow.down.right.and.arrow.up.left" : "arrow.up.left.and.arrow.down.right")
                }
                .controlSize(.regular)
            }

            if isEditing {
                TextEditor(text: $draftRaw)
                    .font(.system(size: 13.5, design: .monospaced))
                    .lineSpacing(4)
                    .padding(10)
                    .frame(height: isReadingFullscreen ? nil : 360)
                    .frame(maxHeight: isReadingFullscreen ? .infinity : 360)
                    .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 10))
            } else if store.skillDetailLoading {
                SkillDocumentSkeletonView()
                    .frame(height: isReadingFullscreen ? nil : 360)
                    .frame(maxHeight: isReadingFullscreen ? .infinity : 360)
                    .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 10))
            } else if docViewMode == "preview" {
                ScrollView {
                    SkillMarkdownPreviewView(
                        text: skill.document?.raw ?? "（尚未加载 SKILL.md 正文，请刷新或重新扫描）"
                    )
                    .padding(16)
                }
                .frame(height: isReadingFullscreen ? nil : 360)
                .frame(maxHeight: isReadingFullscreen ? .infinity : 360)
                .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 10))
                .clipShape(RoundedRectangle(cornerRadius: 10))
            } else {
                SkillDocumentTextView(
                    text: skill.document?.raw ?? "（尚未加载 SKILL.md 正文，请刷新或重新扫描）"
                )
                .frame(height: isReadingFullscreen ? nil : 360)
                .frame(maxHeight: isReadingFullscreen ? .infinity : 360)
                .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 10))
                .clipShape(RoundedRectangle(cornerRadius: 10))
            }
        }
    }

    private func harnessPanel(for skill: SkillItemDTO) -> some View {
        let enabledCount = skill.bindings?.filter(\.isEnabled).count ?? 0
        return VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("Harness")
                    .font(SKFont.cardTitle)
                Spacer()
                Text("\(enabledCount)/6 已启用")
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
            }
            VStack(spacing: 0) {
                ForEach(KnownHarness.all) { h in
                    let isEnabled = skill.bindings?.contains(where: { $0.harness == h.id && $0.isEnabled }) ?? false
                    let installed = store.isClientInstalled(h.id)
                    HStack(spacing: 10) {
                        HarnessLogoView(harnessID: h.id, label: h.label, isEnabled: isEnabled || installed, size: 22)
                        Text(h.label)
                            .font(SKFont.rowTitle)
                        Circle()
                            .fill(isEnabled ? Color.green : (installed ? Color.orange : Color.gray.opacity(0.45)))
                            .frame(width: 7, height: 7)
                        Spacer()
                        if installed || isEnabled {
                            Button(isEnabled ? "停用" : "启用") {
                                Task { await store.requestSkillBinding(skill: skill, harness: h.id, enable: !isEnabled) }
                            }
                            .buttonStyle(.bordered)
                            .tint(isEnabled ? .red : .accentColor)
                            .controlSize(.regular)
                        } else {
                            Text("未检测")
                                .font(SKFont.secondary)
                                .foregroundStyle(.tertiary)
                        }
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 11)
                    if h.id != KnownHarness.all.last?.id {
                        Divider()
                    }
                }
            }
            .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 12))
        }
    }

    private func locationsPanel(for skill: SkillItemDTO) -> some View {
        let managedDir = skill.document?.path?.replacingOccurrences(of: "/SKILL.md", with: "")
        let discovered = (skill.physicalLocations ?? []).filter { $0.path != managedDir }
        return VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("位置")
                    .font(SKFont.cardTitle)
                Spacer()
                Text("\(managedDir == nil ? 0 : 1) 个管理位置 · \(discovered.count) 个发现位置")
                    .font(SKFont.mono)
                    .foregroundStyle(.secondary)
            }
            VStack(spacing: 8) {
                if let managedDir {
                    LocationRow(
                        label: "管理位置",
                        path: managedDir,
                        onCopy: { copyToPasteboard(managedDir) },
                        onRevealInFinder: { revealInFinder(managedDir) }
                    )
                }
                ForEach(discovered) { loc in
                    LocationRow(
                        label: "发现位置",
                        path: loc.path,
                        onCopy: { copyToPasteboard(loc.path) },
                        onRevealInFinder: { revealInFinder(loc.path) }
                    )
                }
            }
        }
    }

    private func footer(for skill: SkillItemDTO) -> some View {
        HStack(spacing: 12) {
            if skill.managementState == "managed" {
                VStack(alignment: .leading, spacing: 3) {
                    Text(skill.upstreamState == "tracked" ? "正在跟踪上游" : "已脱离上游")
                        .font(SKFont.rowTitle)
                    Text(skill.customizationState == "modified" ? "有本地修改" : "没有本地修改")
                        .font(SKFont.secondary)
                        .foregroundStyle(.secondary)
                }
                if skill.upstreamState == "tracked" {
                    if skill.customizationState == "modified" {
                        Button("恢复上游版本", role: .destructive) {
                            Task { await store.requestSkillUpdate(skill: skill, strategy: "restore_upstream") }
                        }
                        .controlSize(.large)
                    }
                    Button("检查更新") {
                        Task { await store.requestSkillUpdate(skill: skill, strategy: "merge") }
                    }
                    .controlSize(.large)
                    Button("脱离上游") {
                        Task { await store.requestSkillUpdate(skill: skill, strategy: "keep_local_detach") }
                    }
                    .controlSize(.large)
                } else if skill.repositoryUrl != nil || skill.provenance?.repositoryUrl != nil {
                    Button("重新连接上游", role: .destructive) {
                        Task { await store.requestSkillUpdate(skill: skill, strategy: "reconnect_upstream") }
                    }
                    .controlSize(.large)
                }
            }
            Spacer()
            if skill.managementState == "candidate" {
                Button("删除 Skill", role: .destructive) {
                    Task { await store.requestSkillDelete(skill: skill) }
                }
                .buttonStyle(.bordered)
                .tint(.red)
                .controlSize(.large)

                Button("接管到共享库") {
                    Task { await store.requestSkillAdopt(skill: skill) }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.large)
            } else if skill.managementState == "plugin_component" {
                Button("复制为独立 Skill") {
                    Task { await store.requestSkillCopy(skill: skill) }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.large)
            } else if skill.managementState == "managed" {
                Button("删除 Skill", role: .destructive) {
                    Task { await store.requestSkillDelete(skill: skill) }
                }
                .buttonStyle(.bordered)
                .tint(.red)
                .controlSize(.large)
            }
        }
        .padding(.horizontal, 24)
        .padding(.vertical, 14)
    }

    private func hydrateSourceInputs(for skill: SkillItemDTO) {
        if lastHydratedSkillID != skill.id {
            lastHydratedSkillID = skill.id
            repoInput = skill.provenance?.repositoryUrl ?? skill.repositoryUrl ?? ""
            customGroupInput = skill.customGroup ?? ""
        }
    }

    private func githubSearchURL(for skill: SkillItemDTO) -> URL? {
        let baseText: String = {
            if let desc = skill.description?.trimmingCharacters(in: .whitespacesAndNewlines), !desc.isEmpty {
                let words = desc
                    .replacingOccurrences(of: "\"", with: " ")
                    .split(whereSeparator: { $0.isWhitespace })
                    .prefix(8)
                    .joined(separator: " ")
                if !words.isEmpty { return "\"\(words)\" filename:SKILL.md" }
            }
            return "\"\(skill.name)\" filename:SKILL.md"
        }()
        var components = URLComponents(string: "https://github.com/search")
        components?.queryItems = [
            URLQueryItem(name: "q", value: baseText),
            URLQueryItem(name: "type", value: "code")
        ]
        return components?.url
    }

    @ViewBuilder
    private func sourceAttributionPanel(for skill: SkillItemDTO) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("来源与归属")
                    .font(SKFont.cardTitle)
                Spacer()
                if let searchURL = githubSearchURL(for: skill) {
                    Link(destination: searchURL) {
                        Label("去 GitHub 搜索同款", systemImage: "magnifyingglass")
                            .font(SKFont.secondary)
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                }
            }

            if skill.managementState != "managed" {
                Text("接管到共享库后，即可为该 Skill 关联 GitHub 仓库（支持后续检查上游更新）或归入自定义分组。")
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
            } else {
                VStack(alignment: .leading, spacing: 14) {
                    // 1. 自定义分组
                    VStack(alignment: .leading, spacing: 8) {
                        HStack {
                            Text("自定义分组")
                                .font(SKFont.secondary.bold())
                                .foregroundStyle(.secondary)
                            Text("设置后在「按来源」视图中优先按此分组展示")
                                .font(SKFont.badge)
                                .foregroundStyle(.tertiary)
                        }
                        HStack(spacing: 8) {
                            TextField("输入分组名，例如：uking 套件 / 个人工作流", text: $customGroupInput)
                                .textFieldStyle(.roundedBorder)
                                .disabled(store.isUpdatingSkillSource)
                            Button("保存分组") {
                                let trimmed = customGroupInput.trimmingCharacters(in: .whitespacesAndNewlines)
                                Task {
                                    await store.updateSkillSource(
                                        skillId: skill.id,
                                        mode: "group_only",
                                        customGroup: trimmed,
                                        successMessage: trimmed.isEmpty ? "已清除自定义分组" : "已归入分组「\(trimmed)」"
                                    )
                                }
                            }
                            .buttonStyle(.borderedProminent)
                            .controlSize(.regular)
                            .disabled(store.isUpdatingSkillSource || customGroupInput.trimmingCharacters(in: .whitespacesAndNewlines) == (skill.customGroup ?? ""))

                            if let currentGroup = skill.customGroup, !currentGroup.isEmpty {
                                Button("清除") {
                                    customGroupInput = ""
                                    Task {
                                        await store.updateSkillSource(
                                            skillId: skill.id,
                                            mode: "group_only",
                                            customGroup: "",
                                            successMessage: "已清除自定义分组"
                                        )
                                    }
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.regular)
                                .disabled(store.isUpdatingSkillSource)
                            }
                        }

                        if !store.existingCustomGroups.isEmpty {
                            ScrollView(.horizontal, showsIndicators: false) {
                                HStack(spacing: 6) {
                                    Text("已有分组：")
                                        .font(SKFont.badge)
                                        .foregroundStyle(.secondary)
                                    ForEach(store.existingCustomGroups, id: \.self) { groupName in
                                        let active = skill.customGroup == groupName
                                        Button(groupName) {
                                            customGroupInput = groupName
                                            Task {
                                                await store.updateSkillSource(
                                                    skillId: skill.id,
                                                    mode: "group_only",
                                                    customGroup: groupName,
                                                    successMessage: "已归入分组「\(groupName)」"
                                                )
                                            }
                                        }
                                        .buttonStyle(.bordered)
                                        .tint(active ? .indigo : .secondary)
                                        .controlSize(.small)
                                        .disabled(store.isUpdatingSkillSource || active)
                                    }
                                }
                            }
                        }
                    }

                    Divider()

                    // 2. GitHub 仓库绑定 / 本地原创
                    VStack(alignment: .leading, spacing: 8) {
                        HStack(spacing: 8) {
                            Text("上游仓库来源")
                                .font(SKFont.secondary.bold())
                                .foregroundStyle(.secondary)
                            if let repoLabel = skill.provenance?.repositoryLabel, !repoLabel.isEmpty {
                                StatusTag(text: repoLabel, color: .orange)
                                if skill.provenance?.evidenceKind == "user_bound" {
                                    StatusTag(text: "手动绑定", color: .blue)
                                }
                            } else if skill.provenance?.kind == "local_custom" {
                                StatusTag(text: "本地原创", color: .teal)
                            } else {
                                StatusTag(text: "未关联仓库", color: .secondary)
                            }
                        }

                        HStack(spacing: 8) {
                            TextField("粘贴 GitHub 仓库链接或 owner/repo（如 simple0926/app-logo-design）", text: $repoInput)
                                .textFieldStyle(.roundedBorder)
                                .disabled(store.isUpdatingSkillSource)
                            Button("绑定 GitHub") {
                                let trimmed = repoInput.trimmingCharacters(in: .whitespacesAndNewlines)
                                guard !trimmed.isEmpty else { return }
                                Task {
                                    await store.updateSkillSource(
                                        skillId: skill.id,
                                        mode: "github",
                                        repositoryUrl: trimmed,
                                        successMessage: "已绑定 GitHub 来源"
                                    )
                                }
                            }
                            .buttonStyle(.borderedProminent)
                            .controlSize(.regular)
                            .disabled(store.isUpdatingSkillSource || repoInput.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)

                            if skill.provenance?.kind != "local_custom" {
                                Button("标记本地原创") {
                                    repoInput = ""
                                    Task {
                                        await store.updateSkillSource(
                                            skillId: skill.id,
                                            mode: "local_custom",
                                            successMessage: "已标记为本地原创"
                                        )
                                    }
                                }
                                .buttonStyle(.bordered)
                                .controlSize(.regular)
                                .disabled(store.isUpdatingSkillSource)
                            }
                        }
                    }
                }
                .padding(14)
                .background(.quaternary.opacity(0.28), in: RoundedRectangle(cornerRadius: 11))
            }
        }
    }

    private func copyToPasteboard(_ path: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(path, forType: .string)
        store.notify("已复制路径：\(path)")
    }

    private func revealInFinder(_ path: String) {
        let expandedPath = (path as NSString).expandingTildeInPath
        guard FileManager.default.fileExists(atPath: expandedPath) else {
            store.notify("路径不存在：\(path)")
            return
        }
        NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: expandedPath)])
    }
}

private struct LocationRow: View {
    let label: String
    let path: String
    let onCopy: () -> Void
    let onRevealInFinder: () -> Void

    var body: some View {
        HStack(spacing: 12) {
            Text(label)
                .font(SKFont.secondary.bold())
                .foregroundStyle(.secondary)
                .frame(width: 72, alignment: .leading)
            Text(path)
                .font(SKFont.mono)
                .lineLimit(1)
                .truncationMode(.middle)
            Spacer()
            HStack(spacing: 8) {
                Button("复制", action: onCopy)
                    .controlSize(.regular)
                Button("在 Finder 中显示", action: onRevealInFinder)
                    .controlSize(.regular)
            }
            .fixedSize()
        }
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 9))
    }
}

private struct SkillMarkdownPreviewView: View {
    let text: String

    private enum Block: Identifiable {
        case frontmatter(id: Int, content: String)
        case code(id: Int, lang: String, content: String)
        case heading(id: Int, level: Int, content: String)
        case quote(id: Int, content: String)
        case bullet(id: Int, indent: Bool, content: String)
        case divider(id: Int)
        case paragraph(id: Int, content: String)

        var id: Int {
            switch self {
            case .frontmatter(let id, _),
                 .code(let id, _, _),
                 .heading(let id, _, _),
                 .quote(let id, _),
                 .bullet(let id, _, _),
                 .divider(let id),
                 .paragraph(let id, _):
                return id
            }
        }
    }

    private var parsedBlocks: [Block] {
        let lines = text.split(separator: "\n", omittingEmptySubsequences: false).map(String.init)
        var blocks: [Block] = []
        var i = 0
        var nextID = 0

        // Optional YAML frontmatter at top
        if lines.first?.trimmingCharacters(in: .whitespaces) == "---" {
            var endIdx: Int? = nil
            for j in 1..<lines.count {
                if lines[j].trimmingCharacters(in: .whitespaces) == "---" {
                    endIdx = j
                    break
                }
            }
            if let endIdx {
                let fm = lines[1..<endIdx].joined(separator: "\n").trimmingCharacters(in: .whitespacesAndNewlines)
                if !fm.isEmpty {
                    blocks.append(.frontmatter(id: nextID, content: fm))
                    nextID += 1
                }
                i = endIdx + 1
            }
        }

        while i < lines.count {
            let raw = lines[i]
            let trimmed = raw.trimmingCharacters(in: .whitespaces)

            if trimmed.isEmpty {
                i += 1
                continue
            }

            if trimmed.hasPrefix("```") {
                let lang = String(trimmed.dropFirst(3)).trimmingCharacters(in: .whitespaces)
                var codeLines: [String] = []
                i += 1
                while i < lines.count && !lines[i].trimmingCharacters(in: .whitespaces).hasPrefix("```") {
                    codeLines.append(lines[i])
                    i += 1
                }
                if i < lines.count { i += 1 }
                blocks.append(.code(id: nextID, lang: lang, content: codeLines.joined(separator: "\n")))
                nextID += 1
                continue
            }

            if trimmed == "---" || trimmed == "***" {
                blocks.append(.divider(id: nextID))
                nextID += 1
                i += 1
                continue
            }

            if trimmed.hasPrefix("#### ") {
                blocks.append(.heading(id: nextID, level: 4, content: String(trimmed.dropFirst(5))))
                nextID += 1
                i += 1
                continue
            }
            if trimmed.hasPrefix("### ") {
                blocks.append(.heading(id: nextID, level: 3, content: String(trimmed.dropFirst(4))))
                nextID += 1
                i += 1
                continue
            }
            if trimmed.hasPrefix("## ") {
                blocks.append(.heading(id: nextID, level: 2, content: String(trimmed.dropFirst(3))))
                nextID += 1
                i += 1
                continue
            }
            if trimmed.hasPrefix("# ") {
                blocks.append(.heading(id: nextID, level: 1, content: String(trimmed.dropFirst(2))))
                nextID += 1
                i += 1
                continue
            }

            if trimmed.hasPrefix("> ") || trimmed == ">" {
                let content = trimmed == ">" ? "" : String(trimmed.dropFirst(2))
                blocks.append(.quote(id: nextID, content: content))
                nextID += 1
                i += 1
                continue
            }

            if trimmed.hasPrefix("- ") || trimmed.hasPrefix("* ") {
                let indent = raw.hasPrefix("  ") || raw.hasPrefix("\t")
                blocks.append(.bullet(id: nextID, indent: indent, content: String(trimmed.dropFirst(2))))
                nextID += 1
                i += 1
                continue
            }

            blocks.append(.paragraph(id: nextID, content: trimmed))
            nextID += 1
            i += 1
        }
        return blocks
    }

    var body: some View {
        LazyVStack(alignment: .leading, spacing: 8) {
            ForEach(parsedBlocks) { block in
                switch block {
                case .frontmatter(_, let content):
                    VStack(alignment: .leading, spacing: 4) {
                        Text("FRONTMATTER")
                            .font(.system(size: 10, weight: .bold, design: .monospaced))
                            .foregroundStyle(.tertiary)
                        Text(content)
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundStyle(.secondary)
                    }
                    .padding(10)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.primary.opacity(0.04), in: RoundedRectangle(cornerRadius: 8))
                    .overlay(
                        RoundedRectangle(cornerRadius: 8)
                            .stroke(Color.primary.opacity(0.08), lineWidth: 1)
                    )

                case .code(_, let lang, let content):
                    VStack(alignment: .leading, spacing: 4) {
                        if !lang.isEmpty {
                            Text(lang.uppercased())
                                .font(.system(size: 10, weight: .semibold, design: .monospaced))
                                .foregroundStyle(.tertiary)
                        }
                        ScrollView(.horizontal, showsIndicators: false) {
                            Text(content)
                                .font(.system(size: 12.5, design: .monospaced))
                                .foregroundStyle(.primary.opacity(0.92))
                        }
                    }
                    .padding(10)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.black.opacity(0.22), in: RoundedRectangle(cornerRadius: 8))

                case .heading(_, let level, let content):
                    inlineText(content)
                        .font(.system(size: level == 1 ? 18 : (level == 2 ? 15.5 : (level == 3 ? 14 : 13)), weight: .bold))
                        .foregroundStyle(.primary)
                        .padding(.top, level <= 2 ? 6 : 3)

                case .quote(_, let content):
                    HStack(alignment: .top, spacing: 8) {
                        RoundedRectangle(cornerRadius: 2)
                            .fill(Color.accentColor.opacity(0.6))
                            .frame(width: 3)
                        inlineText(content)
                            .font(.system(size: 13))
                            .foregroundStyle(.secondary)
                    }
                    .padding(.vertical, 2)

                case .bullet(_, let indent, let content):
                    HStack(alignment: .top, spacing: 6) {
                        Text("•")
                            .foregroundStyle(.secondary)
                        inlineText(content)
                            .font(.system(size: 13))
                            .foregroundStyle(.primary.opacity(0.9))
                    }
                    .padding(.leading, indent ? 18 : 6)

                case .divider:
                    Divider().padding(.vertical, 4)

                case .paragraph(_, let content):
                    inlineText(content)
                        .font(.system(size: 13))
                        .foregroundStyle(.primary.opacity(0.9))
                        .lineSpacing(3)
                }
            }
        }
        .textSelection(.enabled)
        .frame(maxWidth: .infinity, alignment: .leading)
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

private struct SkillDocumentTextView: NSViewRepresentable {
    let text: String

    func makeNSView(context: Context) -> NSScrollView {
        let scrollView = NSScrollView()
        scrollView.hasVerticalScroller = true
        scrollView.hasHorizontalScroller = false
        scrollView.autohidesScrollers = true
        scrollView.drawsBackground = false
        scrollView.borderType = .noBorder

        let textView = NSTextView()
        textView.isEditable = false
        textView.isSelectable = true
        textView.drawsBackground = false
        textView.isRichText = false
        textView.importsGraphics = false
        textView.usesFindBar = true
        textView.isHorizontallyResizable = false
        textView.isVerticallyResizable = true
        textView.autoresizingMask = [.width]
        textView.textContainerInset = NSSize(width: 14, height: 14)
        textView.textContainer?.widthTracksTextView = true
        textView.textContainer?.containerSize = NSSize(width: CGFloat.greatestFiniteMagnitude, height: CGFloat.greatestFiniteMagnitude)
        textView.layoutManager?.allowsNonContiguousLayout = true

        scrollView.documentView = textView
        applyText(to: textView)
        return scrollView
    }

    func updateNSView(_ scrollView: NSScrollView, context: Context) {
        guard let textView = scrollView.documentView as? NSTextView else { return }
        if textView.string != text {
            applyText(to: textView)
        }
    }

    private func applyText(to textView: NSTextView) {
        let paragraph = NSMutableParagraphStyle()
        paragraph.lineSpacing = 4
        let attrs: [NSAttributedString.Key: Any] = [
            .font: NSFont.monospacedSystemFont(ofSize: 13.5, weight: .regular),
            .foregroundColor: NSColor.labelColor,
            .paragraphStyle: paragraph,
        ]
        textView.textStorage?.setAttributedString(NSAttributedString(string: text, attributes: attrs))
    }
}

struct FilterPill: View {
    let title: String
    let active: Bool
    let action: () -> Void

    var body: some View {
        Button(title, action: action)
            .buttonStyle(.bordered)
            .tint(active ? .accentColor : .secondary)
            .controlSize(.regular)
    }
}

struct StatusTag: View {
    let text: String
    let color: Color

    var body: some View {
        Text(text)
            .font(SKFont.badge)
            .padding(.horizontal, 8)
            .padding(.vertical, 3)
            .background(color.opacity(0.15), in: Capsule())
            .foregroundStyle(color)
    }
}
