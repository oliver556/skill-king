import SwiftUI

struct SkeletonBlock: View {
    var width: CGFloat? = nil
    var height: CGFloat = 14
    var cornerRadius: CGFloat = 6
    @State private var pulse = false

    var body: some View {
        RoundedRectangle(cornerRadius: cornerRadius)
            .fill(Color.primary.opacity(pulse ? 0.11 : 0.055))
            .frame(width: width, height: height)
            .frame(maxWidth: width == nil ? .infinity : nil, alignment: .leading)
            .onAppear {
                withAnimation(.easeInOut(duration: 1.05).repeatForever(autoreverses: true)) {
                    pulse = true
                }
            }
    }
}

// MARK: - Overview Skeleton

struct OverviewSkeletonView: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 14), count: 4), spacing: 14) {
                ForEach(0..<4, id: \.self) { _ in
                    VStack(alignment: .leading, spacing: 10) {
                        SkeletonBlock(width: 84, height: 12)
                        SkeletonBlock(width: 52, height: 28, cornerRadius: 8)
                        SkeletonBlock(width: 96, height: 11)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(16)
                    .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 12))
                }
            }

            VStack(alignment: .leading, spacing: 12) {
                SkeletonBlock(width: 140, height: 16)
                ForEach(0..<3, id: \.self) { _ in
                    HStack(spacing: 12) {
                        SkeletonBlock(width: 36, height: 36, cornerRadius: 8)
                        VStack(alignment: .leading, spacing: 6) {
                            SkeletonBlock(width: 160, height: 13)
                            SkeletonBlock(width: 240, height: 11)
                        }
                        Spacer()
                        SkeletonBlock(width: 56, height: 26, cornerRadius: 7)
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 12)
                    .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 11))
                }
            }

            VStack(alignment: .leading, spacing: 12) {
                SkeletonBlock(width: 120, height: 16)
                ForEach(0..<4, id: \.self) { _ in
                    HStack(spacing: 10) {
                        SkeletonBlock(width: 18, height: 18, cornerRadius: 9)
                        SkeletonBlock(width: 130, height: 13)
                        Spacer()
                        SkeletonBlock(width: 52, height: 12)
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 13)
                    .background(.quaternary.opacity(0.35), in: RoundedRectangle(cornerRadius: 11))
                }
            }
        }
    }
}

// MARK: - Skills Skeleton

struct SkillsSkeletonView: View {
    let viewMode: String

    var body: some View {
        ScrollView {
            if viewMode == "grid" {
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 14)], spacing: 14) {
                    ForEach(0..<6, id: \.self) { _ in
                        skillCardSkeleton
                    }
                }
                .padding(20)
            } else {
                VStack(spacing: 14) {
                    ForEach(0..<2, id: \.self) { _ in
                        VStack(spacing: 0) {
                            HStack(spacing: 10) {
                                SkeletonBlock(width: 32, height: 32, cornerRadius: 8)
                                SkeletonBlock(width: 180, height: 14)
                                SkeletonBlock(width: 58, height: 18, cornerRadius: 9)
                                Spacer()
                                SkeletonBlock(width: 16, height: 12)
                            }
                            .padding(.horizontal, 16)
                            .padding(.vertical, 12)
                            .background(Color.primary.opacity(0.045))

                            Divider()

                            VStack(spacing: 8) {
                                ForEach(0..<3, id: \.self) { _ in
                                    HStack(spacing: 12) {
                                        SkeletonBlock(width: 16, height: 16, cornerRadius: 4)
                                        VStack(alignment: .leading, spacing: 6) {
                                            SkeletonBlock(width: 150, height: 13)
                                            SkeletonBlock(height: 11)
                                        }
                                        Spacer(minLength: 20)
                                        HStack(spacing: 6) {
                                            ForEach(0..<6, id: \.self) { _ in
                                                SkeletonBlock(width: 18, height: 18, cornerRadius: 5)
                                            }
                                        }
                                        SkeletonBlock(width: 52, height: 26, cornerRadius: 7)
                                    }
                                    .padding(.horizontal, 14)
                                    .padding(.vertical, 11)
                                }
                            }
                            .padding(8)
                            .background(Color.black.opacity(0.14))
                        }
                        .background(Color.secondary.opacity(0.08))
                        .clipShape(RoundedRectangle(cornerRadius: 14))
                        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
                    }
                }
                .padding(20)
            }
        }
    }

    private var skillCardSkeleton: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 8) {
                SkeletonBlock(width: 16, height: 16, cornerRadius: 4)
                SkeletonBlock(width: 120, height: 14)
                Spacer()
                SkeletonBlock(width: 48, height: 18, cornerRadius: 9)
            }
            VStack(alignment: .leading, spacing: 6) {
                SkeletonBlock(height: 11)
                SkeletonBlock(height: 11)
                SkeletonBlock(width: 160, height: 11)
            }
            Spacer(minLength: 4)
            HStack {
                SkeletonBlock(width: 72, height: 12)
                Spacer()
                SkeletonBlock(width: 54, height: 26, cornerRadius: 7)
            }
        }
        .padding(16)
        .frame(minHeight: 142)
        .background(Color.secondary.opacity(0.09), in: RoundedRectangle(cornerRadius: 12))
        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color.primary.opacity(0.08), lineWidth: 1))
    }
}

