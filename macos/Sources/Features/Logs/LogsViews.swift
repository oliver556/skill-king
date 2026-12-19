import SkillKingCore
import SwiftUI

struct LogsWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var opSearch: String = ""
    @State private var opTypeFilter: String = "all"   // all | skill | plugin | tool
    @State private var opActionFilter: String = "all" // all | install | update | repair | uninstall | skill
    @State private var opResultFilter: String = "all" // all | succeeded | failed | cancelled

    private var moduleCounts: [(name: String, count: Int)] {
        var counts: [String: Int] = [:]
        for entry in store.applicationLogs {
            counts[entry.module, default: 0] += 1
        }
        return counts
            .map { (name: $0.key, count: $0.value) }
            .sorted { a, b in
                if a.count != b.count { return a.count > b.count }
                return a.name.localizedCaseInsensitiveCompare(b.name) == .orderedAscending
            }
    }

    private var filteredLogs: [ApplicationLogEntryDTO] {
        let q = store.logSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        return store.applicationLogs.filter { entry in
            let lvlOK = store.logLevel == "all" || entry.level.lowercased() == store.logLevel
            let modOK = store.logModule == "all" || entry.module == store.logModule
            let qOK = q.isEmpty || entry.module.lowercased().contains(q) || entry.message.lowercased().contains(q)
            return lvlOK && modOK && qOK
        }
    }

    private struct UnifiedOpRow: Identifiable {
        let id: String
        let typeKey: String      // skill | plugin | tool
        let typeLabel: String
        let typeColor: Color
        let actionKey: String
        let actionLabel: String
        let target: String
        let detail: String?
        let timestamp: String
        let statusKey: String
        let statusLabel: String
        let statusColor: Color
    }

    private func resolveToolName(_ toolId: String?) -> String {
        guard let toolId, !toolId.isEmpty else { return "-" }
        if let hit = store.tools.first(where: { $0.id == toolId }) {
            return hit.definition.name
        }
        return toolId
    }

    private func resolvePluginName(_ pluginId: String?, fallbackId: String) -> String {
        guard let pluginId, !pluginId.isEmpty else { return String(fallbackId.prefix(12)) }
        if let hit = store.plugins.first(where: { $0.id == pluginId }) {
            return hit.name
        }
        return pluginId
    }

    private func resolveSkillName(_ skillId: String?, fallbackId: String) -> String {
        guard let skillId, !skillId.isEmpty else { return String(fallbackId.prefix(12)) }
        for group in store.skillGroups {
            if let hit = group.skills.first(where: { $0.id == skillId }) {
                return hit.name
            }
        }
        return "Skill (\(skillId.prefix(8)))"
    }

    private var allOperationRows: [UnifiedOpRow] {
        var rows: [UnifiedOpRow] = []

        for op in store.toolOperations {
            let rawAction = (op.action ?? "tool").lowercased()
            let (sKey, sLabel, sColor) = normalizeOpStatus(op.status)
            rows.append(UnifiedOpRow(
                id: "tool-\(op.id)",
                typeKey: "tool",
                typeLabel: "AI 工具",
                typeColor: .orange,
                actionKey: rawAction,
                actionLabel: localizeAction(rawAction),
                target: resolveToolName(op.toolId),
                detail: op.summary,
                timestamp: op.startedAt ?? "-",
                statusKey: sKey,
                statusLabel: sLabel,
                statusColor: sColor
            ))
        }

        for op in store.pluginOperations {
            let rawAction = (op.kind ?? "plugin").lowercased().replacingOccurrences(of: "plugin_", with: "")
            let (sKey, sLabel, sColor) = normalizeOpStatus(op.status)
            rows.append(UnifiedOpRow(
                id: "plugin-\(op.id)",
                typeKey: "plugin",
                typeLabel: "Plugin",
                typeColor: .purple,
                actionKey: actionCategory(for: rawAction),
                actionLabel: localizeAction(rawAction),
                target: resolvePluginName(op.pluginId, fallbackId: op.id),
                detail: nil,
                timestamp: op.startedAt ?? "-",
                statusKey: sKey,
                statusLabel: sLabel,
                statusColor: sColor
            ))
        }

        for op in store.operations {
            let rawKind = (op.kind ?? "skill").lowercased()
            let isMCPOp = rawKind.hasPrefix("mcp_") || (op.mcpServerId != nil && !(op.mcpServerId ?? "").isEmpty)
            let (sKey, sLabel, sColor) = normalizeOpStatus(op.status)
            let detailText: String? = {
                var parts: [String] = []
                if let s = op.summary, !s.isEmpty { parts.append(s) }
                if op.rolledBack == true {
                    parts.append("已回滚")
                } else if op.canRollback == true {
                    parts.append("可回滚")
                }
                if let path = op.backupPath, !path.isEmpty {
                    parts.append("Backup: \(path)")
                } else if let b = op.backupId, !b.isEmpty {
                    parts.append("Backup: \(b)")
                }
                return parts.isEmpty ? nil : parts.joined(separator: " · ")
            }()
            rows.append(UnifiedOpRow(
                id: "op-\(op.id)",
                typeKey: isMCPOp ? "mcp" : "skill",
                typeLabel: isMCPOp ? "MCP" : "Skill",
                typeColor: isMCPOp ? .teal : .accentColor,
                actionKey: actionCategory(for: rawKind),
                actionLabel: localizeAction(rawKind),
                target: isMCPOp ? (op.mcpServerId ?? String(op.id.prefix(12))) : resolveSkillName(op.skillId, fallbackId: op.id),
                detail: detailText,
                timestamp: op.startedAt ?? "-",
                statusKey: sKey,
                statusLabel: sLabel,
                statusColor: sColor
            ))
        }

        return rows.sorted { $0.timestamp > $1.timestamp }
    }

    private var filteredOperationRows: [UnifiedOpRow] {
        let q = opSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        return allOperationRows.filter { row in
            let typeOK = opTypeFilter == "all" || row.typeKey == opTypeFilter
            let actionOK = opActionFilter == "all" || row.actionKey == opActionFilter
            let statusOK = opResultFilter == "all" || row.statusKey == opResultFilter
            let qOK = q.isEmpty
                || row.target.lowercased().contains(q)
                || row.typeLabel.lowercased().contains(q)
                || row.id.lowercased().contains(q)
                || row.actionLabel.lowercased().contains(q)
                || (row.detail?.lowercased().contains(q) ?? false)
            return typeOK && actionOK && statusOK && qOK
        }
    }

    var body: some View {
        if store.logsTab == "operations" {
            operationsLogView
        } else {
            applicationLogView
        }
    }

    // MARK: - Operations Log View

    private var operationsLogView: some View {
        VStack(spacing: 0) {
            HStack(spacing: 10) {
                HStack(spacing: 7) {
                    Image(systemName: "magnifyingglass")
                        .font(.system(size: 13))
                        .foregroundStyle(.secondary)
                    TextField("搜索工具、Skill 或 Operation ID", text: $opSearch)
                        .textFieldStyle(.plain)
                        .font(SKFont.body)
                    if !opSearch.isEmpty {
                        Button { opSearch = "" } label: {
                            Image(systemName: "xmark.circle.fill")
                                .font(.system(size: 13))
                                .foregroundStyle(.secondary)
                        }
                        .buttonStyle(.plain)
                        .pointingHand()
                    }
                }
                .padding(.horizontal, 11)
                .frame(height: 30)
                .background(.quaternary.opacity(0.45), in: RoundedRectangle(cornerRadius: 8))
                .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.1), lineWidth: 1))

                Picker("类型", selection: $opTypeFilter) {
                    Text("全部类型").tag("all")
                    Text("Skill").tag("skill")
                    Text("MCP").tag("mcp")
                    Text("Plugin").tag("plugin")
                    Text("AI 工具").tag("tool")
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()

                Picker("操作", selection: $opActionFilter) {
                    Text("全部操作").tag("all")
                    Text("安装").tag("install")
                    Text("更新").tag("update")
                    Text("修复").tag("repair")
                    Text("卸载").tag("uninstall")
                    Text("手动回滚").tag("rollback")
                    Text("Skill 变更").tag("skill")
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()

                Picker("结果", selection: $opResultFilter) {
                    Text("全部结果").tag("all")
                    Text("成功").tag("succeeded")
                    Text("失败").tag("failed")
                    Text("已取消").tag("cancelled")
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            ScrollView {
                VStack(spacing: 0) {
                    // Table Header
                    HStack(spacing: 12) {
                        Text("操作")
                            .frame(width: 110, alignment: .leading)
                        Text("对象")
                            .frame(maxWidth: .infinity, alignment: .leading)
                        Text("类型")
                            .frame(width: 96, alignment: .leading)
                        Text("时间")
                            .frame(width: 170, alignment: .leading)
                        Text("结果")
                            .frame(width: 78, alignment: .trailing)
                    }
                    .font(SKFont.secondary.weight(.semibold))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 11)
                    .background(Color.primary.opacity(0.045))

                    Divider()

                    if (store.isInitialLoading || store.isRefreshing) && filteredOperationRows.isEmpty {
                        LogsSkeletonView(isOperations: true)
                    } else if filteredOperationRows.isEmpty {
                        Text("暂无日志")
                            .font(SKFont.body)
                            .foregroundStyle(.secondary)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 48)
                    } else {
                        LazyVStack(spacing: 0) {
                            ForEach(Array(filteredOperationRows.enumerated()), id: \.element.id) { idx, row in
                                HStack(alignment: .center, spacing: 12) {
                                    StatusTag(text: row.actionLabel, color: .secondary)
                                        .frame(width: 110, alignment: .leading)

                                    VStack(alignment: .leading, spacing: 3) {
                                        Text(row.target)
                                            .font(SKFont.rowTitle)
                                            .lineLimit(1)
                                        if let detail = row.detail, !detail.isEmpty {
                                            Text(detail)
                                                .font(SKFont.secondary)
                                                .foregroundStyle(.secondary)
                                                .lineLimit(1)
                                                .truncationMode(.tail)
                                        }
                                    }
                                    .frame(maxWidth: .infinity, alignment: .leading)

                                    StatusTag(text: row.typeLabel, color: row.typeColor)
                                        .frame(width: 96, alignment: .leading)

                                    Text(formatTimestamp(row.timestamp))
                                        .font(SKFont.mono)
                                        .foregroundStyle(.secondary)
                                        .frame(width: 170, alignment: .leading)

                                    HStack {
                                        Spacer(minLength: 0)
                                        StatusTag(text: row.statusLabel, color: row.statusColor)
                                    }
                                    .frame(width: 78, alignment: .trailing)
                                }
                                .padding(.horizontal, 16)
                                .padding(.vertical, 11)

                                if idx < filteredOperationRows.count - 1 {
                                    Divider().opacity(0.45)
                                }
                            }
                        }
                    }
                }
                .background(Color.secondary.opacity(0.08))
                .clipShape(RoundedRectangle(cornerRadius: 12))
                .overlay(
                    RoundedRectangle(cornerRadius: 12)
                        .stroke(Color.secondary.opacity(0.18), lineWidth: 1)
                )
                .padding(20)
            }
        }
    }

    // MARK: - Application Log View

    private var applicationLogView: some View {
        VStack(spacing: 0) {
            HStack(spacing: 10) {
                HStack(spacing: 7) {
                    Image(systemName: "magnifyingglass")
                        .font(.system(size: 13))
                        .foregroundStyle(.secondary)
                    TextField("搜索模块或消息", text: $store.logSearch)
                        .textFieldStyle(.plain)
                        .font(SKFont.body)
                    if !store.logSearch.isEmpty {
                        Button { store.logSearch = "" } label: {
                            Image(systemName: "xmark.circle.fill")
                                .font(.system(size: 13))
                                .foregroundStyle(.secondary)
                        }
                        .buttonStyle(.plain)
                        .pointingHand()
                    }
                }
                .padding(.horizontal, 11)
                .frame(width: 240, height: 30)
                .background(.quaternary.opacity(0.45), in: RoundedRectangle(cornerRadius: 8))
                .overlay(RoundedRectangle(cornerRadius: 8).stroke(Color.primary.opacity(0.1), lineWidth: 1))

                Picker("级别", selection: $store.logLevel) {
                    Text("全部级别").tag("all")
                    Text("INFO").tag("info")
                    Text("WARN").tag("warn")
                    Text("ERROR").tag("error")
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()

                Picker("模块", selection: $store.logModule) {
                    Text("全部模块").tag("all")
                    ForEach(moduleCounts, id: \.name) { item in
                        Text(item.name).tag(item.name)
                    }
                }
                .labelsHidden()
                .pickerStyle(.menu)
                .fixedSize()
                .pointingHand()

                Spacer()

                HStack(spacing: 6) {
                    Circle()
                        .fill(store.logPaused ? Color.orange : Color.green)
                        .frame(width: 7, height: 7)
                    Text(store.logPaused ? "已暂停" : "实时")
                        .font(SKFont.secondary)
                        .foregroundStyle(store.logPaused ? Color.orange : Color.green)
                }

                Button {
                    store.logPaused.toggle()
                    if !store.logPaused { Task { await store.refreshLogs() } }
                } label: {
                    Label(store.logPaused ? "恢复" : "暂停", systemImage: store.logPaused ? "play.circle" : "pause.circle")
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            HStack(spacing: 0) {
                // Left module category sidebar (matches Web)
                ScrollView {
                    VStack(spacing: 4) {
                        moduleCategoryRow(title: "全部模块", count: store.applicationLogs.count, tag: "all")
                        ForEach(moduleCounts, id: \.name) { item in
                            moduleCategoryRow(title: item.name, count: item.count, tag: item.name)
                        }
                    }
                    .padding(10)
                }
                .frame(width: 185)
                .background(Color.secondary.opacity(0.06))

                Divider()

                // Right log stream panel
                VStack(spacing: 0) {
                    HStack {
                        Text("skill-king.log")
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                        Spacer()
                        Text("TAIL")
                            .font(.system(size: 11, weight: .semibold, design: .monospaced))
                            .foregroundStyle(.tertiary)
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 9)
                    .background(Color.black.opacity(0.65))

                    Divider().opacity(0.4)

                    ScrollView {
                        if (store.isInitialLoading || store.isRefreshing) && filteredLogs.isEmpty {
                            LogsSkeletonView(isOperations: false)
                        } else {
                            LazyVStack(alignment: .leading, spacing: 5) {
                                ForEach(filteredLogs) { entry in
                                    HStack(alignment: .top, spacing: 10) {
                                        Text(formatLogTime(entry.timestamp))
                                            .foregroundStyle(Color.gray)
                                            .frame(width: 88, alignment: .leading)
                                            .lineLimit(1)
                                        Text(entry.level.uppercased())
                                            .foregroundStyle(logLevelColor(entry.level))
                                            .fontWeight(.bold)
                                            .frame(width: 44, alignment: .leading)
                                        Text(entry.module)
                                            .foregroundStyle(Color.cyan.opacity(0.85))
                                            .frame(width: 82, alignment: .leading)
                                            .lineLimit(1)
                                        Text(entry.message)
                                            .foregroundStyle(Color.white.opacity(0.92))
                                            .textSelection(.enabled)
                                        Spacer(minLength: 0)
                                    }
                                    .font(.system(size: 12.5, design: .monospaced))
                                }
                            }
                            .padding(14)
                        }
                    }
                    .background(Color.black.opacity(0.88))

                    Divider().opacity(0.4)

                    HStack {
                        Text("\(filteredLogs.count) 条可见")
                            .font(SKFont.secondary)
                            .foregroundStyle(.secondary)
                        Spacer()
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 8)
                    .background(Color.black.opacity(0.65))
                }
            }
            .clipShape(RoundedRectangle(cornerRadius: 12))
            .overlay(
                RoundedRectangle(cornerRadius: 12)
                    .stroke(Color.secondary.opacity(0.18), lineWidth: 1)
            )
            .padding(16)
        }
    }

    private func moduleCategoryRow(title: String, count: Int, tag: String) -> some View {
        let isSelected = store.logModule == tag
        return Button {
            store.logModule = tag
        } label: {
            HStack {
                Text(title)
                    .font(SKFont.body.weight(isSelected ? .semibold : .regular))
                    .foregroundStyle(isSelected ? .primary : .secondary)
                    .lineLimit(1)
                Spacer()
                Text("\(count)")
                    .font(SKFont.mono)
                    .foregroundStyle(isSelected ? .primary : .tertiary)
            }
            .padding(.horizontal, 11)
            .padding(.vertical, 8)
            .background(
                RoundedRectangle(cornerRadius: 8)
                    .fill(isSelected ? Color.primary.opacity(0.10) : Color.clear)
            )
            .contentShape(RoundedRectangle(cornerRadius: 8))
        }
        .buttonStyle(.plain)
        .pointingHand()
    }

    // MARK: - Formatting Helpers

    private func logLevelColor(_ level: String) -> Color {
        switch level.lowercased() {
        case "error": return .red
        case "warn": return .yellow
        default: return .blue
        }
    }

    private func formatLogTime(_ raw: String) -> String {
        // Extract HH:mm:ss.SSS from ISO-8601 timestamp like 2026-12-14T18:22:31.760123Z
        if let tIdx = raw.firstIndex(of: "T") {
            let afterT = raw[raw.index(after: tIdx)...]
            let clean = afterT.trimmingCharacters(in: CharacterSet(charactersIn: "Z"))
            if clean.count >= 12 {
                return String(clean.prefix(12))
            }
            return String(clean)
        }
        return String(raw.suffix(12))
    }

    private func formatTimestamp(_ raw: String) -> String {
        if raw == "-" || raw.isEmpty { return "-" }
        let cleaned = raw.replacingOccurrences(of: "T", with: " ").replacingOccurrences(of: "Z", with: "")
        if let dotIdx = cleaned.firstIndex(of: ".") {
            return String(cleaned[..<dotIdx])
        }
        return cleaned
    }

    private func actionCategory(for raw: String) -> String {
        if raw.contains("rollback") { return "rollback" }
        if raw.contains("install") && !raw.contains("uninstall") { return "install" }
        if raw.contains("uninstall") || raw.contains("delete") { return "uninstall" }
        if raw.contains("update") { return "update" }
        if raw.contains("repair") { return "repair" }
        return "skill"
    }

    private func localizeAction(_ raw: String) -> String {
        switch raw {
        case "install": return "安装"
        case "marketplace_install": return "商城安装"
        case "update": return "更新"
        case "repair": return "修复"
        case "uninstall": return "卸载"
        case "adopt": return "接管 Skill"
        case "bind": return "启用绑定"
        case "unbind": return "停用绑定"
        case "edit": return "编辑文档"
        case "copy": return "复制 Skill"
        case "enable": return "启用"
        case "disable": return "停用"
        case "delete": return "删除 Skill"
        case "rollback": return "手动回滚"
        case "mcp_adopt": return "采纳 MCP"
        case "mcp_upsert": return "写入 MCP"
        case "mcp_bind": return "启用 MCP"
        case "mcp_unbind": return "停用 MCP"
        case "mcp_sync": return "同步 MCP 漂移"
        case "mcp_fix": return "修复 MCP"
        case "mcp_delete": return "删除 MCP"
        default: return raw
        }
    }

    private func normalizeOpStatus(_ status: String) -> (String, String, Color) {
        switch status.lowercased() {
        case "succeeded", "completed", "success", "applied":
            return ("succeeded", "成功", .green)
        case "failed", "error":
            return ("failed", "失败", .red)
        case "cancelled", "canceled":
            return ("cancelled", "已取消", .secondary)
        default:
            return (status.lowercased(), status, .orange)
        }
    }
}
