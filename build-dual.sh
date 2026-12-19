#!/usr/bin/env bash
# 一键打包 Windows x64 双版本：未授权限时版（水印 + 10 秒自动关闭）与正常版（无水印、不自动关闭）
set -euo pipefail
cd "$(dirname "$0")"

APP_NAME="霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统"
OUT_DIR="build/bin"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

build_one() {
  local output_name="$1"
  local ldflags="$2"
  wails build -clean -platform windows/amd64 -ldflags "$ldflags" -skipbindings
  rm -rf build/generated
  mv "$OUT_DIR/$APP_NAME.exe" "$STAGE_DIR/$output_name.exe"
}

build_one "${APP_NAME}_未授权限时版" "-s -w"
build_one "${APP_NAME}_正常版" "-s -w -X main.buildVariant=normal"

# 第二次 -clean 会清空 build/bin，因此最后统一放回两个产物。
rm -rf "$OUT_DIR"
mkdir -p "$OUT_DIR"
mv "$STAGE_DIR"/*.exe "$OUT_DIR"/

ls -lh "$OUT_DIR"/*.exe
sha256sum "$OUT_DIR"/*.exe