struct SkillDocumentSkeletonView: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            SkeletonBlock(width: 120, height: 13)
            SkeletonBlock(width: 220, height: 12)
            SkeletonBlock(height: 11)
            SkeletonBlock(height: 11)
            SkeletonBlock(width: 300, height: 11)
            Spacer().frame(height: 6)
            SkeletonBlock(width: 160, height: 14)
            SkeletonBlock(height: 11)
            SkeletonBlock(height: 11)
            SkeletonBlock(width: 260, height: 11)
            Spacer(minLength: 0)
        }
        .padding(18)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }
}

// MARK: - Plugins Skeleton

struct PluginsSkeletonView: View {
    let viewMode: String

    var body: some View {
        ScrollView {
            if viewMode == "grid" {
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 290), spacing: 14)], spacing: 14) {
                    ForEach(0..<6, id: \.self) { _ in
                        VStack(alignment: .leading, spacing: 12) {
                            HStack(spacing: 10) {
                                SkeletonBlock(width: 28, height: 28, cornerRadius: 7)
                                VStack(alignment: .leading, spacing: 5) {
                                    SkeletonBlock(width: 110, height: 13)
                                    SkeletonBlock(width: 70, height: 10)
                                }
                                Spacer()
                                SkeletonBlock(width: 48, height: 18, cornerRadius: 9)
                            }
                            SkeletonBlock(height: 11)
                            SkeletonBlock(width: 170, height: 11)
                            Spacer(minLength: 2)
                            HStack {
                                SkeletonBlock(width: 56, height: 18, cornerRadius: 9)
                                Spacer()
                                SkeletonBlock(width: 50, height: 24, cornerRadius: 6)
                                SkeletonBlock(width: 50, height: 24, cornerRadius: 6)
                            }
                        }
                        .padding(14)
                        .frame(minHeight: 132)
                        .background(Color.secondary.opacity(0.09), in: RoundedRectangle(cornerRadius: 12))
                        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color.primary.opacity(0.08), lineWidth: 1))
                    }
                }
                .padding(20)
            } else {
                VStack(spacing: 14) {
                    ForEach(0..<2, id: \.self) { _ in
                        VStack(spacing: 0) {
                            HStack(spacing: 12) {
                                SkeletonBlock(width: 34, height: 34, cornerRadius: 8)
                                VStack(alignment: .leading, spacing: 6) {
                                    SkeletonBlock(width: 150, height: 13)
                                    SkeletonBlock(width: 220, height: 11)
                                }
                                Spacer()
                                SkeletonBlock(width: 68, height: 12)
                            }
                            .padding(.horizontal, 16)
                            .padding(.vertical, 12)
                            .background(Color.primary.opacity(0.045))

                            Divider()

                            VStack(spacing: 8) {
                                ForEach(0..<3, id: \.self) { _ in
                                    HStack(spacing: 14) {
                                        SkeletonBlock(width: 30, height: 30, cornerRadius: 7)
                                        VStack(alignment: .leading, spacing: 6) {
                                            SkeletonBlock(width: 130, height: 13)
                                            SkeletonBlock(width: 260, height: 11)
                                        }
                                        Spacer()
                                        SkeletonBlock(width: 84, height: 12)
                                        SkeletonBlock(width: 54, height: 26, cornerRadius: 7)
                                        SkeletonBlock(width: 54, height: 26, cornerRadius: 7)
                                    }
                                    .padding(.horizontal, 14)
                                    .padding(.vertical, 11)
                                }
                            }
                            .padding(8)
                            .background(Color.black.opacity(0.14))
                        }
                        .background(Color.secondary.opacity(0.08))
                        .clipShape(RoundedRectangle(cornerRadius: 14))
                        .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
                    }
                }
                .padding(20)
            }
        }
    }
}

