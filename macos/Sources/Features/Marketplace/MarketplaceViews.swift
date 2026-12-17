import SkillKingCore
import SwiftUI

struct MarketplaceWorkspaceView: View {
    @Bindable var store: AppStore
    @State private var sortBy: String = "popular" // relevance | popular | name
    @State private var viewMode: String = "grid"  // grid | list

    private var sortedItems: [MarketplaceSkillItemDTO] {
        switch sortBy {
        case "name":
            return store.marketplaceItems.sorted {
                $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending
            }
        case "popular":
            return store.marketplaceItems.sorted {
                ($0.installs ?? 0) > ($1.installs ?? 0)
            }
        default:
            return store.marketplaceItems
        }
    }

    var body: some View {
        VStack(spacing: 0) {
            marketplaceFilterBar
            Divider()
            Group {
                if store.marketplaceLoading || (store.isInitialLoading && store.marketplaceItems.isEmpty) {
                    MarketplaceSkeletonView(viewMode: viewMode)
                } else if sortedItems.isEmpty {
                    ContentUnavailableView("暂无商城结果", systemImage: "safari", description: Text("在右上角搜索框输入关键字按回车搜索 skills.sh 目录。"))
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                } else if viewMode == "grid" {
                    ScrollView {
                        LazyVGrid(columns: [GridItem(.adaptive(minimum: 310), spacing: 14)], spacing: 14) {
                            ForEach(sortedItems) { item in
                                MarketplaceSkillCard(item: item, store: store)
                            }
                        }
                        .padding(20)
                    }
                } else {
                    ScrollView {
                        LazyVStack(spacing: 10) {
                            ForEach(sortedItems) { item in
                                MarketplaceSkillRow(item: item, store: store)
                            }
                        }
                        .padding(20)
                    }
                }
            }
        }
        .task {
            if store.marketplaceItems.isEmpty {
                await store.loadMarketplace()
            }
        }
    }

