import SwiftUI

enum SKFont {
    static let pageSection = Font.system(size: 16, weight: .bold)
    static let cardTitle = Font.system(size: 15, weight: .semibold)
    static let rowTitle = Font.system(size: 14, weight: .semibold)
    static let sidebarItem = Font.system(size: 14, weight: .medium)
    static let sidebarHeader = Font.system(size: 12, weight: .semibold)
    static let body = Font.system(size: 13.5)
    static let secondary = Font.system(size: 12.5)
    static let badge = Font.system(size: 11.5, weight: .semibold)
    static let mono = Font.system(size: 12.5, design: .monospaced)
    static let metricValue = Font.system(size: 30, weight: .bold, design: .rounded)
}

struct DetailBreadcrumbBar: View {
    let sectionTitle: String
    let itemTitle: String
    let onBack: () -> Void

    var body: some View {
        HStack(spacing: 8) {
            Button(action: onBack) {
                HStack(spacing: 5) {
                    Image(systemName: "chevron.left")
                        .font(.system(size: 12, weight: .semibold))
                    Text(sectionTitle)
                        .font(SKFont.body.weight(.medium))
                }
                .padding(.horizontal, 10)
                .padding(.vertical, 5)
                .background(.quaternary.opacity(0.6), in: RoundedRectangle(cornerRadius: 7))
            }
            .buttonStyle(.plain)
            .pointingHand()
            .keyboardShortcut(.cancelAction)

            Text("/")
                .font(SKFont.secondary)
                .foregroundStyle(.tertiary)

            Text(itemTitle)
                .font(SKFont.mono)
                .foregroundStyle(.secondary)
                .lineLimit(1)
                .truncationMode(.middle)

            Spacer()
        }
        .padding(.horizontal, 20)
        .padding(.vertical, 10)
    }
}
