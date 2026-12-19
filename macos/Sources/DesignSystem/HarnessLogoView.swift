import AppKit
import SwiftUI

struct HarnessLogoView: View {
    let harnessID: String
    let label: String
    let isEnabled: Bool
    var size: CGFloat = 20
    var showTooltip: Bool = true

    private var filename: String? {
        switch harnessID {
        case "codex": return "codex-logo.svg"
        case "claude_code", "claude": return "claude-code-logo.svg"
        case "cursor": return "cursor-logo.svg"
        case "opencode": return "opencode-logo.svg"
        case "openclaw": return "openclaw-logo.svg"
        case "antigravity": return "antigravity-logo.svg"
        default: return nil
        }
    }

    private var fallbackBrandBadge: (symbol: String, text: String?, color: Color) {
        switch harnessID {
        case "gemini_cli", "gemini":
            return ("sparkles", nil, Color(red: 0.28, green: 0.56, blue: 0.98))
        case "qwen_code":
            return ("chevron.left.forwardslash.chevron.right", "Q", Color(red: 0.45, green: 0.36, blue: 0.96))
        case "windsurf":
            return ("wind", nil, Color(red: 0.08, green: 0.72, blue: 0.65))
        case "vscode":
            return ("chevron.left.forwardslash.chevron.right", nil, Color(red: 0.14, green: 0.55, blue: 0.92))
        case "trae":
            return ("bolt.fill", "T", Color(red: 0.20, green: 0.80, blue: 0.58))
        case "kiro":
            return ("wand.and.stars", "K", Color(red: 0.58, green: 0.40, blue: 0.96))
        default:
            return ("terminal", nil, .secondary)
        }
    }

    @MainActor
    private static var bitmapCache: [String: (enabled: NSImage, disabled: NSImage)] = [:]

    /// Loads the SVG once and pre-rasterizes both enabled (color) and disabled
    /// (desaturated + 34% alpha) bitmaps at crisp Retina resolution.
    /// This avoids per-frame CoreSVG vector rasterization and `.saturation(0)`
    /// Core Animation offscreen filter passes during scrolling.
    @MainActor
    private static func loadBitmaps(for filename: String) -> (enabled: NSImage, disabled: NSImage)? {
        if let cached = bitmapCache[filename] {
            return cached
        }
        let candidates: [String] = [
            Bundle.main.resourceURL?.appendingPathComponent("harness-logos/\(filename)").path,
            Bundle.main.bundleURL.appendingPathComponent("Contents/Resources/harness-logos/\(filename)").path,
            FileManager.default.currentDirectoryPath + "/frontend/src/assets/harness-logos/\(filename)",
        ].compactMap { $0 }

        for path in candidates {
            if let vectorImage = NSImage(contentsOfFile: path),
               let pair = rasterizePair(from: vectorImage, pixelSize: 64) {
                bitmapCache[filename] = pair
                return pair
            }
        }
        return nil
    }

    private static func rasterizePair(from source: NSImage, pixelSize: Int) -> (enabled: NSImage, disabled: NSImage)? {
        let width = pixelSize
        let height = pixelSize
        let bytesPerPixel = 4
        let bytesPerRow = width * bytesPerPixel
        let colorSpace = CGColorSpaceCreateDeviceRGB()
        let bitmapInfo = CGImageAlphaInfo.premultipliedLast.rawValue | CGBitmapInfo.byteOrder32Big.rawValue

        var rgba = [UInt8](repeating: 0, count: bytesPerRow * height)
        let enabledCG: CGImage? = rgba.withUnsafeMutableBytes { rawBuf in
            guard let base = rawBuf.baseAddress,
                  let ctx = CGContext(
                      data: base,
                      width: width,
                      height: height,
                      bitsPerComponent: 8,
                      bytesPerRow: bytesPerRow,
                      space: colorSpace,
                      bitmapInfo: bitmapInfo
                  ) else {
                return nil
            }
            ctx.interpolationQuality = .high
            let srcSize = source.size
            let targetRect: CGRect
            if srcSize.width > 0 && srcSize.height > 0 {
                let scale = min(CGFloat(width) / srcSize.width, CGFloat(height) / srcSize.height)
                let drawW = srcSize.width * scale
                let drawH = srcSize.height * scale
                targetRect = CGRect(
                    x: (CGFloat(width) - drawW) * 0.5,
                    y: (CGFloat(height) - drawH) * 0.5,
                    width: drawW,
                    height: drawH
                )
            } else {
                targetRect = CGRect(x: 0, y: 0, width: width, height: height)
            }

            NSGraphicsContext.saveGraphicsState()
            NSGraphicsContext.current = NSGraphicsContext(cgContext: ctx, flipped: false)
            source.draw(in: targetRect, from: .zero, operation: .sourceOver, fraction: 1.0)
            NSGraphicsContext.restoreGraphicsState()
            return ctx.makeImage()
        }

        guard let enabledCG else { return nil }

        // Pre-bake desaturated + 0.34 alpha bitmap directly on the premultiplied RGBA buffer.
        var grayRGBA = rgba
        let disabledAlphaScale: Float = 0.34
        for offset in stride(from: 0, to: grayRGBA.count, by: 4) {
            let a = grayRGBA[offset + 3]
            if a == 0 { continue }
            let r = Float(grayRGBA[offset])
            let g = Float(grayRGBA[offset + 1])
            let b = Float(grayRGBA[offset + 2])
            // Premultiplied luma scaled by disabled alpha
            let luma = UInt8(min(255, max(0, (0.2126 * r + 0.7152 * g + 0.0722 * b) * disabledAlphaScale + 0.5)))
            let scaledA = UInt8(min(255, max(0, Float(a) * disabledAlphaScale + 0.5)))
            grayRGBA[offset] = luma
            grayRGBA[offset + 1] = luma
            grayRGBA[offset + 2] = luma
            grayRGBA[offset + 3] = scaledA
        }

        let disabledCG: CGImage? = grayRGBA.withUnsafeMutableBytes { rawBuf in
            guard let base = rawBuf.baseAddress,
                  let ctx = CGContext(
                      data: base,
                      width: width,
                      height: height,
                      bitsPerComponent: 8,
                      bytesPerRow: bytesPerRow,
                      space: colorSpace,
                      bitmapInfo: bitmapInfo
                  ) else {
                return nil
            }
            return ctx.makeImage()
        }

        guard let disabledCG else { return nil }

        let logicalSize = NSSize(width: 32, height: 32)
        let enabledNS = NSImage(cgImage: enabledCG, size: logicalSize)
        let disabledNS = NSImage(cgImage: disabledCG, size: logicalSize)
        return (enabledNS, disabledNS)
    }

