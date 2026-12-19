(function () {
  'use strict';

  var CONFIG = __WDS_CONFIG__;

  function notify(message) {
    if (typeof window.showToast === 'function') {
      window.showToast(message, 'danger');
    } else if (window.console && console.warn) {
      console.warn(message);
    }
  }

  // =========================================================================
  // 1. Startup loading overlay
  // =========================================================================
  function initLoadingOverlay() {
    var el = document.getElementById('wds-app-loading');
    var fill = document.getElementById('wds-app-loading-fill');
    var text = document.getElementById('wds-app-loading-text');
    if (!el) return;

    function stage(percent, label) {
      if (fill) fill.style.width = percent + '%';
      if (text && label) text.textContent = label;
    }

    var minimum = Math.max(600, Number(CONFIG.loadingMinMs) || 1900);
    stage(38, '三维场景已就绪，正在校准交互控制台…');
    setTimeout(function () {
      stage(74, '正在载入模型标注与安全联锁规则…');
    }, Math.min(540, Math.round(minimum * 0.3)));
    setTimeout(function () {
      stage(100, '加载完成，正在进入系统…');
    }, Math.min(1280, Math.max(760, minimum - 560)));
    setTimeout(function () {
      el.classList.add('is-hidden');
      setTimeout(function () {
        if (el.parentNode) el.parentNode.removeChild(el);
      }, 680);
    }, minimum);
  }

  // =========================================================================
  // 2. IP protection watermark (closed Shadow DOM + self-healing watchdog)
  // =========================================================================
  var watermarkHost = null;

  function escapeXml(value) {
    return String(value).replace(/[&<>"']/g, function (ch) {
      return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&apos;' }[ch];
    });
  }

  function buildWatermarkSvg() {
    var title = escapeXml(CONFIG.title || '未授权版本');
    var subtitle = escapeXml(CONFIG.subtitle || '请付费开通使用');

    var opacity = Number(CONFIG.opacity);
    if (!isFinite(opacity)) opacity = 0.3;
    opacity = Math.min(0.6, Math.max(0.05, opacity)).toFixed(2);

    var w = Math.round(Number(CONFIG.tileWidth)) || 420;
    var h = Math.round(Number(CONFIG.tileHeight)) || 260;
    var cx = w / 2;
    var cy = h / 2;

    var lines = [
      '<text x="' + cx + '" y="' + (cy - 8) + '" font-size="28" font-weight="700" letter-spacing="4">' + title + '</text>',
      '<text x="' + cx + '" y="' + (cy + 24) + '" font-size="15" font-weight="500" letter-spacing="3">' + subtitle + '</text>'
    ].join('');

    return '<svg xmlns="http://www.w3.org/2000/svg" width="' + w + '" height="' + h + '" viewBox="0 0 ' + w + ' ' + h + '">'
      + '<g transform="rotate(-24 ' + cx + ' ' + cy + ')" text-anchor="middle" font-family="\'Microsoft YaHei\',\'PingFang SC\',\'Noto Sans CJK SC\',sans-serif">'
      + '<g fill="#000000" fill-opacity="' + opacity + '" transform="translate(0 1.2)">' + lines + '</g>'
      + '<g fill="#ffffff" fill-opacity="' + opacity + '">' + lines + '</g>'
      + '</g></svg>';
  }

  function createWatermarkHost() {
    var host = document.createElement('div');
    host.id = 'wds-wm-host';
    host.setAttribute('aria-hidden', 'true');

    var shadow = host.attachShadow({ mode: 'closed' });
    var style = document.createElement('style');
    style.textContent = ':host{all:initial;position:fixed!important;inset:0!important;z-index:2147483640!important;'
      + 'display:block!important;visibility:visible!important;opacity:1!important;pointer-events:none!important;'
      + 'user-select:none!important;contain:strict!important}'
      + '.wm{position:absolute;inset:0;background-repeat:repeat;background-position:18px 10px;pointer-events:none}';

    var layer = document.createElement('div');
    layer.className = 'wm';
    layer.style.backgroundImage = 'url("data:image/svg+xml;charset=utf-8,' + encodeURIComponent(buildWatermarkSvg()) + '")';
    var tileW = Math.round(Number(CONFIG.tileWidth)) || 420;
    var tileH = Math.round(Number(CONFIG.tileHeight)) || 260;
    layer.style.backgroundSize = tileW + 'px ' + tileH + 'px';

    shadow.appendChild(style);
    shadow.appendChild(layer);
    return host;
  }

  function ensureWatermark() {
    var root = document.documentElement;
    if (!root) return;

    if (!watermarkHost) {
      try {
        watermarkHost = createWatermarkHost();
      } catch (err) {
        return;
      }
    }

    watermarkHost.style.setProperty('position', 'fixed', 'important');
    watermarkHost.style.setProperty('inset', '0', 'important');
    watermarkHost.style.setProperty('z-index', '2147483640', 'important');
    watermarkHost.style.setProperty('display', 'block', 'important');
    watermarkHost.style.setProperty('visibility', 'visible', 'important');
    watermarkHost.style.setProperty('opacity', '1', 'important');
    watermarkHost.style.setProperty('pointer-events', 'none', 'important');

    if (!watermarkHost.isConnected) {
      root.appendChild(watermarkHost);
    }
  }

  function initWatermark() {
    if (!CONFIG.watermark) return;
    ensureWatermark();
    try {
      var observer = new MutationObserver(function () {
        if (!watermarkHost || !watermarkHost.isConnected) ensureWatermark();
      });
      observer.observe(document.documentElement, { childList: true });
    } catch (err) { /* MutationObserver unavailable */ }
    setInterval(function () {
      if (!watermarkHost || !watermarkHost.isConnected) ensureWatermark();
    }, 1500);
  }

  // =========================================================================
  // 3. Fullscreen / exit controls
  // =========================================================================
  function getDesktopAPI() {
    return (window.go && window.go.main && window.go.main.App) ? window.go.main.App : null;
  }

  var exitModal = document.getElementById('wds-exit-modal');
  var btnFullscreen = document.getElementById('wds-btn-fullscreen');
  var iconFsEnter = document.getElementById('wds-icon-fs-enter');
  var iconFsExit = document.getElementById('wds-icon-fs-exit');
  var fullscreenActive = false;

  function updateFullscreenUI(active) {
    fullscreenActive = !!active;
    if (iconFsEnter) iconFsEnter.classList.toggle('hidden', fullscreenActive);
    if (iconFsExit) iconFsExit.classList.toggle('hidden', !fullscreenActive);
    if (btnFullscreen) {
      btnFullscreen.title = fullscreenActive ? '退出全屏 (F11)' : '进入全屏 (F11)';
      btnFullscreen.classList.toggle('wds-fs-active', fullscreenActive);
    }
  }

  async function toggleFullscreen(force) {
    var api = getDesktopAPI();
    try {
      if (api && api.ToggleFullscreen) {
        var next = (typeof force === 'boolean' && api.SetFullscreen)
          ? await api.SetFullscreen(force)
          : await api.ToggleFullscreen();
        updateFullscreenUI(next);
        return;
      }
      // Browser preview fallback; the packaged desktop app always uses Wails native fullscreen.
      var want = typeof force === 'boolean' ? force : !fullscreenActive;
      if (want) {
        if (!document.fullscreenElement) await document.documentElement.requestFullscreen();
      } else if (document.fullscreenElement) {
        await document.exitFullscreen();
      }
      updateFullscreenUI(want);
    } catch (err) {
      notify('全屏切换失败，请重试');
    }
  }

  function openExitModal() {
    if (!exitModal) return;
    exitModal.hidden = false;
    var cancelBtn = document.getElementById('wds-exit-cancel');
    if (cancelBtn) cancelBtn.focus();
  }

  function closeExitModal() {
    if (exitModal) exitModal.hidden = true;
  }

  async function quitApplication() {
    var api = getDesktopAPI();
    try {
      if (api && api.Quit) {
        await api.Quit();
        return;
      }
      window.close();
    } catch (err) {
      notify('退出失败，请使用窗口右上角关闭按钮');
    }
  }

  function initWindowControls() {
    updateFullscreenUI(false);

    if (btnFullscreen) {
      btnFullscreen.addEventListener('click', function () { toggleFullscreen(); });
    }
    var btnExitApp = document.getElementById('wds-btn-exit-app');
    if (btnExitApp) btnExitApp.addEventListener('click', openExitModal);

    var btnExitCancel = document.getElementById('wds-exit-cancel');
    if (btnExitCancel) btnExitCancel.addEventListener('click', closeExitModal);

    var btnExitConfirm = document.getElementById('wds-exit-confirm');
    if (btnExitConfirm) btnExitConfirm.addEventListener('click', quitApplication);

    if (exitModal) {
      exitModal.addEventListener('click', function (event) {
        if (event.target === exitModal) closeExitModal();
      });
    }

    window.addEventListener('keydown', function (event) {
      if (event.key === 'F11') {
        event.preventDefault();
        toggleFullscreen();
      } else if (event.key === 'Escape') {
        if (exitModal && !exitModal.hidden) {
          event.preventDefault();
          closeExitModal();
        } else if (fullscreenActive) {
          event.preventDefault();
          toggleFullscreen(false);
        }
      }
    });

    document.addEventListener('fullscreenchange', function () {
      if (!getDesktopAPI()) updateFullscreenUI(!!document.fullscreenElement);
    });
  }

  // =========================================================================
  // Boot desktop shell
  // =========================================================================
  try { initWatermark(); } catch (err) { /* keep the app usable */ }
  try { initWindowControls(); } catch (err) { /* keep the app usable */ }
  try { initLoadingOverlay(); } catch (err) { /* keep the app usable */ }
})();