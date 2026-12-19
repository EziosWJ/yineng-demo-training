package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIndexHTMLStaysUntouchedInEmbeddedAssets(t *testing.T) {
	index, err := assets.ReadFile("frontend/dist/index.html")
	if err != nil {
		t.Fatalf("read embedded index.html: %v", err)
	}
	html := string(index)
	for _, forbidden := range []string{"wds-app-loading", "wds-wm-host", "wds-shell-runtime", "wds-btn-fullscreen"} {
		if strings.Contains(html, forbidden) {
			t.Errorf("embedded index.html should not contain injected marker %q", forbidden)
		}
	}
	if !strings.Contains(html, "https://cdn.tailwindcss.com/3.4.17") {
		t.Errorf("embedded index.html should remain byte-identical to the source HTML (CDN reference missing)")
	}
}

func TestDesktopShellMiddleware(t *testing.T) {
	shell, err := newDesktopShell()
	if err != nil {
		t.Fatalf("newDesktopShell: %v", err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			index, readErr := assets.ReadFile("frontend/dist/index.html")
			if readErr != nil {
				t.Errorf("read embedded index.html: %v", readErr)
				http.Error(w, "missing index", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(index)
			return
		}
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte("/* vendor asset */"))
	})

	server := httptest.NewServer(shell.middleware(next))
	defer server.Close()

	resp, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	body := string(raw)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}

	mustContain := []string{
		`<script src="vendor/tailwindcss-3.4.17.js"></script>`,
		`<script src="vendor/three-r128.min.js"></script>`,
		`<script src="vendor/lucide-0.460.0.min.js"></script>`,
		`@import url('vendor/fonts.css');`,
		`id="wds-shell-style"`,
		`id="wds-app-loading"`,
		`id="wds-exit-modal"`,
		`id="wds-btn-fullscreen"`,
		`id="wds-btn-exit-app"`,
		`id="wds-shell-runtime"`,
		`attachShadow({ mode: 'closed' })`,
		`"watermark":true`,
		`"title":"未授权版本"`,
		`"subtitle":"请付费开通使用"`,
		`"opacity":0.3`,
		`"tileWidth":420`,
		`"tileHeight":260`,
		// 加载界面仍保留公司全称，并提示未授权版本自动关闭
		`霍州煤电集团亿能电气股份有限公司`,
		`本地离线运行 · 未授权版本 · 打开 10 秒后自动关闭`,
		`id="side-panel"`,
		`buildHDREnvironment('factory')`,
	}
	for _, want := range mustContain {
		if !strings.Contains(body, want) {
			t.Errorf("injected HTML missing %q", want)
		}
	}

	for _, unwanted := range []string{
		"https://cdn.tailwindcss.com",
		"https://cdnjs.cloudflare.com",
		"https://unpkg.com/lucide",
		"fonts.googleapis.com",
		"__WDS_CONFIG__",
		"客户验收专用 · 严禁复制传播",
		`"customer"`,
		`"watermark":false`,
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("injected HTML still contains external/placeholder reference %q", unwanted)
		}
	}

	// 注入的桌面外壳脚本必须位于原应用初始化脚本之后执行。
	initIndex := strings.Index(body, `buildHDREnvironment('factory');`)
	shellIndex := strings.Index(body, `id="wds-shell-runtime"`)
	if initIndex < 0 || shellIndex < 0 || shellIndex < initIndex {
		t.Errorf("shell runtime must be injected after the original application script")
	}

	// 注入只能发生一次（幂等性由中间件每次只处理原始 index 保证）。
	if strings.Count(body, `id="wds-shell-runtime"`) != 1 {
		t.Errorf("shell runtime injected more than once")
	}

	cssResp, err := http.Get(server.URL + "/vendor/fonts.css")
	if err != nil {
		t.Fatalf("GET vendor asset: %v", err)
	}
	defer cssResp.Body.Close()
	cssBody, _ := io.ReadAll(cssResp.Body)
	if string(cssBody) != "/* vendor asset */" {
		t.Errorf("non-index asset should pass through untouched, got %q", string(cssBody))
	}
}

func TestNormalVariantShell(t *testing.T) {
	previous := buildVariant
	buildVariant = variantNormal
	t.Cleanup(func() { buildVariant = previous })

	if watermarkEnabled() {
		t.Fatal("normal variant should disable watermark")
	}
	if d := autoQuitDuration(); d != 0 {
		t.Fatalf("normal variant autoQuitDuration = %v, want 0", d)
	}
	if got := loadingMetaText(); got != "本地离线运行 · 正常版" {
		t.Fatalf("normal variant loadingMetaText = %q", got)
	}

	shell, err := newDesktopShell()
	if err != nil {
		t.Fatalf("newDesktopShell: %v", err)
	}
	if !strings.Contains(shell.runtimeTag, `"watermark":false`) {
		t.Error("normal variant runtime config should contain watermark:false")
	}
	if strings.Contains(shell.runtimeTag, `"watermark":true`) {
		t.Error("normal variant runtime config should not contain watermark:true")
	}
	if strings.Contains(shell.bodyMarkup, "未授权版本") || strings.Contains(shell.bodyMarkup, "打开 10 秒后自动关闭") {
		t.Error("normal variant loading overlay should not mention unauthorized/auto-close")
	}
	if !strings.Contains(shell.bodyMarkup, "本地离线运行 · 正常版") {
		t.Error("normal variant loading overlay should show 本地离线运行 · 正常版")
	}
}

func TestUnauthorizedVariantTiming(t *testing.T) {
	previous := buildVariant
	buildVariant = variantUnauth
	t.Cleanup(func() { buildVariant = previous })

	if !watermarkEnabled() {
		t.Fatal("unauth variant should enable watermark")
	}
	if d := autoQuitDuration(); d != 10*time.Second {
		t.Fatalf("unauth variant autoQuitDuration = %v, want 10s", d)
	}
	if got := loadingMetaText(); got != "本地离线运行 · 未授权版本 · 打开 10 秒后自动关闭" {
		t.Fatalf("unauth variant loadingMetaText = %q", got)
	}
}
