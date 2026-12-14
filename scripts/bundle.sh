#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="MyMD"
BUNDLE_ID="com.mymd.editor"
GO_BIN="${GO:-/usr/local/go/bin/go}"
if [[ ! -x "$GO_BIN" ]]; then
  GO_BIN="$(command -v go)"
fi

VERSION="${VERSION:-$(sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -n1)}"
VERSION="${VERSION:-0.1.0}"
COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo 'none')"
BUILD_DATE="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"

HOST_ARCH="$(uname -m)"
case "$HOST_ARCH" in
  arm64|aarch64) DEFAULT_ARCH="arm64" ;;
  x86_64|amd64)  DEFAULT_ARCH="amd64" ;;
  *)             DEFAULT_ARCH="arm64" ;;
esac

ARCH="${ARCH:-$DEFAULT_ARCH}"
MAKE_DMG=0
MAKE_ZIP=0
OUT_DIR="$ROOT_DIR/dist"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --arch)    ARCH="$2"; shift 2 ;;
    --version) VERSION="$2"; shift 2 ;;
    --dmg)     MAKE_DMG=1; shift ;;
    --zip)     MAKE_ZIP=1; shift ;;
    *)         echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

export CGO_ENABLED=0
export GOTOOLCHAIN=local
if [[ -d "$ROOT_DIR/.gomodcache" ]]; then
  export GOMODCACHE="$ROOT_DIR/.gomodcache"
fi

APP_BUNDLE="$OUT_DIR/${APP_NAME}.app"
CONTENTS="$APP_BUNDLE/Contents"
MACOS_DIR="$CONTENTS/MacOS"
RES_DIR="$CONTENTS/Resources"

mkdir -p "$OUT_DIR"
rm -rf "$APP_BUNDLE"
mkdir -p "$MACOS_DIR" "$RES_DIR"

LDFLAGS="-s -w -X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}"

echo "==> 编译 ${APP_NAME} v${VERSION} (darwin/${ARCH})..."
GOOS=darwin GOARCH="$ARCH" "$GO_BIN" build -ldflags="$LDFLAGS" -o "$MACOS_DIR/$APP_NAME" ./cmd/mymd

echo "==> 写入应用资源与 Info.plist..."
if [[ -f "$ROOT_DIR/resources/icon.icns" ]]; then
  cp "$ROOT_DIR/resources/icon.icns" "$RES_DIR/icon.icns"
fi
if [[ -f "$ROOT_DIR/LICENSE-ARCMD" ]]; then
  cp "$ROOT_DIR/LICENSE-ARCMD" "$RES_DIR/LICENSE-ARCMD"
fi
if [[ -d "$ROOT_DIR/third_party" ]]; then
  cp -R "$ROOT_DIR/third_party" "$RES_DIR/third_party"
fi

cat > "$CONTENTS/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>${APP_NAME}</string>
  <key>CFBundleExecutable</key>
  <string>${APP_NAME}</string>
  <key>CFBundleIconFile</key>
  <string>icon</string>
  <key>CFBundleIdentifier</key>
  <string>${BUNDLE_ID}</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>${APP_NAME}</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>${VERSION}</string>
  <key>CFBundleVersion</key>
  <string>${VERSION}</string>
  <key>LSMinimumSystemVersion</key>
  <string>12.0</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSSupportsAutomaticGraphicsSwitching</key>
  <true/>
  <key>CFBundleDocumentTypes</key>
  <array>
    <dict>
      <key>CFBundleTypeName</key>
      <string>Markdown Document</string>
      <key>CFBundleTypeRole</key>
      <string>Editor</string>
      <key>LSHandlerRank</key>
      <string>Alternate</string>
      <key>CFBundleTypeExtensions</key>
      <array>
        <string>md</string>
        <string>markdown</string>
        <string>mdx</string>
      </array>
      <key>LSItemContentTypes</key>
      <array>
        <string>net.daringfireball.markdown</string>
        <string>public.plain-text</string>
      </array>
    </dict>
  </array>
</dict>
</plist>
EOF

if command -v codesign >/dev/null 2>&1; then
  echo "==> 执行本地临时签名 (ad-hoc codesign)..."
  codesign --force --deep --sign - "$APP_BUNDLE" >/dev/null 2>&1 || true
fi

echo "==> 已生成: $APP_BUNDLE"

if [[ "$MAKE_ZIP" -eq 1 ]]; then
  ZIP_PATH="$OUT_DIR/${APP_NAME}-v${VERSION}-darwin-${ARCH}.zip"
  rm -f "$ZIP_PATH"
  echo "==> 打包 ZIP: $ZIP_PATH"
  ditto -c -k --sequesterRsrc --keepParent "$APP_BUNDLE" "$ZIP_PATH"
fi

if [[ "$MAKE_DMG" -eq 1 ]]; then
  DMG_PATH="$OUT_DIR/${APP_NAME}-v${VERSION}-darwin-${ARCH}.dmg"
  STAGE_DIR="$(mktemp -d)"
  trap 'rm -rf "$STAGE_DIR"' EXIT
  cp -R "$APP_BUNDLE" "$STAGE_DIR/"
  ln -s /Applications "$STAGE_DIR/Applications"
  rm -f "$DMG_PATH"
  echo "==> 打包 DMG: $DMG_PATH"
  hdiutil create -volname "$APP_NAME" -srcfolder "$STAGE_DIR" -ov -format UDZO "$DMG_PATH" >/dev/null
fi
