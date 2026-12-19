# 霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统

基于 **Wails v2** 的单文件桌面端封装。源 HTML 保持原样不改，桌面外壳（离线资源改写、启动加载界面、全屏/退出入口、知识产权水印）全部在 Go 层的 `AssetServer.Middleware` 中运行时注入。所有静态资源通过 `go:embed` 打进可执行文件，**不需要 Node.js / npm / Vite，不需要安装，也没有 `package.json`**。

## 最终产物（双版本）

```
build/bin/霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统_未授权限时版.exe
build/bin/霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统_正常版.exe
```

| 版本 | 水印 | 自动关闭 | 加载页底部提示 |
| --- | --- | --- | --- |
| 未授权限时版（默认） | 有（两行高密度水印） | 窗口就绪后 10 秒 | 本地离线运行 · 未授权版本 · 打开 10 秒后自动关闭 |
| 正常版 | 无 | 不自动关闭 | 本地离线运行 · 正常版 |

两个版本共用同一套源 HTML、离线资源、加载层、全屏/退出入口与图标，仅通过构建参数切换。两个版本都不修改源 HTML。

- 目标平台：Windows x64（GUI 子系统，无控制台窗口）
- 运行要求：Windows 10 / 11（系统自带 Microsoft Edge WebView2 Runtime）
- 应用图标：`build/appicon.png`（取自 HTML 内嵌的焦煤 Logo），打包时自动生成 `build/windows/icon.ico`

## 目录结构

```
desktop-app/
├── main.go                       # Wails 入口、窗口配置、go:embed 静态资源、挂载中间件
├── app.go                        # 绑定给前端的原生能力：全屏切换、退出应用
├── variant.go                    # 构建时版本开关：未授权限时版（默认）/ 正常版
├── shell.go                      # Wails 中间件：离线改写 + 运行时注入加载层/水印/按钮
├── shell_test.go                 # 中间件与双版本单元测试（go test ./...）
├── build-dual.sh                 # 一键打包两个 Windows 版本
├── desktop/
│   ├── shell.css                 # 注入样式：加载层、退出弹窗、水印宿主、按钮状态
│   ├── shell.js                  # 注入脚本：加载进度、closed Shadow DOM 水印、全屏/退出
│   └── logo.png                  # 加载界面用焦煤 Logo（源 HTML 内嵌图）
├── wails.json                    # 应用元信息；全部前端命令留空
├── go.mod / go.sum
├── build/
│   ├── appicon.png               # 1024×1024 应用图标（源：HTML 内嵌焦煤 Logo）
│   ├── windows/                  # Wails 自动生成的图标/版本信息/清单
│   └── bin/                      # 构建产物
└── frontend/
    └── dist/
        ├── index.html            # 源 HTML 原样副本（与上级目录源文件字节一致）
        └── vendor/               # 本地化静态依赖（无任何外网请求）
            ├── tailwindcss-3.4.17.js
            ├── three-r128.min.js
            ├── lucide-0.460.0.min.js
            ├── fonts.css
            └── fonts/inter-latin*.woff2
```

## Wails 层注入内容（不修改源 HTML）

`shell.go` 的 `middleware` 只拦截、缓冲 GET 的 HTML 文档请求，其余资源（`vendor/` 等）原样透传。对 HTML 做以下运行时改写：

| 能力 | 注入方式 |
| --- | --- |
| 离线化 | 3 个 CDN `<script>` 改为 `vendor/...`；Google Fonts `@import` 改为 `vendor/fonts.css` |
| 标题 | 改写 `<title>` 为完整应用名 |
| 启动加载界面 | 在 `<body ...>` 后注入 `#wds-app-loading`（Logo、标题、进度条、阶段提示），最少展示 1.9 秒后淡出 |
| 全屏/退出入口 | 在 `#btn-toggle-panel` 后注入全屏（支持 F11 / Esc）与「退出」按钮；退出前显示确认弹窗 |
| 知识产权水印 | 注入 `#wds-wm-host`：closed Shadow DOM + SVG 斜向平铺，覆盖全屏，`pointer-events: none`；`MutationObserver` + 1.5 秒定时守护，被删除后自动恢复 |

原生全屏与退出通过 `app.go` 暴露给页面：`window.go.main.App.ToggleFullscreen()`、`SetFullscreen(bool)`、`Quit()`。Wails 外层 AssetServer 会继续向 HTML 自动注入 `/wails/runtime.js` 与 `/wails/ipc.js`，绑定不受中间件影响。

## 窗口配置（`main.go` 顶部常量）

| 配置 | 值 |
| --- | --- |
| 标题 | `霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统` |
| 默认尺寸 | `1600 × 900` |
| 最小尺寸 | `1200 × 700` |
| 启动位置 | 居中（`OnDomReady` 调用 `runtime.WindowCenter`） |
| 调试菜单 | 生产构建关闭默认右键菜单，不启用 devtools，不挂载额外原生菜单 |

