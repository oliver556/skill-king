#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/../.." && pwd)"
OUT_DIR="${ROOT_DIR}/output/macos"
APP_BUNDLE="${OUT_DIR}/SkillKing.app"

mkdir -p "${APP_BUNDLE}/Contents/MacOS" "${APP_BUNDLE}/Contents/Helpers" "${APP_BUNDLE}/Contents/Resources/harness-logos"

echo "[1/3] Building Go Core sidecar binary..."
(cd "${ROOT_DIR}" && go build -o "${APP_BUNDLE}/Contents/Helpers/skill-king-core" ./cmd/skill-king)

echo "[2/3] Building SwiftUI macOS app..."
(cd "${ROOT_DIR}/macos" && swift build -c release)
cp "${ROOT_DIR}/macos/.build/release/SkillKing" "${APP_BUNDLE}/Contents/MacOS/SkillKing"
cp "${ROOT_DIR}"/frontend/src/assets/harness-logos/*.svg "${APP_BUNDLE}/Contents/Resources/harness-logos/"

echo "[3/3] Writing Info.plist..."
cat > "${APP_BUNDLE}/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key>
    <string>zh_CN</string>
    <key>CFBundleExecutable</key>
    <string>SkillKing</string>
    <key>CFBundleIdentifier</key>
    <string>com.skillking.macos</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>CFBundleName</key>
    <string>Skill King</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>0.1.0</string>
    <key>CFBundleVersion</key>
    <string>1</string>
    <key>LSMinimumSystemVersion</key>
    <string>26.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
PLIST

echo "Done: ${APP_BUNDLE}"
