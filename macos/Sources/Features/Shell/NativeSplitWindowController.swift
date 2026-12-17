import AppKit
import SkillKingCore
import SwiftUI

extension NSToolbarItem.Identifier {
    static let skTitle = NSToolbarItem.Identifier("com.skillking.toolbar.title")
    static let skCenterSegment = NSToolbarItem.Identifier("com.skillking.toolbar.centerSegment")
    static let skDetailActions = NSToolbarItem.Identifier("com.skillking.toolbar.detailActions")
    static let skToggleInspector = NSToolbarItem.Identifier("com.skillking.toolbar.toggleInspector")
}

@MainActor
final class MainSplitWindowController: NSWindowController, NSToolbarDelegate, NSWindowDelegate {
    private let store: AppStore
    private let splitVC = NSSplitViewController()
    private let sidebarItem: NSSplitViewItem
    private let detailItem: NSSplitViewItem
    private let inspectorItem: NSSplitViewItem

    init(store: AppStore) {
        self.store = store

        let sidebarVC = NSHostingController(rootView: SidebarColumnView(store: store))
        sidebarVC.sizingOptions = []
        let detailVC = NSHostingController(rootView: DetailColumnView(store: store))
        detailVC.sizingOptions = []
        let inspectorVC = NSHostingController(rootView: InspectorColumnView(store: store))
        inspectorVC.sizingOptions = []

        let sidebarItem = NSSplitViewItem(sidebarWithViewController: sidebarVC)
        sidebarItem.minimumThickness = 220
        sidebarItem.maximumThickness = 280
        sidebarItem.canCollapse = true
        sidebarItem.holdingPriority = .init(rawValue: 260)

        let detailItem = NSSplitViewItem(viewController: detailVC)
        detailItem.minimumThickness = 560
        detailItem.holdingPriority = .init(rawValue: 200)

        let inspectorItem = NSSplitViewItem(inspectorWithViewController: inspectorVC)
        inspectorItem.minimumThickness = 290
        inspectorItem.maximumThickness = 360
        inspectorItem.canCollapse = true
        inspectorItem.isCollapsed = !store.inspectorPresented
        inspectorItem.holdingPriority = .init(rawValue: 255)

        self.sidebarItem = sidebarItem
        self.detailItem = detailItem
        self.inspectorItem = inspectorItem

        splitVC.addSplitViewItem(sidebarItem)
        splitVC.addSplitViewItem(detailItem)
        splitVC.addSplitViewItem(inspectorItem)

        let window = NSWindow(
            contentRect: NSRect(x: 0, y: 0, width: 1340, height: 820),
            styleMask: [.titled, .closable, .miniaturizable, .resizable, .fullSizeContentView],
            backing: .buffered,
            defer: false
        )
        window.title = "Skill King"
        window.titleVisibility = .hidden
        window.toolbarStyle = .unified
        window.minSize = NSSize(width: 1120, height: 680)
        window.contentViewController = splitVC
        window.center()

        super.init(window: window)
        window.delegate = self

        let toolbar = NSToolbar(identifier: "com.skillking.mainToolbar")
        toolbar.delegate = self
        toolbar.displayMode = .iconOnly
        toolbar.allowsUserCustomization = false
        window.toolbar = toolbar
    }

    @available(*, unavailable)
    required init?(coder: NSCoder) {
        fatalError("init(coder:) has not been implemented")
    }

    @objc func toggleInspectorPane(_ sender: Any?) {
        let nextCollapsed = !inspectorItem.isCollapsed
        store.inspectorPresented = !nextCollapsed
        NSAnimationContext.runAnimationGroup { ctx in
            ctx.duration = 0.22
            ctx.allowsImplicitAnimation = true
            inspectorItem.animator().isCollapsed = nextCollapsed
        }
    }

    func windowWillClose(_ notification: Notification) {
        // Keep app running in dock or quit cleanly when last window closes
    }

    // MARK: - NSToolbarDelegate

    func toolbarDefaultItemIdentifiers(_ toolbar: NSToolbar) -> [NSToolbarItem.Identifier] {
        [
            .toggleSidebar,
            .sidebarTrackingSeparator,
            .skTitle,
            .flexibleSpace,
            .skCenterSegment,
            .flexibleSpace,
            .skDetailActions,
            .inspectorTrackingSeparator,
            .skToggleInspector,
        ]
    }

    func toolbarAllowedItemIdentifiers(_ toolbar: NSToolbar) -> [NSToolbarItem.Identifier] {
        toolbarDefaultItemIdentifiers(toolbar)
    }

    func toolbar(
        _ toolbar: NSToolbar,
        itemForItemIdentifier itemIdentifier: NSToolbarItem.Identifier,
        willBeInsertedIntoToolbar flag: Bool
    ) -> NSToolbarItem? {
        switch itemIdentifier {
        case .sidebarTrackingSeparator:
            return NSTrackingSeparatorToolbarItem(
                identifier: .sidebarTrackingSeparator,
                splitView: splitVC.splitView,
                dividerIndex: 0
            )
        case .inspectorTrackingSeparator:
            return NSTrackingSeparatorToolbarItem(
                identifier: .inspectorTrackingSeparator,
                splitView: splitVC.splitView,
                dividerIndex: 1
            )
        case .skTitle:
            let item = NSToolbarItem(itemIdentifier: .skTitle)
            let host = NSHostingView(rootView: ToolbarTitleView(store: store))
            host.sizingOptions = .intrinsicContentSize
            item.view = host
            item.isBordered = false
            return item
        case .skCenterSegment:
            let item = NSToolbarItem(itemIdentifier: .skCenterSegment)
            let host = NSHostingView(rootView: ToolbarCenterSegmentView(store: store))
            host.sizingOptions = .intrinsicContentSize
            item.view = host
            item.isBordered = false
            return item
        case .skDetailActions:
            let item = NSToolbarItem(itemIdentifier: .skDetailActions)
            let host = NSHostingView(rootView: ToolbarDetailActionsView(store: store))
            host.sizingOptions = .intrinsicContentSize
            item.view = host
            item.isBordered = false
            return item
        case .skToggleInspector:
            let item = NSToolbarItem(itemIdentifier: .skToggleInspector)
            item.label = "预览栏"
            item.paletteLabel = "切换预览栏"
            item.toolTip = "显示或隐藏右侧预览栏"
            item.image = NSImage(systemSymbolName: "sidebar.right", accessibilityDescription: "切换预览栏")
            item.target = self
            item.action = #selector(toggleInspectorPane(_:))
            item.isBordered = true
            return item
        default:
            return nil
        }
    }
}
