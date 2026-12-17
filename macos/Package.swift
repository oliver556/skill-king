// swift-tools-version: 6.2
import PackageDescription

let package = Package(
    name: "SkillKingMacOS",
    platforms: [
        .macOS(.v26),
    ],
    products: [
        .library(name: "SkillKingCore", targets: ["SkillKingCore"]),
        .executable(name: "SkillKing", targets: ["SkillKing"]),
    ],
    targets: [
        .target(
            name: "SkillKingCore",
            path: "Sources/Core"
        ),
        .executableTarget(
            name: "SkillKing",
            dependencies: ["SkillKingCore"],
            path: "Sources",
            exclude: ["Core"]
        ),
        .testTarget(
            name: "SkillKingTests",
            dependencies: ["SkillKingCore"],
            path: "Tests/SkillKingTests"
        ),
    ]
)