// MARK: - AI Tools Skeleton

struct ToolsSkeletonView: View {
    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack(spacing: 8) {
                    SkeletonBlock(width: 72, height: 22, cornerRadius: 11)
                    SkeletonBlock(width: 72, height: 22, cornerRadius: 11)
                    SkeletonBlock(width: 72, height: 22, cornerRadius: 11)
                    Spacer()
                }
                VStack(spacing: 8) {
                    ForEach(0..<4, id: \.self) { _ in
                        HStack(spacing: 14) {
                            SkeletonBlock(width: 34, height: 34, cornerRadius: 8)
                            VStack(alignment: .leading, spacing: 6) {
                                SkeletonBlock(width: 140, height: 14)
                                SkeletonBlock(width: 240, height: 11)
                            }
                            Spacer()
                            VStack(alignment: .leading, spacing: 5) {
                                SkeletonBlock(width: 120, height: 11)
                                SkeletonBlock(width: 100, height: 11)
                            }
                            SkeletonBlock(width: 60, height: 26, cornerRadius: 7)
                        }
                        .padding(.horizontal, 14)
                        .padding(.vertical, 12)
                    }
                }
                .padding(10)
                .background(Color.secondary.opacity(0.08))
                .clipShape(RoundedRectangle(cornerRadius: 14))
                .overlay(RoundedRectangle(cornerRadius: 14).stroke(Color.secondary.opacity(0.18), lineWidth: 1))
            }
            .padding(20)
        }
    }
}

// MARK: - Marketplace Skeleton

struct MarketplaceSkeletonView: View {
    let viewMode: String

