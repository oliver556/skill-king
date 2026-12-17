import AppKit
import ObjectiveC.runtime
import SwiftUI

enum PointingHandCursor {
    @MainActor
    private static var installed = false

    /// Globally adds pointing-hand cursor rects to clickable AppKit controls
    /// (NSButton, NSSegmentedControl, NSPopUpButton, NSSwitch), including toolbar buttons.
    @MainActor
    static func installGlobalControlCursor() {
        guard !installed else { return }
        installed = true

        let originalSelector = #selector(NSView.resetCursorRects)
        let swizzledSelector = #selector(NSControl.sk_resetCursorRects)

        guard let swizzledMethod = class_getInstanceMethod(NSControl.self, swizzledSelector),
              let originalMethod = class_getInstanceMethod(NSControl.self, originalSelector) else {
            return
        }

        let added = class_addMethod(
            NSControl.self,
            originalSelector,
            method_getImplementation(swizzledMethod),
            method_getTypeEncoding(swizzledMethod)
        )
        if added {
            class_replaceMethod(
                NSControl.self,
                swizzledSelector,
                method_getImplementation(originalMethod),
                method_getTypeEncoding(originalMethod)
            )
        } else {
            method_exchangeImplementations(originalMethod, swizzledMethod)
        }
    }
}

private extension NSControl {
    @objc func sk_resetCursorRects() {
        self.sk_resetCursorRects()
        guard self.isEnabled else { return }
        if self is NSButton || self is NSSegmentedControl || self is NSPopUpButton || self is NSSwitch {
            addCursorRect(bounds, cursor: .pointingHand)
        }
    }
}

extension View {
    /// Applies the macOS pointing-hand cursor (`.link`) to clickable SwiftUI views.
    func pointingHand(_ active: Bool = true) -> some View {
        pointerStyle(active ? .link : .default)
    }
}
