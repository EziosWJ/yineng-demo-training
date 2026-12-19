package main

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const (
	// appCompany 用于加载界面副标题；知识产权水印不再显示公司名。
	appCompany = "霍州煤电集团亿能电气股份有限公司"

	watermarkTitle      = "未授权版本"
	watermarkSubtitle   = "请付费开通使用"
	watermarkOpacity    = 0.30
	watermarkTileWidth  = 420
	watermarkTileHeight = 260
	loadingMinMs        = 1900
)

//go:embed desktop/shell.css desktop/shell.js desktop/logo.png
var desktopShellAssets embed.FS

type shellConfig struct {
	Watermark    bool    `json:"watermark"`
	Title        string  `json:"title"`
	Subtitle     string  `json:"subtitle"`
	Opacity      float64 `json:"opacity"`
	TileWidth    int     `json:"tileWidth"`
	TileHeight   int     `json:"tileHeight"`
	LoadingMinMs int     `json:"loadingMinMs"`
}

type desktopShell struct {
	styleTag       string
	bodyMarkup     string
	headerControls string
	runtimeTag     string
}

var (
	reTailwindScript = regexp.MustCompile(`(?i)<script\s+src=["']https://cdn\.tailwindcss\.com[^"']*["']\s*></script>`)
	reThreeScript    = regexp.MustCompile(`(?i)<script\s+src=["']https://cdnjs\.cloudflare\.com/ajax/libs/three\.js/[^"']*["']\s*></script>`)
	reLucideScript   = regexp.MustCompile(`(?i)<script\s+src=["']https://unpkg\.com/lucide@[^"']*["']\s*></script>`)
	reGoogleFonts    = regexp.MustCompile(`@import\s+url\(["']https://fonts\.googleapis\.com/css2\?family=Inter[^)]*\)\s*;`)
	reHTMLTitle      = regexp.MustCompile(`(?is)<title>.*?</title>`)
	reBodyOpen       = regexp.MustCompile(`(?is)<body[^>]*>`)
	rePanelToggleBtn = regexp.MustCompile(`(?s)<button\s+id="btn-toggle-panel".*?</button>`)
)

// newDesktopShell 读取内嵌的桌面外壳资源，生成每次启动时的注入内容。
// 源 index.html 不需要包含任何 Wails 专属代码。
func newDesktopShell() (*desktopShell, error) {
	css, err := desktopShellAssets.ReadFile("desktop/shell.css")
	if err != nil {
		return nil, fmt.Errorf("read desktop/shell.css: %w", err)
	}
	jsTemplate, err := desktopShellAssets.ReadFile("desktop/shell.js")
	if err != nil {
		return nil, fmt.Errorf("read desktop/shell.js: %w", err)
	}
	logoPNG, err := desktopShellAssets.ReadFile("desktop/logo.png")
	if err != nil {
		return nil, fmt.Errorf("read desktop/logo.png: %w", err)
	}

	cfg := buildShellConfig()
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("encode shell config: %w", err)
	}
	script := strings.Replace(string(jsTemplate), "__WDS_CONFIG__", string(cfgJSON), 1)
	if strings.Contains(script, "__WDS_CONFIG__") {
		return nil, fmt.Errorf("desktop/shell.js is missing the config placeholder")
	}

	logoURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(logoPNG)
	companyHTML := html.EscapeString(appCompany)

	bodyMarkup := `
  <!-- Wails desktop shell: startup loading overlay -->
  <div id="wds-app-loading" class="wds-loading" role="status" aria-live="polite">
    <div class="wds-loading__inner">
      <div class="wds-loading__logo">
        <img src="` + logoURI + `" alt="山西焦煤" />
      </div>
      <div class="wds-loading__eyebrow">SHANXI COKING COAL · YINENG ELECTRIC</div>
      <div class="wds-loading__title">矿用高压真空配电装置三维仿真实训系统</div>
      <div class="wds-loading__sub">` + companyHTML + `</div>
      <div class="wds-loading__bar"><div id="wds-app-loading-fill" class="wds-loading__fill"></div></div>
      <div class="wds-loading__status"><span class="wds-loading__spinner" aria-hidden="true"></span><span id="wds-app-loading-text">正在加载离线资源…</span></div>
    </div>
    <div class="wds-loading__meta">` + html.EscapeString(loadingMetaText()) + `</div>
  </div>

  <!-- Wails desktop shell: exit confirmation modal -->
  <div id="wds-exit-modal" class="wds-modal-backdrop" hidden>
    <div class="wds-modal" role="dialog" aria-modal="true" aria-labelledby="wds-exit-title">
      <div class="wds-modal__row">
        <div class="wds-modal__icon"><i data-lucide="triangle-alert" aria-hidden="true"></i></div>
        <div>
          <h3 id="wds-exit-title" class="wds-modal__title">确认退出实训系统？</h3>
          <p class="wds-modal__desc">退出后将结束当前仿真实训，未保存的操作状态会被清空。</p>
        </div>
      </div>
      <div class="wds-modal__actions">
        <button id="wds-exit-cancel" type="button" class="wds-modal-btn wds-modal-btn--cancel">取消</button>
        <button id="wds-exit-confirm" type="button" class="wds-modal-btn wds-modal-btn--confirm">退出应用</button>
      </div>
    </div>
  </div>`

	headerControls := `      <div class="hidden h-5 w-px bg-slate-700/80 sm:block"></div>
      <button id="wds-btn-fullscreen" type="button" title="进入全屏 (F11)" aria-label="切换全屏" class="ind-btn p-1.5 rounded-sm">
        <span id="wds-icon-fs-enter" class="inline-flex"><i data-lucide="maximize" class="w-3.5 h-3.5"></i></span>
        <span id="wds-icon-fs-exit" class="hidden"><i data-lucide="minimize" class="w-3.5 h-3.5"></i></span>
      </button>
      <button id="wds-btn-exit-app" type="button" title="退出应用" aria-label="退出应用" class="ind-btn ind-btn-danger px-2 py-1 rounded-sm text-[11px] font-medium flex items-center gap-1">
        <i data-lucide="power" class="w-3.5 h-3.5"></i>
        <span>退出</span>
      </button>`

	return &desktopShell{
		styleTag:       "  <style id=\"wds-shell-style\">\n" + string(css) + "\n  </style>\n",
		bodyMarkup:     bodyMarkup,
		headerControls: headerControls,
		runtimeTag:     "  <script id=\"wds-shell-runtime\">\n" + script + "\n  </script>\n",
	}, nil
}