    var body: some View {
        let iconSize = harnessID == "opencode" ? size * 0.85 : size
        let content = Group {
            if let file = filename, let pair = Self.loadBitmaps(for: file) {
                Image(nsImage: isEnabled ? pair.enabled : pair.disabled)
                    .resizable()
                    .interpolation(.high)
                    .scaledToFit()
            } else {
                let brand = fallbackBrandBadge
                ZStack {
                    RoundedRectangle(cornerRadius: max(5, size * 0.24))
                        .fill(isEnabled ? brand.color.opacity(0.18) : Color.secondary.opacity(0.10))
                    if let text = brand.text {
                        Text(text)
                            .font(.system(size: size * 0.52, weight: .bold, design: .rounded))
                            .foregroundStyle(isEnabled ? brand.color : Color.secondary.opacity(0.55))
                    } else {
                        Image(systemName: brand.symbol)
                            .font(.system(size: size * 0.52, weight: .semibold))
                            .foregroundStyle(isEnabled ? brand.color : Color.secondary.opacity(0.55))
                    }
                }
            }
        }
        .frame(width: iconSize, height: iconSize)
        .frame(width: size, height: size)

        if showTooltip {
            content.help("\(label) · \(isEnabled ? "已启用" : "未启用")")
        } else {
            content
        }
    }
}

struct SourceAvatarView: View {
    let kind: String?
    let repositoryUrl: String?
    var size: CGFloat = 30

    private var githubAvatarURL: URL? {
        guard let raw = repositoryUrl, let url = URL(string: raw),
              let host = url.host?.lowercased(), host == "github.com" || host == "www.github.com" else {
            return nil
        }
        let owner = url.pathComponents.filter { $0 != "/" }.first
        guard let owner, !owner.isEmpty else { return nil }
        return URL(string: "https://github.com/\(owner).png?size=80")
    }

    var body: some View {
        ZStack {
            if let avatarURL = githubAvatarURL {
                AsyncImage(url: avatarURL) { phase in
                    if case .success(let image) = phase {
                        image.resizable().scaledToFill()
                    } else {
                        fallbackIcon
                    }
                }
            } else {
                fallbackIcon
            }
        }
        .frame(width: size, height: size)
        .clipShape(RoundedRectangle(cornerRadius: 8))
        .overlay(
            RoundedRectangle(cornerRadius: 8)
                .stroke(Color.secondary.opacity(0.22), lineWidth: 1)
        )
    }

    private var fallbackIcon: some View {
        let color: Color = {
            switch kind {
            case "plugin": return .purple
            case "custom_group": return .indigo
            case "local_custom": return .teal
            case "external", "discovered_harness": return .orange
            default: return .secondary
            }
        }()
        let symbol: String = {
            switch kind {
            case "plugin": return "shippingbox.fill"
            case "custom_group": return "folder.badge.person.crop"
            case "local_custom": return "sparkles"
            case "discovered_harness": return "tray.full.fill"
            case "external": return "globe"
            default: return "folder.fill"
            }
        }()
        return Image(systemName: symbol)
            .font(.system(size: size * 0.48, weight: .semibold))
            .foregroundStyle(color)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(color.opacity(0.14))
    }
}