    private var marketplaceFilterBar: some View {
        HStack(spacing: 10) {
            HStack(spacing: 7) {
                Image(systemName: "magnifyingglass")
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
                TextField("搜索 Skill 名称、功能或仓库", text: $store.marketplaceQuery)
                    .textFieldStyle(.plain)
                    .font(SKFont.body)
                    .onChange(of: store.marketplaceQuery) { _, _ in
                        store.scheduleMarketplaceSearch(immediate: false)
                    }
                    .onSubmit {
                        store.scheduleMarketplaceSearch(immediate: true)
                    }
                if !store.marketplaceQuery.isEmpty {
                    Button {
                        store.marketplaceQuery = ""
                    } label: {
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

            Picker("排序", selection: $sortBy) {
                Text("最相关").tag("relevance")
                Text("最热门").tag("popular")
                Text("名称").tag("name")
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .fixedSize()
            .pointingHand()

            Picker("视图", selection: $viewMode) {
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

private func githubRepoURL(for repository: String?) -> String? {
    guard let repo = repository?.trimmingCharacters(in: .whitespacesAndNewlines), !repo.isEmpty else {
        return nil
    }
    if repo.hasPrefix("http://") || repo.hasPrefix("https://") {
        return repo
    }
    return "https://github.com/\(repo)"
}

private func formatInstallCount(_ installs: Int?, stars: Int?) -> String {
    if let installs, installs > 0 {
        if installs >= 1_000_000 {
            let val = Double(installs) / 1_000_000.0
            let formatted = val.truncatingRemainder(dividingBy: 1) < 0.05
                ? String(format: "%.0fM", val)
                : String(format: "%.1fM", val)
            return "\(formatted) 次安装"
        } else if installs >= 1_000 {
            let val = Double(installs) / 1_000.0
            let formatted = val.truncatingRemainder(dividingBy: 1) < 0.05
                ? String(format: "%.0fK", val)
                : String(format: "%.1fK", val)
            return "\(formatted) 次安装"
        }
        return "\(installs) 次安装"
    }
    if let stars, stars > 0 {
        return "★ \(stars)"
    }
    return "社区来源"
}

private func formatBytes(_ bytes: Int?) -> String {
    guard let bytes else { return "-" }
    let formatter = NumberFormatter()
    formatter.numberStyle = .decimal
    let num = formatter.string(from: NSNumber(value: bytes)) ?? "\(bytes)"
    return "\(num) B"
}

private struct MarketplaceSkillCard: View {
    let item: MarketplaceSkillItemDTO
    @Bindable var store: AppStore
    @State private var isHovered = false

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .top, spacing: 12) {
                SourceAvatarView(kind: "external", repositoryUrl: githubRepoURL(for: item.repository), size: 34)

                VStack(alignment: .leading, spacing: 2) {
                    Text(item.name)
                        .font(SKFont.cardTitle)
                        .lineLimit(1)
                    if let repo = item.repository, !repo.isEmpty {
                        Text(repo)
                            .font(SKFont.mono)
                            .foregroundStyle(.secondary)
                            .lineLimit(1)
                    }
                }
                Spacer(minLength: 0)
            }

            Text(item.description ?? "来自社区仓库的可复用 Skill")
                .font(SKFont.body)
                .foregroundStyle(.secondary)
                .lineLimit(3)
                .frame(maxWidth: .infinity, minHeight: 54, alignment: .topLeading)

            Divider().opacity(0.45)

            HStack {
                Text(formatInstallCount(item.installs, stars: item.stars))
                    .font(SKFont.secondary)
                    .foregroundStyle(.secondary)
                Spacer()
                if item.installationStatus == "installed", let localId = item.localSkillId {
                    Button("在本地打开") {
                        store.selectedSection = .skills
                        store.openSkillDetail(id: localId)
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.regular)
                } else {
                    Button("安装") {
                        Task { await store.requestMarketplaceInstall(itemId: item.id) }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.regular)
                }
            }
        }
        .padding(16)
        .background(
            isHovered ? Color.primary.opacity(0.06) : Color.secondary.opacity(0.09),
            in: RoundedRectangle(cornerRadius: 12)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(Color.primary.opacity(isHovered ? 0.16 : 0.08), lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 12))
        .pointingHand()
        .onHover { isHovered = $0 }
        .onTapGesture {
            store.openMarketplaceDetail(id: item.id)
        }
    }
}

private struct MarketplaceSkillRow: View {
    let item: MarketplaceSkillItemDTO
    @Bindable var store: AppStore
    @State private var isHovered = false

    var body: some View {
        HStack(spacing: 14) {
            SourceAvatarView(kind: "external", repositoryUrl: githubRepoURL(for: item.repository), size: 32)

            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 8) {
                    Text(item.name).font(SKFont.rowTitle).lineLimit(1)
                    if let repo = item.repository, !repo.isEmpty {
                        Text(repo).font(SKFont.mono).foregroundStyle(.secondary).lineLimit(1)
                    }
                }
                Text(item.description ?? "来自社区仓库的可复用 Skill")
                    .font(SKFont.body)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.tail)
            }
            .frame(maxWidth: .infinity, alignment: .leading)

            Text(formatInstallCount(item.installs, stars: item.stars))
                .font(SKFont.secondary)
                .foregroundStyle(.secondary)
                .frame(width: 96, alignment: .trailing)

            if item.installationStatus == "installed", let localId = item.localSkillId {
                Button("在本地打开") {
                    store.selectedSection = .skills
                    store.openSkillDetail(id: localId)
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
            } else {
                Button("安装") {
                    Task { await store.requestMarketplaceInstall(itemId: item.id) }
                }
                .buttonStyle(.bordered)
                .controlSize(.regular)
            }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 14)
        .background(
            isHovered ? Color.primary.opacity(0.06) : Color.secondary.opacity(0.09),
            in: RoundedRectangle(cornerRadius: 12)
        )
        .overlay(
            RoundedRectangle(cornerRadius: 12)
                .stroke(Color.primary.opacity(isHovered ? 0.16 : 0.08), lineWidth: 1)
        )
        .contentShape(RoundedRectangle(cornerRadius: 12))
        .pointingHand()
        .onHover { isHovered = $0 }
        .onTapGesture {
            store.openMarketplaceDetail(id: item.id)
        }
    }
}

struct MarketplaceDetailSheet: View {
    @Bindable var store: AppStore

    private var summaryItem: MarketplaceSkillItemDTO? {
        store.marketplaceDetail?.item ?? store.marketplaceItems.first(where: { $0.id == store.selectedMarketplaceID })
    }

    var body: some View {
        VStack(spacing: 0) {
            DetailBreadcrumbBar(
                sectionTitle: "发现商城",
                itemTitle: summaryItem?.name ?? store.selectedMarketplaceID ?? "详情"
            ) {
                store.marketplaceDetailSheetPresented = false
            }
            Divider()

            if let item = summaryItem {
                HStack(alignment: .top, spacing: 16) {
                    SourceAvatarView(kind: "external", repositoryUrl: githubRepoURL(for: item.repository), size: 42)
                    VStack(alignment: .leading, spacing: 6) {
                        HStack(spacing: 10) {
                            Text(item.name).font(.system(size: 22, weight: .bold))
                            if store.marketplaceDetail != nil {
                                StatusTag(text: "来源已验证", color: .green)
                            }
                            Text(formatInstallCount(item.installs, stars: item.stars))
                                .font(SKFont.secondary)
                                .foregroundStyle(.secondary)
                        }
                        if let desc = item.description, !desc.isEmpty {
                            Text(desc)
                                .font(SKFont.body)
                                .foregroundStyle(.secondary)
                                .lineSpacing(3)
                        }
                    }
                    Spacer()
                    if item.installationStatus == "installed", let localId = item.localSkillId {
                        Button("在本地打开") {
                            store.marketplaceDetailSheetPresented = false
                            store.selectedSection = .skills
                            store.openSkillDetail(id: localId)
                        }
                        .buttonStyle(.borderedProminent)
                        .controlSize(.large)
                    } else {
                        Button("安装") {
                            Task { await store.requestMarketplaceInstall(itemId: item.id) }
                        }
                        .buttonStyle(.borderedProminent)
                        .controlSize(.large)
                    }
                }
                .padding(.horizontal, 24)
                .padding(.vertical, 18)

                Divider()
            }

            if let detail = store.marketplaceDetail {
                HStack(alignment: .top, spacing: 22) {
                    // Left: SKILL.md
                    VStack(alignment: .leading, spacing: 10) {
                        HStack(spacing: 8) {
                            Text("SKILL.md")
                                .font(.system(size: 13.5, weight: .bold, design: .monospaced))
                            StatusTag(text: "来源已验证", color: .green)
                        }
                        Text("原始来源文档。内容仅作为文本展示，不会执行。")
                            .font(SKFont.secondary)
                            .foregroundStyle(.secondary)

                        ScrollView {
                            let docLines = (detail.resolved?.document ?? "（未返回 SKILL.md 源码内容）")
                                .split(separator: "\n", omittingEmptySubsequences: false)
                                .map(String.init)
                            LazyVStack(alignment: .leading, spacing: 3) {
                                ForEach(Array(docLines.enumerated()), id: \.offset) { _, line in
                                    Text(line.isEmpty ? " " : line)
                                        .font(.system(size: 13.5, design: .monospaced))
                                        .frame(maxWidth: .infinity, alignment: .leading)
                                }
                            }
                            .padding(16)
                        }
                        .frame(maxHeight: .infinity)
                        .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 10))
                        .overlay(
                            RoundedRectangle(cornerRadius: 10)
                                .stroke(Color.primary.opacity(0.08), lineWidth: 1)
                        )
                        .clipShape(RoundedRectangle(cornerRadius: 10))
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)

                    // Right: Source Links & Immutable Evidence
                    ScrollView {
                        VStack(alignment: .leading, spacing: 20) {
                            VStack(alignment: .leading, spacing: 8) {
                                Text("来源链接")
                                    .font(SKFont.cardTitle)

                                if let repoURLStr = detail.resolved?.repositoryUrl ?? githubRepoURL(for: detail.resolved?.repository ?? detail.item.repository),
                                   let url = URL(string: repoURLStr) {
                                    sourceLinkRow(title: "GitHub 仓库", url: url)
                                }
                                if let srcURLStr = detail.resolved?.sourceUrl, let url = URL(string: srcURLStr) {
                                    sourceLinkRow(title: "在 GitHub 查看 Skill", url: url)
                                }
                                if let catURLStr = detail.item.catalogUrl, let url = URL(string: catURLStr) {
                                    sourceLinkRow(title: "在 skills.sh 查看", url: url)
                                }
                            }

                            VStack(alignment: .leading, spacing: 10) {
                                Text("不可变来源证据")
                                    .font(SKFont.cardTitle)

                                VStack(spacing: 0) {
                                    evidenceRow("仓库", detail.resolved?.repository ?? detail.item.repository ?? "-")
                                    Divider().opacity(0.45)
                                    evidenceRow("Skill 路径", detail.resolved?.sourcePath ?? "-")
                                    Divider().opacity(0.45)
                                    evidenceRow("不可变 revision", detail.resolved?.revision ?? "-")
                                    Divider().opacity(0.45)
                                    evidenceRow("内容哈希", detail.resolved?.contentHash ?? "-")
                                    Divider().opacity(0.45)
                                    evidenceRow("文件", "\(detail.resolved?.files?.count ?? 0) 个文件")
                                    Divider().opacity(0.45)
                                    evidenceRow("总大小", formatBytes(detail.resolved?.totalBytes))
                                }
                                .background(.quaternary.opacity(0.25), in: RoundedRectangle(cornerRadius: 10))
                                .overlay(
                                    RoundedRectangle(cornerRadius: 10)
                                        .stroke(Color.primary.opacity(0.08), lineWidth: 1)
                                )
                            }
                        }
                    }
                    .frame(width: 320)
                }
                .padding(24)
                .frame(maxHeight: .infinity)
            } else if let err = store.marketplaceDetailError {
                ContentUnavailableView {
                    Label("加载源码证据失败", systemImage: "exclamationmark.triangle")
                } description: {
                    Text(err)
                } actions: {
                    if let id = store.selectedMarketplaceID {
                        Button("重试") { store.openMarketplaceDetail(id: id) }
                            .buttonStyle(.borderedProminent)
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                MarketplaceDetailSkeletonView()
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func sourceLinkRow(title: String, url: URL) -> some View {
        Link(destination: url) {
            HStack {
                Text(title)
                    .font(SKFont.body.weight(.medium))
                    .foregroundStyle(.primary)
                Spacer()
                Image(systemName: "arrow.up.right.square")
                    .font(.system(size: 13))
                    .foregroundStyle(.secondary)
            }
            .padding(.horizontal, 14)
            .padding(.vertical, 10)
            .background(.quaternary.opacity(0.32), in: RoundedRectangle(cornerRadius: 9))
            .overlay(
                RoundedRectangle(cornerRadius: 9)
                    .stroke(Color.primary.opacity(0.08), lineWidth: 1)
            )
            .contentShape(RoundedRectangle(cornerRadius: 9))
        }
        .buttonStyle(.plain)
        .pointingHand()
    }

    private func evidenceRow(_ label: String, _ value: String) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(label)
                .font(SKFont.secondary)
                .foregroundStyle(.secondary)
            Text(value)
                .font(SKFont.mono)
                .foregroundStyle(.primary)
                .textSelection(.enabled)
                .fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 12)
        .padding(.vertical, 9)
    }
}
