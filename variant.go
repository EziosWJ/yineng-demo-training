package main

import "time"

// buildVariant 决定打包出的版本，可在构建时通过
//
//	-ldflags "-X main.buildVariant=normal"
//
// 切换为正常版；不传时默认 "unauth"（未授权限时版），避免误打无保护版本。
var buildVariant = "unauth"

const (
	variantUnauth = "unauth"
	variantNormal = "normal"
)

// isNormalVariant 判断是否为正常版（无水印、不自动关闭）。
func isNormalVariant() bool {
	return buildVariant == variantNormal
}

// watermarkEnabled 仅在未授权版开启知识产权水印。
func watermarkEnabled() bool {
	return !isNormalVariant()
}

// autoQuitDuration 返回窗口就绪后的自动关闭时限；正常版返回 0（不自动关闭）。
func autoQuitDuration() time.Duration {
	if isNormalVariant() {
		return 0
	}
	return 10 * time.Second
}

// loadingMetaText 返回加载界面底部提示，按版本区分。
func loadingMetaText() string {
	if isNormalVariant() {
		return "本地离线运行 · 正常版"
	}
	return "本地离线运行 · 未授权版本 · 打开 10 秒后自动关闭"
}