    var body: some View {
        ScrollView {
            if viewMode == "grid" {
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 310), spacing: 14)], spacing: 14) {
                    ForEach(0..<9, id: \.self) { _ in
                        VStack(alignment: .leading, spacing: 12) {
                            HStack(alignment: .top, spacing: 12) {
                                SkeletonBlock(width: 34, height: 34, cornerRadius: 8)
                                VStack(alignment: .leading, spacing: 6) {
                                    SkeletonBlock(width: 120, height: 14)
                                    SkeletonBlock(width: 150, height: 11)
                                }
                                Spacer(minLength: 0)
                            }
                            VStack(alignment: .leading, spacing: 6) {
                                SkeletonBlock(height: 11)
                                SkeletonBlock(height: 11)
                                SkeletonBlock(width: 180, height: 11)
                            }
                            .frame(minHeight: 54, alignment: .topLeading)
                            Divider().opacity(0.35)
                            HStack {
                                SkeletonBlock(width: 78, height: 12)
                                Spacer()
                                SkeletonBlock(width: 56, height: 26, cornerRadius: 7)
                            }
                        }
                        .padding(16)
                        .background(Color.secondary.opacity(0.09), in: RoundedRectangle(cornerRadius: 12))
                        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color.primary.opacity(0.08), lineWidth: 1))
                    }
                }
                .padding(20)
            } else {
                LazyVStack(spacing: 10) {
                    ForEach(0..<6, id: \.self) { _ in
                        HStack(spacing: 14) {
                            SkeletonBlock(width: 32, height: 32, cornerRadius: 8)
                            VStack(alignment: .leading, spacing: 6) {
                                SkeletonBlock(width: 180, height: 13)
                                SkeletonBlock(height: 11)
                            }
                            Spacer(minLength: 16)
                            SkeletonBlock(width: 76, height: 12)
                            SkeletonBlock(width: 56, height: 26, cornerRadius: 7)
                        }
                        .padding(.horizontal, 16)
                        .padding(.vertical, 14)
                        .background(Color.secondary.opacity(0.09), in: RoundedRectangle(cornerRadius: 12))
                        .overlay(RoundedRectangle(cornerRadius: 12).stroke(Color.primary.opacity(0.08), lineWidth: 1))
                    }
                }
                .padding(20)
            }
        }
    }
}

struct MarketplaceDetailSkeletonView: View {
    var body: some View {
        HStack(alignment: .top, spacing: 22) {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 8) {
                    SkeletonBlock(width: 80, height: 14)
                    SkeletonBlock(width: 72, height: 18, cornerRadius: 9)
                }
                SkeletonBlock(width: 240, height: 11)
                SkillDocumentSkeletonView()
                    .background(.quaternary.opacity(0.28), in: RoundedRectangle(cornerRadius: 10))
                    .overlay(RoundedRectangle(cornerRadius: 10).stroke(Color.primary.opacity(0.08), lineWidth: 1))
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)

            VStack(alignment: .leading, spacing: 16) {
                SkeletonBlock(width: 80, height: 14)
                ForEach(0..<3, id: \.self) { _ in
                    SkeletonBlock(height: 36, cornerRadius: 9)
                }
                SkeletonBlock(width: 110, height: 14)
                VStack(spacing: 12) {
                    ForEach(0..<5, id: \.self) { _ in
                        VStack(alignment: .leading, spacing: 5) {
                            SkeletonBlock(width: 70, height: 10)
                            SkeletonBlock(height: 12)
                        }
                    }
                }
                .padding(12)
                .background(.quaternary.opacity(0.25), in: RoundedRectangle(cornerRadius: 10))
            }
            .frame(width: 320)
        }
        .padding(24)
        .frame(maxHeight: .infinity)
    }
}

// MARK: - Logs Skeleton

struct LogsSkeletonView: View {
    let isOperations: Bool

    var body: some View {
        if isOperations {
            VStack(spacing: 0) {
                ForEach(0..<5, id: \.self) { idx in
                    HStack(spacing: 12) {
                        SkeletonBlock(width: 72, height: 20, cornerRadius: 9)
                        SkeletonBlock(height: 13)
                        SkeletonBlock(width: 140, height: 12)
                        SkeletonBlock(width: 54, height: 20, cornerRadius: 9)
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 13)
                    if idx < 4 { Divider().opacity(0.45) }
                }
            }
        } else {
            VStack(alignment: .leading, spacing: 8) {
                ForEach(0..<12, id: \.self) { i in
                    HStack(spacing: 10) {
                        SkeletonBlock(width: 82, height: 11)
                        SkeletonBlock(width: 40, height: 11)
                        SkeletonBlock(width: 70, height: 11)
                        SkeletonBlock(width: i % 2 == 0 ? 320 : 240, height: 11)
                        Spacer(minLength: 0)
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(14)
        }
    }
}