需要调整默认尺寸时，修改 `defaultWidth` / `defaultHeight` / `minWidth` / `minHeight` 后重新打包即可。

## 水印与可配置项（`shell.go` 顶部常量 / `desktop/shell.js`）

当前水印为两行文字，不含公司名和授权/日期/终端信息：

- 第一行（28px 粗体）：`未授权版本`
- 第二行（15px）：`请付费开通使用`
- 透明度 `0.30`，平铺尺寸 `420 × 260`，旋转 -24°，白色文字 + 黑色偏移描边（深浅背景都可见）

可在 `shell.go` 顶部常量中调整：

```go
watermarkTitle      = "未授权版本"
watermarkSubtitle   = "请付费开通使用"
watermarkOpacity    = 0.30
watermarkTileWidth  = 420
watermarkTileHeight = 260
```

加载界面副标题仍使用 `appCompany = "霍州煤电集团亿能电气股份有限公司"`；未授权版底部提示为“本地离线运行 · 未授权版本 · 打开 10 秒后自动关闭”，正常版为“本地离线运行 · 正常版”；源 HTML 顶部标题栏中的公司名由源 HTML 自带，不受水印配置影响。

未授权版从窗口就绪（`OnDomReady`）开始计时，打开 10 秒后由 Go 层自动调用 `runtime.Quit` 关闭应用。版本差异统一在 `variant.go` 控制：

- `buildVariant` 默认 `"unauth"`（未授权限时版，避免误打无保护包）
- 通过 `-ldflags "-X main.buildVariant=normal"` 编译正常版：`watermarkEnabled()` 返回 `false`，运行时配置 `"watermark": false`，`shell.js` 不创建水印；`autoQuitDuration()` 返回 `0`，不启动自动关闭定时器。

## 重新打包

### 一键打包双版本（WSL / Linux 交叉编译 Windows x64）

```bash
cd /home/wangjian/projects/yineng/desktop-app
./build-dual.sh
```

脚本会依次执行两次纯 Go 构建，并把产物重命名为 `_未授权限时版.exe` 和 `_正常版.exe`，同时打印文件大小与 SHA-256。

### 单独打包某一版本（WSL / Linux）

```bash
# 未授权限时版（水印 + 10 秒自动关闭）
wails build -clean -platform windows/amd64 -ldflags "-s -w" -skipbindings && rm -rf build/generated

# 正常版（无水印、不自动关闭）
wails build -clean -platform windows/amd64 -ldflags "-s -w -X main.buildVariant=normal" -skipbindings && rm -rf build/generated
```

单独构建时产物名为 `build/bin/霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统.exe`。

### 在 Windows 本机（已安装 Go + Wails CLI 时）

```powershell
cd desktop-app
# 未授权限时版
wails build -clean -ldflags "-s -w" -skipbindings
Remove-Item -Recurse -Force build\generated -ErrorAction SilentlyContinue
# 正常版
wails build -clean -ldflags "-s -w -X main.buildVariant=normal" -skipbindings
Remove-Item -Recurse -Force build\generated -ErrorAction SilentlyContinue
```

`wails.json` 中 `frontend:install`、`frontend:build`、`frontend:dev`、`frontend:dev:build`、`frontend:dev:install`、`frontend:dev:watcher` 均为空，构建日志会出现 `No Install command. Skipping.` / `No Build command. Skipping.`，不会调用 npm。Wails 在编译阶段会在 `wailsjsdir`（已指向 `build/generated`）写入仅用于 JS 绑定的临时 runtime 文件，不进入 `frontend/`；上面的命令在构建结束后会将其清理，项目中不保留任何 `package.json`。

## 更新 HTML 后重新打包

1. **直接复制源 HTML 覆盖 `frontend/dist/index.html` 即可**，不需要手工改 CDN、不需要插入任何加载/水印/按钮代码：

   ```bash
   cd /home/wangjian/projects/yineng
   cp "霍州煤电集团亿能电气_矿用高压真空配电装置三维仿真实训系统.html" desktop-app/frontend/dist/index.html
   ```

2. 若新 HTML 引入或升级了外部 CDN 依赖，把对应文件放进 `frontend/dist/vendor/` 并在 `shell.go` 中登记替换规则；若依赖未变，直接进入下一步。
3. 运行 `go test ./...` 后执行 `./build-dual.sh`（或上面的单版本 `wails build` 命令）；新 exe 生成在 `build/bin/` 下。

中间件依赖源 HTML 中以下锚点（当前版本均存在，`shell_test.go` 会校验注入结果）：`</head>`、`<body ...>`、`id="btn-toggle-panel"`、`</body>`。若后续 HTML 大改导致锚点缺失，`shell_test.go` 会失败提醒，需要同步调整 `shell.go`。