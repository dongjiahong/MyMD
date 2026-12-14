#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

RAW_VER="${1:-}"
if [[ -z "$RAW_VER" ]]; then
  echo "用法: make release v=0.0.1" >&2
  exit 1
fi

VERSION="${RAW_VER#v}"
if [[ ! "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+([-.][0-9A-Za-z.]+)?$ ]]; then
  echo "错误: 版本号格式无效 ($RAW_VER)，示例: 0.0.1 或 v0.1.0" >&2
  exit 1
fi
TAG="v${VERSION}"

# 检查 Git 仓库与工作区
if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "错误: 当前目录不是 Git 仓库，请先初始化并关联远程仓库。" >&2
  exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
  echo "错误: 当前工作区存在未提交的改动，请先提交或暂存后再发布。" >&2
  git status -sb >&2
  exit 1
fi

if git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "错误: Tag ${TAG} 已存在，请更换版本号。" >&2
  exit 1
fi

if ! git remote get-url origin >/dev/null 2>&1; then
  echo "错误: 尚未配置 git origin 远程仓库，请先执行: git remote add origin <repo-url>" >&2
  exit 1
fi

# 检查 gh CLI
export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
if ! command -v gh >/dev/null 2>&1; then
  echo "错误: 未检测到 GitHub CLI (gh)，请先安装: brew install gh" >&2
  exit 1
fi
if ! gh auth status >/dev/null 2>&1; then
  echo "错误: GitHub CLI 未登录，请先执行: gh auth login" >&2
  exit 1
fi

# 1. 更新 mygo.json 版本号
echo "==> 更新 mygo.json 版本号为 ${VERSION}..."
python3 - "$VERSION" <<'PY'
import json, sys
ver = sys.argv[1]
with open("mygo.json", "r", encoding="utf-8") as f:
    data = json.load(f)
data["version"] = ver
with open("mygo.json", "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2, ensure_ascii=False)
    f.write("\n")
PY

# 2. 运行静态检查与测试
echo "==> 运行静态检查与单元测试..."
GO_BIN="${GO:-/usr/local/go/bin/go}"
if [[ ! -x "$GO_BIN" ]]; then
  GO_BIN="$(command -v go)"
fi
export CGO_ENABLED=0
export GOTOOLCHAIN=local
if [[ -d "$ROOT_DIR/.gomodcache" ]]; then
  export GOMODCACHE="$ROOT_DIR/.gomodcache"
fi
"$GO_BIN" vet ./cmd/... ./internal/app/... ./internal/editor/...
"$GO_BIN" test ./internal/app

# 3. 提交版本改动并打 Tag
if [[ -n "$(git status --porcelain mygo.json)" ]]; then
  git add mygo.json
  git commit -m "chore: 发布 ${TAG}"
fi
git tag -a "$TAG" -m "Release ${TAG}"

# 4. 构建 Apple Silicon (arm64) 与 Intel (amd64) 安装包
echo "==> 构建双架构发布产物 (${TAG})..."
rm -rf "$ROOT_DIR/dist"
"$ROOT_DIR/scripts/bundle.sh" --version "$VERSION" --arch arm64 --zip --dmg
"$ROOT_DIR/scripts/bundle.sh" --version "$VERSION" --arch amd64 --zip --dmg

(
  cd "$ROOT_DIR/dist"
  shasum -a 256 MyMD-"${TAG}"-darwin-*.zip MyMD-"${TAG}"-darwin-*.dmg > SHA256SUMS.txt
)

# 5. 推送代码与 Tag 到 GitHub
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
echo "==> 推送分支 ${BRANCH} 与标签 ${TAG} 到 origin..."
git push origin "$BRANCH"
git push origin "$TAG"

# 6. 发布 GitHub Release
echo "==> 创建 GitHub Release ${TAG}..."
gh release create "$TAG" \
  "$ROOT_DIR/dist/MyMD-${TAG}-darwin-arm64.dmg" \
  "$ROOT_DIR/dist/MyMD-${TAG}-darwin-arm64.zip" \
  "$ROOT_DIR/dist/MyMD-${TAG}-darwin-amd64.dmg" \
  "$ROOT_DIR/dist/MyMD-${TAG}-darwin-amd64.zip" \
  "$ROOT_DIR/dist/SHA256SUMS.txt" \
  --title "MyMD ${TAG}" \
  --generate-notes

echo "==> 发布完成！GitHub Release ${TAG} 已上线。"
