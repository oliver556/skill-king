import AppKit
import SkillKingCore
import SwiftUI

@MainActor
final class SkillKingAppDelegate: NSObject, NSApplicationDelegate {
    let store = AppStore()
    private var mainWindowController: MainSplitWindowController?

    func applicationDidFinishLaunching(_ notification: Notification) {
        PointingHandCursor.installGlobalControlCursor()
        NSApp.setActivationPolicy(.regular)
        let controller = MainSplitWindowController(store: store)
        self.mainWindowController = controller
        controller.showWindow(nil)
        controller.window?.makeKeyAndOrderFront(nil)
        NSApp.activate(ignoringOtherApps: true)
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        if !flag {
            mainWindowController?.showWindow(nil)
        }
        return true
    }

    func applicationWillTerminate(_ notification: Notification) {
        store.shutdown()
    }
}

@main
struct SkillKingApp: App {
    @NSApplicationDelegateAdaptor(SkillKingAppDelegate.self) private var delegate

    var body: some Scene {
        Settings {
            SettingsView(store: delegate.store)
        }
        .commands {
            CommandGroup(replacing: .newItem) {}
            CommandMenu("Skill King") {
                Button("命令面板") {
                    delegate.store.commandPalettePresented = true
                }
                .keyboardShortcut("k", modifiers: .command)

                Button("重新扫描本机") {
                    Task { await delegate.store.rescanAll() }
                }
                .keyboardShortcut("r", modifiers: .command)
                Button("偏好设置") {
                    delegate.store.openSettings()
                }
                .keyboardShortcut(",", modifiers: .command)
            }
            CommandGroup(replacing: .appSettings) {
                Button("设置…") {
                    delegate.store.openSettings()
                }
                .keyboardShortcut(",", modifiers: .command)
            }
        }
    }
}
