import SkillKingCore
import SwiftUI

struct HooksWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var confirmAllZombies = false
    @State private var pendingRemoveHook: HookItemDTO?

    private var filtered: [HookItemDTO] {
        switch store.hooksFilter {
        case "zombie": return store.hooks.filter { $0.status == "zombie" }
        case "healthy": return store.hooks.filter { $0.status != "zombie" }
        default: return store.hooks
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            HStack(alignment: .center, spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    Text("自动盘点 Claude / Cursor / Gemini / Antigravity 及插件注册的 Hooks，识别脚本失效的僵尸 Hook。")
                        .font(SKFont.body)
                        .foregroundStyle(.primary.opacity(0.88))
                    HStack(spacing: 8) {
                        StatusTag(text: "\(store.hooksSummary.healthy) 个健康", color: .green)
                        if store.hooksSummary.zombie > 0 {
                            StatusTag(text: "⚠ \(store.hooksSummary.zombie) 个僵尸 Hook", color: .red)
                        }
                        if store.hooksSummary.disabled > 0 {
                            StatusTag(text: "\(store.hooksSummary.disabled) 个已禁用", color: .secondary)
                        }
                    }
                }
                Spacer()
                Button("重新扫描") {
                    Task { await store.loadHooks() }
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
                .pointingHand()

                if store.hooksSummary.zombie > 0 {
                    Button("一键清理僵尸 Hook (\(store.hooksSummary.zombie))") {
                        confirmAllZombies = true
                    }
                    .buttonStyle(.borderedProminent)
                    .tint(.red)
                    .controlSize(.regular)
                    .pointingHand()
                }
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)

            Divider()

            if filtered.isEmpty {
                ContentUnavailableView(
                    "没有匹配的 Hook 记录",
                    systemImage: "bolt.horizontal.circle",
                    description: Text("当前所有客户端配置中均未发现异常或匹配的 Hook。")
                )
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    LazyVStack(spacing: 12) {
                        ForEach(filtered) { item in
                            HookCardView(item: item) {
                                pendingRemoveHook = item
                            }
                        }
                    }
                    .padding(20)
                }
            }
        }
        .alert("一键清理全部僵尸 Hook？", isPresented: $confirmAllZombies) {
            Button("直接清理", role: .destructive) {
                Task { await store.cleanHooks(ids: [], backup: false) }
            }
            Button("备份并清理") {
                Task { await store.cleanHooks(ids: [], backup: true) }
            }
            Button("取消", role: .cancel) {}
        } message: {
            Text("将精准移除全部 \(store.hooksSummary.zombie) 处僵尸 Hook（不会改动 env、mcpServers 等其它配置）。")
        }
        .alert(
            "确认移除 \(pendingRemoveHook?.group ?? "")？",
            isPresented: Binding(
                get: { pendingRemoveHook != nil },
                set: { if !$0 { pendingRemoveHook = nil } }
            )
        ) {
            Button("直接清理", role: .destructive) {
                if let target = pendingRemoveHook {
                    pendingRemoveHook = nil
                    Task { await store.cleanHooks(ids: [target.id], backup: false) }
                }
            }
            Button("备份并清理") {
                if let target = pendingRemoveHook {
                    pendingRemoveHook = nil
                    Task { await store.cleanHooks(ids: [target.id], backup: true) }
                }
            }
            Button("取消", role: .cancel) { pendingRemoveHook = nil }
        } message: {
            Text("将从 \(pendingRemoveHook?.configPath ?? "") 移除该 Hook 注册的 \(pendingRemoveHook?.events.count ?? 0) 个事件。")
        }
    }
}

private struct HookCardView: View {
    let item: HookItemDTO
    let onRemove: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 8) {
                        Text("\(item.harnessLabel) · \(item.group)")
                            .font(SKFont.cardTitle)
                        StatusTag(
                            text: item.status == "zombie" ? "僵尸 Hook" : (item.status == "disabled" ? "已禁用" : "健康"),
                            color: item.status == "zombie" ? .red : (item.status == "disabled" ? .secondary : .green)
                        )
                        StatusTag(text: item.source, color: .secondary)
                    }
                    Text(item.configPath)
                        .font(SKFont.mono)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    if let reason = item.reason, !reason.isEmpty {
                        Text(reason)
                            .font(SKFont.secondary)
                            .foregroundStyle(item.status == "zombie" ? .red : .secondary)
                    }
                }
                Spacer()
                if item.removable {
                    Button(item.status == "zombie" ? "清理僵尸 Hook" : "移除 Hook", role: .destructive, action: onRemove)
                        .buttonStyle(.bordered)
                        .tint(item.status == "zombie" ? .red : .secondary)
                        .controlSize(.small)
                        .pointingHand()
                } else {
                    StatusTag(text: "随插件托管", color: .secondary)
                }
            }

            HStack(spacing: 6) {
                Text("监听事件 (\(item.events.count))：")
                    .font(SKFont.secondary)
                    .foregroundStyle(.tertiary)
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 5) {
                        ForEach(item.events, id: \.self) { ev in
                            Text(ev)
                                .font(.system(size: 11, design: .monospaced))
                                .padding(.horizontal, 7)
                                .padding(.vertical, 2.5)
                                .background(Color.secondary.opacity(0.14), in: RoundedRectangle(cornerRadius: 5))
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            }

            ScrollView {
                Text(item.command)
                    .font(.system(size: 11.5, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .frame(maxHeight: 66)
            .padding(10)
            .background(Color.black.opacity(0.22), in: RoundedRectangle(cornerRadius: 8))
        }
        .padding(16)
        .background(Color.secondary.opacity(0.08), in: RoundedRectangle(cornerRadius: 14))
        .overlay(
            RoundedRectangle(cornerRadius: 14)
                .stroke(item.status == "zombie" ? Color.red.opacity(0.45) : Color.secondary.opacity(0.18), lineWidth: 1)
        )
    }
}