func buildShellConfig() shellConfig {
	return shellConfig{
		Watermark:    watermarkEnabled(),
		Title:        watermarkTitle,
		Subtitle:     watermarkSubtitle,
		Opacity:      watermarkOpacity,
		TileWidth:    watermarkTileWidth,
		TileHeight:   watermarkTileHeight,
		LoadingMinMs: loadingMinMs,
	}
}

// middleware 拦截 index.html 响应并在 Go 层完成离线资源改写与桌面外壳注入；
// 其余静态资源直接交给 Wails 默认 AssetHandler。
func (d *desktopShell) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !isHTMLDocumentPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		buffered := &bufferedResponseWriter{header: make(http.Header)}
		next.ServeHTTP(buffered, r)

		status := buffered.status
		if status == 0 {
			status = http.StatusOK
		}
		body := buffered.body.Bytes()
		if status == http.StatusOK && strings.Contains(strings.ToLower(buffered.header.Get("Content-Type")), "text/html") {
			body = d.transform(body)
			buffered.header.Set("Content-Type", "text/html; charset=utf-8")
			buffered.header.Set("Content-Length", strconv.Itoa(len(body)))
		}

		for key, values := range buffered.header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(status)
		if len(body) > 0 {
			_, _ = w.Write(body)
		}
	})
}

// transform 将源 HTML 转换为可离线运行的桌面版响应：
//  1. CDN 依赖改写为本地 frontend/dist/vendor/ 路径
//  2. 注入桌面外壳样式、加载界面、退出确认框、全屏/退出按钮与水印运行时
func (d *desktopShell) transform(raw []byte) []byte {
	s := string(raw)

	s = reTailwindScript.ReplaceAllString(s, `<script src="vendor/tailwindcss-3.4.17.js"></script>`)
	s = reThreeScript.ReplaceAllString(s, `<script src="vendor/three-r128.min.js"></script>`)
	s = reLucideScript.ReplaceAllString(s, `<script src="vendor/lucide-0.460.0.min.js"></script>`)
	s = reGoogleFonts.ReplaceAllString(s, `@import url('vendor/fonts.css');`)
	s = reHTMLTitle.ReplaceAllString(s, "<title>"+html.EscapeString(appTitle)+"</title>")

	if idx := indexFold(s, "</head>"); idx >= 0 {
		s = s[:idx] + d.styleTag + s[idx:]
	} else {
		s = d.styleTag + s
	}

	if loc := reBodyOpen.FindStringIndex(s); loc != nil {
		s = s[:loc[1]] + d.bodyMarkup + s[loc[1]:]
	} else {
		s = d.bodyMarkup + s
	}

	if loc := rePanelToggleBtn.FindStringIndex(s); loc != nil {
		s = s[:loc[1]] + "\n" + d.headerControls + s[loc[1]:]
	}

	if idx := lastIndexFold(s, "</body>"); idx >= 0 {
		s = s[:idx] + d.runtimeTag + s[idx:]
	} else {
		s += d.runtimeTag
	}

	return []byte(s)
}

func isHTMLDocumentPath(requestPath string) bool {
	p := strings.ToLower(requestPath)
	return p == "" || p == "/" || strings.HasSuffix(p, "/") || p == "/index.html" || strings.HasSuffix(p, "/index.html")
}

func indexFold(s, needle string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(needle))
}

func lastIndexFold(s, needle string) int {
	return strings.LastIndex(strings.ToLower(s), strings.ToLower(needle))
}

// bufferedResponseWriter 暂存 index.html 响应，以便在写回浏览器前完成注入。
type bufferedResponseWriter struct {
	header      http.Header
	status      int
	wroteHeader bool
	body        bytes.Buffer
}

func (b *bufferedResponseWriter) Header() http.Header {
	return b.header
}

func (b *bufferedResponseWriter) WriteHeader(statusCode int) {
	if b.wroteHeader {
		return
	}
	b.status = statusCode
	b.wroteHeader = true
}

func (b *bufferedResponseWriter) Write(p []byte) (int, error) {
	if !b.wroteHeader {
		b.WriteHeader(http.StatusOK)
	}
	return b.body.Write(p)
}
