// Main entry point for the frontend

// ==================== TOAST NOTIFICATION SYSTEM ====================
function initToastContainer() {
    if (document.getElementById('toast-container')) return;
    const container = document.createElement('div');
    container.id = 'toast-container';
    container.style.cssText = 'position: fixed; top: 16px; right: 16px; z-index: 9999; display: flex; flex-direction: column; gap: 10px; pointer-events: none;';
    document.body.appendChild(container);
}

function showToast(message, type = 'info') {
    initToastContainer();
    const container = document.getElementById('toast-container');
    const toast = document.createElement('div');

    const colors = {
        success: { bg: 'rgba(74, 222, 128, 0.12)', border: 'rgba(74, 222, 128, 0.35)', color: '#4ade80', icon: 'ph-check-circle' },
        error:   { bg: 'rgba(248, 113, 113, 0.12)', border: 'rgba(248, 113, 113, 0.35)', color: '#f87171', icon: 'ph-x-circle' },
        warning: { bg: 'rgba(250, 204, 21, 0.12)', border: 'rgba(250, 204, 21, 0.35)', color: '#facc15', icon: 'ph-warning' },
        info:    { bg: 'rgba(0, 240, 255, 0.10)', border: 'rgba(0, 240, 255, 0.30)', color: '#00f0ff', icon: 'ph-info' }
    };
    const c = colors[type] || colors.info;

    toast.style.cssText = `
        display: flex; align-items: center; gap: 10px;
        padding: 12px 18px; border-radius: 10px;
        background: ${c.bg}; border: 1px solid ${c.border};
        backdrop-filter: blur(16px); -webkit-backdrop-filter: blur(16px);
        color: ${c.color}; font-size: 13px; font-weight: 500;
        box-shadow: 0 8px 24px rgba(0,0,0,0.25);
        pointer-events: auto; min-width: 240px; max-width: 400px;
        transform: translateX(120%); opacity: 0;
        transition: all 0.4s cubic-bezier(0.23, 1, 0.32, 1);
    `;
    toast.innerHTML = `<i class="ph ${c.icon}" style="font-size: 18px; flex-shrink: 0;"></i><span style="flex: 1;">${message}</span><button onclick="this.parentElement.remove()" style="background: none; border: none; color: inherit; cursor: pointer; font-size: 14px; padding: 0; opacity: 0.6;"><i class="ph ph-x"></i></button>`;

    container.appendChild(toast);
    requestAnimationFrame(() => {
        toast.style.transform = 'translateX(0)';
        toast.style.opacity = '1';
    });

    setTimeout(() => {
        toast.style.transform = 'translateX(120%)';
        toast.style.opacity = '0';
        setTimeout(() => toast.remove(), 400);
    }, 3000);
}


document.addEventListener("DOMContentLoaded", () => {
    // Chặn menu chuột phải (tránh bấm nhầm Reload làm mất trạng thái)
    document.addEventListener('contextmenu', (e) => e.preventDefault());

    // Chặn phím tắt reload: F5, Ctrl+R, Ctrl+Shift+R, Ctrl+F5
    document.addEventListener('keydown', (e) => {
        if (e.key === 'F5' || (e.ctrlKey && (e.key === 'r' || e.key === 'R'))) {
            e.preventDefault();
        }
    });

    // Modal sửa phong cách dịch
    const modalHtml = `
    <div id="style-modal" style="display:none;position:fixed;inset:0;z-index:10000;background:rgba(0,0,0,0.65);backdrop-filter:blur(4px);align-items:center;justify-content:center;">
        <div style="background:var(--bg-card,#1a1a2e);border:1px solid var(--border-subtle,rgba(255,255,255,0.1));border-radius:16px;padding:24px;width:min(680px,96vw);max-height:88vh;display:flex;flex-direction:column;gap:16px;box-shadow:0 24px 64px rgba(0,0,0,0.5);">
            <div style="display:flex;justify-content:space-between;align-items:center;">
                <h3 id="style-modal-title" style="font-size:16px;font-weight:600;margin:0;">Sửa phong cách dịch</h3>
                <button onclick="closeStyleModal()" style="background:none;border:none;color:var(--text-muted);cursor:pointer;font-size:20px;line-height:1;"><i class="ph ph-x"></i></button>
            </div>
            <div class="form-group" style="margin:0;">
                <label class="form-label">Tên phong cách</label>
                <input type="text" id="style-modal-name" placeholder="VD: Anime Doraemon" style="width:100%;">
            </div>
            <div class="form-group" style="margin:0;flex:1;display:flex;flex-direction:column;">
                <label class="form-label" style="display:flex;justify-content:space-between;align-items:center;">
                    <span>Prompt hướng dẫn AI dịch</span>
                    <button id="btn-modal-reset" onclick="resetStylePrompt()" style="background:none;border:none;color:var(--text-muted);cursor:pointer;font-size:12px;padding:0;display:none;gap:4px;align-items:center;">
                        <i class="ph ph-arrow-counter-clockwise"></i> Về mặc định
                    </button>
                </label>
                <textarea id="style-modal-prompt" rows="14" placeholder="Viết hướng dẫn cho AI ở đây..." style="width:100%;resize:vertical;font-family:monospace;font-size:12px;line-height:1.6;flex:1;"></textarea>
            </div>
            <div style="display:flex;justify-content:flex-end;gap:8px;">
                <button onclick="closeStyleModal()" class="btn-secondary">Huỷ</button>
                <button id="btn-style-modal-save" onclick="saveStyleModal()" class="btn-primary" style="gap:6px;"><i class="ph ph-floppy-disk"></i> Lưu</button>
            </div>
        </div>
    </div>`;
    document.body.insertAdjacentHTML('beforeend', modalHtml);

    // Pre-render all pages to preserve state
    const appContent = document.getElementById("app-content");
    appContent.innerHTML = `
        <div id="page-home" class="page-container" style="display: none; height: 100%; flex-direction: column; gap: 20px;">${getHomeHTML()}</div>
        <div id="page-syscheck" class="page-container" style="display: none; height: 100%; flex-direction: column; gap: 20px;">${getSysCheckHTML()}</div>
        <div id="page-settings" class="page-container" style="display: none; height: 100%; flex-direction: column; gap: 20px;">${getSettingsHTML()}</div>
    `;

    initHomeEvents();
    initSysCheckEvents();
    initSettingsEvents();
    initHomeStylePicker();
    initHomeSubtitleMode();

    initRouter();
    setupWailsListeners();

    if (!window.location.hash) {
        window.location.hash = "#home";
    } else {
        handleRoute();
    }
});

// Simple SPA Router
function initRouter() {
    window.addEventListener("hashchange", handleRoute);
}

function handleRoute() {
    const hash = window.location.hash || "#home";

    // Đang xử lý thì không cho vào Cài đặt (tránh đổi cấu hình giữa chừng)
    if (hash === "#settings" && window._pipelineBusy) {
        showToast('Đang xử lý, không thể đổi cài đặt. Vui lòng đợi xong.', 'warning');
        window.location.hash = "#home";
        return;
    }
    
    // Hide all pages
    const pages = ["page-home", "page-syscheck", "page-settings"];
    pages.forEach(p => {
        const el = document.getElementById(p);
        if (el) el.style.display = "none";
    });

    // Update sidebar active state
    document.querySelectorAll(".nav-item").forEach(el => {
        el.classList.remove("active");
        const ind = el.querySelector(".nav-indicator");
        if (ind) ind.remove();

        if (el.getAttribute("href") === hash) {
            el.classList.add("active");
            el.insertAdjacentHTML('afterbegin', '<div class="nav-indicator"></div>');
        }
    });

    switch (hash) {
        case "#home":
            document.getElementById("page-home").style.display = "flex";
            break;
        case "#syscheck":
            document.getElementById("page-syscheck").style.display = "flex";
            runSystemCheck(false);
            break;
        case "#settings":
            document.getElementById("page-settings").style.display = "flex";
            renderStyleList();
            break;
        default:
            document.getElementById("page-home").style.display = "flex";
    }
}

// Window Controls
async function toggleMaximize() {
    if (!window.runtime) return;
    const isMax = await window.runtime.WindowIsMaximised();
    if (isMax) { window.runtime.WindowUnmaximise(); }
    else { window.runtime.WindowMaximise(); }
}

// Pipeline state
let isProcessing = false;

// Wails Event Listeners
function setupWailsListeners() {
    if (!window.runtime) {
        console.warn("Wails runtime not found.");
        return;
    }

    window.runtime.EventsOn("pipeline:log", (log) => {
        const terminal = document.getElementById("log-terminal");
        if (terminal) {
            const time = new Date().toLocaleTimeString('en-US', {hour12: false});
            const line = document.createElement("div");
            line.className = `terminal-line log-${log.level}`;
            line.innerHTML = `<span class="timestamp">[${time}]</span> ${log.message}`;
            terminal.appendChild(line);
            setTimeout(() => {
                terminal.scrollTop = terminal.scrollHeight;
            }, 10);
        }
    });

    window.runtime.EventsOn("pipeline:progress", (percent) => {
        const fill = document.getElementById("progress-fill");
        const text = document.getElementById("progress-text");
        if (fill) fill.style.width = `${percent}%`;
        if (text) text.innerText = `${percent}%`;
    });

    window.runtime.EventsOn("pipeline:done", (msg) => {
        isProcessing = false;
        const btn = document.getElementById("btn-start");
        if (btn) {
            btn.innerHTML = `<i class="ph ph-play"></i> Chạy tất cả (Run All)`;
            btn.disabled = false;
        }
        if (msg === "Success") showToast("Hoàn tất toàn bộ quy trình!", "success");
        else if (msg === "Error") showToast("Có lỗi xảy ra, xem Console Log.", "error");
        // Mở khóa lại các nút bước sau khi Run All kết thúc
        if (window._refreshStepButtons) window._refreshStepButtons();
    });

    window.runtime.EventsOn("wails:file-drop", (x, y, paths) => {
        if (paths && paths.length > 0) {
            const event = new CustomEvent('wailsDrop', { detail: paths[0] });
            window.dispatchEvent(event);
        }
    });
}

// ==================== HOME PAGE ====================
function getHomeHTML() {
    return `
    <div class="home-container">
        <div class="home-layout">
            <!-- Left Column -->
            <div class="home-left">
                <!-- Dropzone -->
                <div class="glass-card">
                    <div class="glass-inner dropzone" id="video-dropzone">
                        <i class="ph ph-video-camera drop-icon" id="drop-icon"></i>
                        <p class="drop-title" id="drop-text">Nhấn vào đây để chọn video (Click to select video)</p>
                        <p class="drop-subtitle">Hỗ trợ (Supports): .mp4, .mkv</p>
                    </div>
                    <!-- Hoặc dán link YouTube -->
                    <div style="display:flex;gap:6px;align-items:center;margin-top:10px;">
                        <input type="text" id="yt-url" placeholder="Hoặc dán link YouTube..." style="flex:1;font-size:12px;padding:4px 8px;height:32px;">
                        <button class="btn-secondary" id="btn-yt-download" style="height:32px;padding:0 12px;gap:6px;"><i class="ph ph-download-simple"></i> Tải về</button>
                    </div>
                </div>

                <!-- Language Selection -->
                <div class="glass-card">
                    <div class="glass-inner">
                        <div class="section-header cyan">Ngôn ngữ (Language)</div>
                        <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;">
                            <div class="form-group">
                                <label class="form-label">Nguồn (Source)</label>
                                <select id="src-lang">
                                    <option value="auto">Tự động (Auto)</option>
                                    <option value="en">English</option>
                                    <option value="zh">Chinese</option>
                                    <option value="ja">Japanese</option>
                                    <option value="ko">Korean</option>
                                </select>
                            </div>
                            <div class="form-group" style="margin-top: 0;">
                                <label class="form-label">Đích (Target)</label>
                                <select id="tgt-lang">
                                    <option value="vi" selected>Vietnamese</option>
                                    <option value="en">English</option>
                                    <option value="zh">Chinese</option>
                                </select>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Pipeline Steps -->
                <div class="glass-card">
                    <div class="glass-inner" style="display:flex;flex-direction:column;gap:0;">
                        <div class="section-header purple">Quy trình xử lý (Pipeline)</div>

                        <!-- Step 1 -->
                        <div class="pipeline-step" id="step-1" data-step="1">
                            <div class="step-indicator">
                                <div class="step-number" id="step-1-icon">1</div>
                                <div class="step-connector"></div>
                            </div>
                            <div class="step-content">
                                <div class="step-header">
                                    <div>
                                        <div class="step-title">Nhận diện giọng nói (Whisper)</div>
                                        <div class="step-desc">Tách âm thanh → chuyển giọng nói thành chữ</div>
                                    </div>
                                    <div style="display:flex;gap:6px;align-items:center;">
                                        <span class="step-status" id="step-1-status"></span>
                                        <button class="btn-step" id="btn-step-1" disabled><i class="ph ph-play"></i> Chạy</button>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <!-- Step 2 -->
                        <div class="pipeline-step" id="step-2" data-step="2">
                            <div class="step-indicator">
                                <div class="step-number" id="step-2-icon">2</div>
                                <div class="step-connector"></div>
                            </div>
                            <div class="step-content">
                                <div class="step-header">
                                    <div>
                                        <div class="step-title">Dịch thuật (Translate)</div>
                                        <div class="step-desc">Dịch phụ đề sang ngôn ngữ đích bằng AI</div>
                                    </div>
                                    <div style="display:flex;gap:6px;align-items:center;">
                                        <span class="step-status" id="step-2-status"></span>
                                        <button class="btn-step" id="btn-step-2" disabled><i class="ph ph-play"></i> Chạy</button>
                                    </div>
                                </div>
                                <!-- Style picker -->
                                <div style="display:flex;gap:6px;align-items:center;margin-top:8px;">
                                    <select id="home-style-select" style="flex:1;font-size:12px;padding:4px 8px;height:30px;">
                                        <option value="">Đang tải phong cách...</option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <!-- Step 3 -->
                        <div class="pipeline-step" id="step-3" data-step="3">
                            <div class="step-indicator">
                                <div class="step-number" id="step-3-icon">3</div>
                            </div>
                            <div class="step-content">
                                <div class="step-header">
                                    <div>
                                        <div class="step-title">Thuyết minh & Ghép video (TTS + Mix)</div>
                                        <div class="step-desc">Tạo giọng đọc AI → ghép vào video gốc</div>
                                    </div>
                                    <div style="display:flex;gap:6px;align-items:center;">
                                        <span class="step-status" id="step-3-status"></span>
                                        <button class="btn-step" id="btn-step-3" disabled><i class="ph ph-play"></i> Chạy</button>
                                    </div>
                                </div>
                                <!-- Subtitle option: mặc định không gắn phụ đề -->
                                <div style="display:flex;gap:6px;align-items:center;margin-top:8px;">
                                    <select id="home-subtitle-mode" style="flex:1;font-size:12px;padding:4px 8px;height:30px;" title="Video thuyết minh thường không cần phụ đề">
                                        <option value="none">Không gắn phụ đề (chỉ thuyết minh)</option>
                                        <option value="soft">Gắn phụ đề mềm (bật/tắt được trong trình phát)</option>
                                        <option value="burn">Đốt cứng phụ đề vào hình (encode lại, lâu hơn)</option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <!-- Quick Action: Run All -->
                        <button id="btn-start" class="btn-primary btn-start-full" style="margin-top:12px;">
                            <i class="ph ph-play"></i> Chạy tất cả (Run All)
                        </button>
                    </div>
                </div>
            </div>

            <!-- Right Column -->
            <div class="home-right">
                <!-- Console Log -->
                <div class="glass-card console-card">
                    <div class="glass-inner">
                        <div class="console-header">
                            <span class="label">Nhật ký hệ thống (Console Log)</span>
                            <div>
                                <button id="btn-copy-log" class="btn-secondary" style="padding: 4px 8px; font-size: 12px; margin-right: 10px; border-radius: 4px; gap: 4px;"><i class="ph ph-copy"></i> Copy</button>
                                <span class="percent" id="progress-text">0%</span>
                            </div>
                        </div>
                        <div class="progress-track">
                            <div id="progress-fill" class="progress-fill"></div>
                        </div>
                        <div id="log-terminal" class="terminal">
                            <div class="terminal-line log-info">Hệ thống đã khởi tạo. Đang chờ tác vụ.</div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
    `;
}

function initHomeEvents() {
    const dropzone = document.getElementById('video-dropzone');
    const dropText = document.getElementById('drop-text');
    const dropIcon = document.getElementById('drop-icon');
    const btnStart = document.getElementById('btn-start');
    let selectedFile = "";
    let isDownloading = false;

    // Track step completion status
    const stepStatus = { 1: 'idle', 2: 'idle', 3: 'idle' };

    dropzone.addEventListener('click', () => {
        if (window._pipelineBusy) {
            showToast('Đang xử lý, không thể chọn video mới. Vui lòng đợi xong.', 'warning');
            return;
        }
        if (window.go && window.go.main && window.go.main.App) {
            window.go.main.App.OpenFileDialog().then(path => {
                if (path) handleFileSelect(path);
            });
        }
    });

    // Tải video từ link YouTube rồi dùng như file chọn từ máy
    const ytInput = document.getElementById('yt-url');
    const ytBtn = document.getElementById('btn-yt-download');
    function startYouTubeDownload() {
        const url = ytInput.value.trim();
        if (!url) { showToast('Hãy dán link YouTube trước', 'warning'); return; }
        if (window._pipelineBusy) {
            showToast('Đang xử lý, không thể chọn video mới. Vui lòng đợi xong.', 'warning');
            return;
        }
        if (!window.go || !window.go.main || !window.go.main.App) return;
        isDownloading = true;
        ytBtn.innerHTML = '<i class="ph ph-spinner animate-spin"></i> Đang tải...';
        refreshStepButtons();
        window.go.main.App.DownloadYouTube(url).then(path => {
            isDownloading = false;
            refreshStepButtons();
            if (path) {
                ytInput.value = '';
                handleFileSelect(path);
                showToast('Đã tải video xong', 'success');
            }
        }).catch(err => {
            isDownloading = false;
            refreshStepButtons();
            showToast('Lỗi tải video: ' + err, 'error');
        }).finally(() => {
            ytBtn.innerHTML = '<i class="ph ph-download-simple"></i> Tải về';
        });
    }
    ytBtn.addEventListener('click', startYouTubeDownload);
    ytInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') startYouTubeDownload(); });

    // Kéo thả file từ Wails (backend emit wails:file-drop → CustomEvent wailsDrop)
    window.addEventListener('wailsDrop', (e) => {
        if (window._pipelineBusy) {
            showToast('Đang xử lý, không thể chọn video mới. Vui lòng đợi xong.', 'warning');
            return;
        }
        const path = e.detail;
        if (!path) return;
        const lower = path.toLowerCase();
        if (lower.endsWith('.mp4') || lower.endsWith('.mkv')) {
            handleFileSelect(path);
        } else {
            showToast('Chỉ hỗ trợ file .mp4 hoặc .mkv', 'warning');
        }
    });

    // Hiệu ứng hover khi kéo file ngang qua dropzone
    ['dragenter', 'dragover'].forEach(ev => dropzone.addEventListener(ev, (e) => {
        e.preventDefault();
        dropzone.classList.add('dragover');
    }));
    ['dragleave', 'drop'].forEach(ev => dropzone.addEventListener(ev, (e) => {
        e.preventDefault();
        dropzone.classList.remove('dragover');
    }));

    function addLog(msg, level) {
        const terminal = document.getElementById("log-terminal");
        if (!terminal) return;
        terminal.innerHTML += `<div class="terminal-line log-${level}">${msg}</div>`;
        terminal.scrollTop = terminal.scrollHeight;
    }

    function handleFileSelect(path) {
        selectedFile = path;
        dropText.innerText = path.split('\\').pop().split('/').pop();
        dropIcon.className = "ph ph-file-video drop-icon selected";
        addLog(`Đã chọn video: ${path}`, 'info');

        // Reset toàn bộ trạng thái các bước trước khi kiểm tra file mới
        [1, 2, 3].forEach(s => updateStepUI(s, 'idle'));

        // Check pipeline status for this video
        if (window.go && window.go.main && window.go.main.App) {
            window.go.main.App.GetPipelineStatus(path).then(status => {
                if (status.step1_done) updateStepUI(1, 'done');
                if (status.step2_done) updateStepUI(2, 'done');
                if (status.step3_done) updateStepUI(3, 'done');
                refreshStepButtons();
            });
        }
        refreshStepButtons();
    }

    function updateStepUI(step, status) {
        stepStatus[step] = status;
        const icon = document.getElementById(`step-${step}-icon`);
        const statusEl = document.getElementById(`step-${step}-status`);
        const stepEl = document.getElementById(`step-${step}`);

        if (!icon || !statusEl || !stepEl) return;

        stepEl.classList.remove('step-running', 'step-done', 'step-error');

        if (status === 'running') {
            icon.innerHTML = '<i class="ph ph-spinner-gap animate-spin" style="font-size:14px;"></i>';
            statusEl.textContent = 'Đang chạy';
            statusEl.style.color = 'var(--accent-cyan)';
            stepEl.classList.add('step-running');
        } else if (status === 'done' || status === 'success') {
            icon.innerHTML = '<i class="ph ph-check" style="font-size:14px;"></i>';
            statusEl.textContent = '✅ Hoàn tất';
            statusEl.style.color = 'var(--accent-green)';
            stepEl.classList.add('step-done');
            stepStatus[step] = 'done';
        } else if (status === 'error') {
            icon.innerHTML = '<i class="ph ph-x" style="font-size:14px;"></i>';
            statusEl.textContent = '❌ Lỗi';
            statusEl.style.color = 'var(--accent-red, #ff5555)';
            stepEl.classList.add('step-error');
        } else {
            icon.textContent = step;
            statusEl.textContent = '';
        }
    }

    function refreshStepButtons() {
        const btn1 = document.getElementById('btn-step-1');
        const btn2 = document.getElementById('btn-step-2');
        const btn3 = document.getElementById('btn-step-3');
        if (!btn1 || !btn2 || !btn3) return;

        const hasFile = !!selectedFile;
        const isAnyRunning = isProcessing || isDownloading || Object.values(stepStatus).some(s => s === 'running');

        // Cờ toàn cục: đang bận thì khóa chọn video / ngôn ngữ / tab Cài đặt
        window._pipelineBusy = isAnyRunning;
        dropzone.style.opacity = isAnyRunning ? '0.5' : '';
        dropzone.style.cursor = isAnyRunning ? 'not-allowed' : '';
        const ytUrl = document.getElementById('yt-url');
        const ytDl = document.getElementById('btn-yt-download');
        if (ytUrl) ytUrl.disabled = isAnyRunning;
        if (ytDl) ytDl.disabled = isAnyRunning;
        const srcSel = document.getElementById('src-lang');
        const tgtSel = document.getElementById('tgt-lang');
        if (srcSel) srcSel.disabled = isAnyRunning;
        if (tgtSel) tgtSel.disabled = isAnyRunning;
        const styleSel = document.getElementById('home-style-select');
        const subSel = document.getElementById('home-subtitle-mode');
        if (styleSel) styleSel.disabled = isAnyRunning;
        if (subSel) subSel.disabled = isAnyRunning;

        // Step 1: available if file selected and not running
        btn1.disabled = !hasFile || isAnyRunning;
        btn1.innerHTML = stepStatus[1] === 'done'
            ? '<i class="ph ph-arrow-clockwise"></i> Chạy lại'
            : '<i class="ph ph-play"></i> Chạy';

        // Step 2: available if step 1 is done
        btn2.disabled = !hasFile || stepStatus[1] !== 'done' || isAnyRunning;
        btn2.innerHTML = stepStatus[2] === 'done'
            ? '<i class="ph ph-arrow-clockwise"></i> Chạy lại'
            : '<i class="ph ph-play"></i> Chạy';

        // Step 3: available if step 2 is done
        btn3.disabled = !hasFile || stepStatus[2] !== 'done' || isAnyRunning;
        btn3.innerHTML = stepStatus[3] === 'done'
            ? '<i class="ph ph-arrow-clockwise"></i> Chạy lại'
            : '<i class="ph ph-play"></i> Chạy';

        // Run All button
        btnStart.disabled = !hasFile || isAnyRunning;
    }
    window._refreshStepButtons = refreshStepButtons;

    // Step buttons
    document.getElementById('btn-step-1')?.addEventListener('click', () => {
        if (!selectedFile) return;
        const src = document.getElementById('src-lang').value;
        window.go.main.App.RunStep1_Whisper(selectedFile, src);
    });

    document.getElementById('btn-step-2')?.addEventListener('click', () => {
        if (!selectedFile) return;
        const src = document.getElementById('src-lang').value;
        const tgt = document.getElementById('tgt-lang').value;
        const styleId = document.getElementById('home-style-select')?.value || '';
        window.go.main.App.RunStep2_Translate(selectedFile, src, tgt, styleId);
    });

    document.getElementById('btn-step-3')?.addEventListener('click', () => {
        if (!selectedFile) return;
        const tgt = document.getElementById('tgt-lang').value;
        window.go.main.App.RunStep3_TTS(selectedFile, tgt);
    });

    // Run All — sử dụng StartPipeline cũ
    btnStart.addEventListener('click', () => {
        if (!selectedFile) { showToast("Vui lòng chọn một video!", "warning"); return; }
        if (isProcessing) return;

        isProcessing = true;
        btnStart.innerHTML = `<i class="ph ph-spinner-gap animate-spin"></i> Đang xử lý...`;
        btnStart.disabled = true;
        refreshStepButtons();

        const src = document.getElementById('src-lang').value;
        const tgt = document.getElementById('tgt-lang').value;
        const styleId = document.getElementById('home-style-select')?.value || '';

        window.go.main.App.StartPipeline(selectedFile, src, tgt, true, styleId);
    });

    // Listen for step events from backend
    if (window.runtime) {
        window.runtime.EventsOn("step:start", (step) => {
            updateStepUI(step, 'running');
            refreshStepButtons();
        });

        window.runtime.EventsOn("step:done", (data) => {
            updateStepUI(data.step, data.status);
            refreshStepButtons();
        });
    }

    // Copy Log button
    document.getElementById('btn-copy-log')?.addEventListener('click', () => {
        const terminal = document.getElementById('log-terminal');
        let text = "";
        terminal.querySelectorAll('.terminal-line').forEach(line => {
            text += line.textContent + "\n";
        });
        navigator.clipboard.writeText(text).then(() => {
            const btn = document.getElementById('btn-copy-log');
            const orig = btn.innerHTML;
            btn.innerHTML = '<i class="ph ph-check"></i> Đã Copy';
            btn.style.color = 'var(--accent-cyan)';
            setTimeout(() => { btn.innerHTML = orig; btn.style.color = ''; }, 2000);
        });
    });
}

// ==================== SYSTEM CHECK PAGE ====================
function getSysCheckHTML() {
    return `
    <div class="glass-card" style="height:100%;display:flex;flex-direction:column;">
        <div class="glass-inner" style="flex:1;display:flex;flex-direction:column;min-height:0;">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:20px;padding-bottom:14px;border-bottom:1px solid var(--border-subtle);">
                <div>
                    <h2 style="font-size:20px;font-weight:600;">Kiểm tra hệ thống</h2>
                    <p style="font-size:12px;color:var(--text-muted);margin-top:2px;">Xem các thành phần cần thiết đã sẵn sàng chưa</p>
                </div>
                <button id="btn-syscheck" class="btn-primary" style="padding:8px 16px;">
                    <i class="ph ph-arrows-clockwise"></i> Kiểm tra lại
                </button>
            </div>
            <div id="syscheck-summary" style="margin-bottom:14px;"></div>
            <div id="syscheck-list" style="flex:1;overflow-y:auto;display:flex;flex-direction:column;gap:10px;"></div>
        </div>
    </div>
    `;
}

let sysCheckRan = false;
let sysCheckRunning = false;

let chkBatch = false; // đang tải từ trang Kiểm tra hệ thống
let chkIds = [], chkBtn = null; // lượt tải đang chạy và nút đã bấm

function initSysCheckEvents() {
    document.getElementById('btn-syscheck')?.addEventListener('click', () => runSystemCheck(true));

    // Tải nhanh phần tối thiểu ngay tại trang kiểm tra
    const page = document.getElementById('page-syscheck');
    const setDlDisabled = (v) => page.querySelectorAll('.chk-dl, .chk-dl-all').forEach(b => b.disabled = v);
    const setRowText = (id, text, pct) => page.querySelectorAll(`.chk-progress[data-res="${id}"]`).forEach(el => {
        el.style.display = 'block';
        if (pct !== undefined) el.querySelector('.chk-bar').style.width = pct + '%';
        el.querySelector('.chk-text').textContent = text;
    });
    page.addEventListener('click', (e) => {
        const btn = e.target.closest('.chk-dl, .chk-dl-all');
        if (!btn || !window.go) return;
        const ids = btn.classList.contains('chk-dl-all') ? btn.dataset.ids.split(',') : [btn.dataset.id];
        chkBatch = true;
        chkIds = ids;
        chkBtn = btn;
        setDlDisabled(true);
        // Hiện trạng thái ngay khi bấm, không đợi gói dữ liệu đầu tiên về
        btn.innerHTML = '<i class="ph ph-spinner-gap animate-spin"></i> Đang kết nối...';
        ids.forEach((id, i) => setRowText(id, i === 0 ? 'Đang kết nối...' : 'Đang chờ tải...', 0));
        window.go.main.App.DownloadResources(ids).catch(err => {
            chkBatch = false;
            setDlDisabled(false);
            runSystemCheck(true);
            showToast('Không tải được: ' + err, 'error');
        });
    });
    if (!window.runtime) return;
    window.runtime.EventsOn('resource:progress', (p) => {
        setDlDisabled(true);
        const pct = p.total > 0 ? Math.floor(p.done * 100 / p.total) : 0;
        setRowText(p.id, p.total > 0 && p.done >= p.total ? 'Đang giải nén...'
            : p.total > 0
            ? `Đang tải ${fmtMB(p.done)} / ${fmtMB(p.total)} MB (${pct}%)`
            : `Đang tải ${fmtMB(p.done)} MB`, pct);
        // Nút vừa bấm cũng hiện tiến độ (dòng đang tải có thể khuất bên dưới)
        if (chkBatch && chkBtn && chkIds.includes(p.id)) {
            const step = chkIds.length > 1 ? `${chkIds.indexOf(p.id) + 1}/${chkIds.length} · ` : '';
            chkBtn.innerHTML = `<i class="ph ph-spinner-gap animate-spin"></i> Đang tải ${step}${pct}%`;
        }
    });
    // Tải lẻ từ Cài đặt xong thì cập nhật lại; tải từ trang này thì đợi xong cả lượt
    window.runtime.EventsOn('resource:done', (d) => {
        if (chkBatch) {
            if (d.error) setRowText(d.id, 'Lỗi: ' + d.error);
            else setRowText(d.id, 'Đã tải xong', 100);
            return;
        }
        if (sysCheckRan) runSystemCheck(true);
    });
    window.runtime.EventsOn('resource:batch-done', () => {
        if (!chkBatch) return;
        chkBatch = false;
        runSystemCheck(true);
    });
}

// force=true: luôn chạy lại; force=false: chỉ chạy lần đầu mở tab
async function runSystemCheck(force) {
    if (sysCheckRunning) return;
    if (!force && sysCheckRan) return;
    sysCheckRunning = true;
    sysCheckRan = true;

    const list = document.getElementById('syscheck-list');
    const summary = document.getElementById('syscheck-summary');
    const btn = document.getElementById('btn-syscheck');
    btn.disabled = true;
    btn.innerHTML = '<i class="ph ph-spinner-gap animate-spin"></i> Đang kiểm tra...';
    summary.innerHTML = '';
    list.innerHTML = '<div style="color:var(--text-muted);font-size:13px;padding:20px;text-align:center;"><i class="ph ph-spinner-gap animate-spin" style="font-size:24px;"></i><br><br>Đang kiểm tra các thành phần, chờ chút nhé...</div>';

    try {
        const results = await window.go.main.App.CheckSystem();
        const okCount = results.filter(r => r.ok).length;
        const allOk = okCount === results.length;
        const busy = !!downloadingId || chkBatch;

        // Phần tối thiểu còn thiếu (FFmpeg và FFprobe chung 1 gói)
        const missing = new Map();
        results.filter(r => !r.ok && r.resource_id).forEach(r => missing.set(r.resource_id, r.size_mb));
        const missingMB = [...missing.values()].reduce((a, b) => a + b, 0);
        const dlAllBtn = missing.size > 0
            ? `<button class="btn-secondary chk-dl-all" data-ids="${[...missing.keys()].join(',')}" style="margin-left:auto;font-size:12px;padding:6px 14px;white-space:nowrap;" ${busy ? 'disabled' : ''}><i class="ph ph-download-simple"></i> Tải phần tối thiểu (~${missingMB} MB)</button>`
            : '';

        summary.innerHTML = allOk
            ? `<div style="display:flex;align-items:center;gap:10px;padding:12px 16px;border-radius:10px;background:rgba(74,222,128,0.1);border:1px solid rgba(74,222,128,0.3);color:#4ade80;font-size:13px;font-weight:600;">
                <i class="ph ph-check-circle" style="font-size:20px;"></i> Tất cả ${results.length} thành phần đã sẵn sàng — app dùng được ngay!
               </div>`
            : `<div style="display:flex;align-items:center;gap:10px;padding:12px 16px;border-radius:10px;background:rgba(250,204,21,0.1);border:1px solid rgba(250,204,21,0.3);color:#facc15;font-size:13px;font-weight:600;">
                <i class="ph ph-warning" style="font-size:20px;"></i> ${okCount}/${results.length} sẵn sàng — còn thiếu ${results.length - okCount} thành phần, xem cách khắc phục bên dưới.
                ${dlAllBtn}
               </div>`;

        list.innerHTML = results.map(r => `
            <div style="display:flex;gap:12px;padding:14px 16px;border-radius:10px;background:rgba(255,255,255,0.03);border:1px solid ${r.ok ? 'rgba(74,222,128,0.2)' : 'rgba(248,113,113,0.25)'};">
                <i class="ph ${r.ok ? 'ph-check-circle' : 'ph-x-circle'}" style="font-size:22px;flex-shrink:0;color:${r.ok ? '#4ade80' : '#f87171'};margin-top:1px;"></i>
                <div style="flex:1;min-width:0;">
                    <div style="font-size:13px;font-weight:600;color:var(--text-primary);">${r.name}</div>
                    <div style="font-size:12px;color:var(--text-muted);margin-top:2px;word-break:break-all;">${r.detail}</div>
                    ${!r.ok ? `<div style="font-size:12px;color:#facc15;margin-top:6px;display:flex;gap:6px;"><i class="ph ph-wrench" style="flex-shrink:0;margin-top:2px;"></i><span>${r.hint}</span></div>`
                        : r.hint ? `<div style="font-size:12px;color:var(--text-muted);margin-top:6px;display:flex;gap:6px;"><i class="ph ph-lightbulb" style="flex-shrink:0;margin-top:2px;"></i><span>${r.hint}</span></div>` : ''}
                    ${!r.ok && r.resource_id ? `<div class="chk-progress" data-res="${r.resource_id}" style="display:${downloadingId === r.resource_id ? 'block' : 'none'};margin-top:8px;">
                        <div style="height:4px;background:rgba(255,255,255,0.1);border-radius:2px;overflow:hidden;"><div class="chk-bar" style="height:100%;width:0%;background:var(--accent-cyan);transition:width .2s;"></div></div>
                        <div class="chk-text" style="font-size:11px;color:var(--text-secondary);margin-top:2px;"></div>
                    </div>` : ''}
                </div>
                ${!r.ok && r.resource_id ? `<button class="btn-secondary chk-dl" data-id="${r.resource_id}" style="align-self:center;font-size:12px;padding:4px 12px;white-space:nowrap;" ${busy ? 'disabled' : ''}><i class="ph ph-download-simple"></i> Tải (~${r.size_mb} MB)</button>` : ''}
            </div>
        `).join('');
    } catch (err) {
        list.innerHTML = `<div style="color:#f87171;font-size:13px;padding:20px;text-align:center;">Lỗi khi kiểm tra: ${err}</div>`;
    }

    btn.disabled = false;
    btn.innerHTML = '<i class="ph ph-arrows-clockwise"></i> Kiểm tra lại';
    sysCheckRunning = false;
}

// ==================== SETTINGS PAGE ====================
function getSettingsHTML() {
    return `
    <div class="glass-card settings-container">
        <div class="glass-inner settings-scroll">
            <h2 class="page-title">Cài đặt (Settings)</h2>

            <div class="settings-section">
                <h3 class="cyan">Dịch thuật</h3>
                <div class="form-group">
                    <label class="form-label">Cách dịch</label>
                    <select id="cfg-translate-engine">
                        <option value="local">Dịch trên máy (miễn phí, không cần API)</option>
                        <option value="api">Dịch qua API (LLM Proxy: ChatGPT/Grok...)</option>
                    </select>
                </div>
                <p class="desc" id="translate-engine-desc"></p>
                <div id="group-llm-api">
                <div class="form-group">
                    <label class="form-label">Đường dẫn API (API Base URL)</label>
                    <input type="text" id="cfg-llm-base" placeholder="http://127.0.0.1:20128/v1">
                </div>
                <div class="form-group">
                    <label class="form-label">Tên Model (Model Name)</label>
                    <input type="text" id="cfg-llm-model" placeholder="gpt-5.5">
                </div>
                <div class="form-group">
                    <label class="form-label">Mã khoá (API Key)</label>
                    <div class="input-group">
                        <input type="password" id="cfg-llm-key" placeholder="sk-...">
                        <button class="btn-secondary" id="btn-toggle-key" title="Hiện/Ẩn khoá"><i class="ph ph-eye"></i></button>
                        <button id="btn-test-api" class="btn-secondary" style="gap: 6px; white-space: nowrap;" title="Kiểm tra kết nối API"><i class="ph ph-plugs-connected"></i> Kiểm tra</button>
                    </div>
                </div>
                </div>
            </div>

            <div class="settings-section">
                <h3 class="cyan">Công cụ đọc AI (Voiceover Engine)</h3>
                <div class="form-group">
                    <label class="form-label">
                        <span>Nhà cung cấp (TTS Provider) <i class="ph ph-question" style="cursor: help; margin-left: 4px; color: var(--text-secondary);" title="Chọn công cụ tạo giọng đọc nhân tạo (AI Voice).&#10;- Edge-TTS (Microsoft): Giọng đọc rất mượt và tự nhiên.&#10;- Google TTS: Giọng đọc phổ thông, quen thuộc."></i></span>
                    </label>
                    <select id="cfg-tts-engine">
                        <option value="edge">Edge-TTS (Khuyên dùng, tự nhiên - Recommended)</option>
                        <option value="google">Google TTS</option>
                    </select>
                </div>
                <div id="group-tts-advanced" style="display: flex; gap: 12px; margin-top: 12px; align-items: flex-end;">
                    <div class="form-group" style="flex: 2; margin-top: 0;">
                        <label class="form-label">
                            <span>Giọng đọc (Voice)</span>
                        </label>
                        <select id="cfg-tts-voice" style="width: 100%;">
                            <optgroup label="Tiếng Việt (Vietnamese)">
                                <option value="vi-VN-HoaiMyNeural">Hoài My (Nữ - Truyền cảm)</option>
                                <option value="vi-VN-NamMinhNeural">Nam Minh (Nam - Trầm ấm)</option>
                            </optgroup>
                            <optgroup label="Tiếng Anh (English)">
                                <option value="en-US-JennyNeural">Jenny (Nữ - Tiêu chuẩn)</option>
                                <option value="en-US-GuyNeural">Guy (Nam - Tin tức)</option>
                                <option value="en-US-AnaNeural">Ana (Nữ - Hoạt hình dễ thương)</option>
                                <option value="en-US-AndrewNeural">Andrew (Nam - Ấm áp)</option>
                            </optgroup>
                            <optgroup label="Tiếng Trung (Chinese)">
                                <option value="zh-CN-XiaoxiaoNeural">Xiaoxiao (Nữ - Truyền cảm)</option>
                                <option value="zh-CN-YunxiNeural">Yunxi (Nam - Trẻ trung)</option>
                                <option value="zh-CN-YunjianNeural">Yunjian (Nam - Sôi nổi)</option>
                                <option value="zh-CN-XiaoyiNeural">Xiaoyi (Nữ - Hoạt hình)</option>
                            </optgroup>
                        </select>
                    </div>
                    <div class="form-group" style="flex: 1; margin-top: 0;">
                        <label class="form-label">
                            <span>Tốc độ (Speed)</span>
                        </label>
                        <select id="cfg-tts-rate" style="width: 100%;">
                            <option value="+0%">Thường (Normal)</option>
                            <option value="+10%">Hơi nhanh (+10%, khuyên dùng)</option>
                            <option value="+20%">Nhanh (+20%)</option>
                            <option value="+25%">Rất nhanh (+25%)</option>
                            <option value="+30%">Siêu tốc (+30%)</option>
                        </select>
                    </div>
                    <div class="form-group" style="flex: 1; margin-top: 0;">
                        <label class="form-label">
                            <span>Tua tối đa</span>
                        </label>
                        <select id="cfg-tts-max-speed" style="width: 100%;" title="Câu đọc dài hơn khung giờ sẽ được tua nhanh tối đa đến mức này, quá nữa thì AI rút gọn câu. Tua càng mạnh giọng càng méo.">
                            <option value="1.15">1.15x (tự nhiên nhất)</option>
                            <option value="1.3">1.3x (khuyên dùng)</option>
                            <option value="1.5">1.5x</option>
                            <option value="1.6">1.6x (cũ)</option>
                        </select>
                    </div>
                    <button class="btn-secondary" id="btn-preview-voice" title="Nghe thử" style="height: 38px; padding: 0 16px; margin-top: 0; gap: 6px;"><i class="ph ph-speaker-high"></i> Nghe thử</button>
                </div>
            </div>

            <div class="settings-section settings-divider">
                <h3 class="cyan" style="display: flex; justify-content: space-between; align-items: center;">
                    Phong cách dịch (Translation Styles)
                    <button id="btn-new-style" class="btn-secondary" style="font-size:12px;padding:4px 12px;gap:4px;">
                        <i class="ph ph-plus"></i> Tạo mới
                    </button>
                </h3>
                <p class="desc" style="margin-bottom:10px;">Chọn phong cách để sửa prompt. Phong cách gốc có thể sửa và sẽ được lưu riêng, không mất khi cập nhật app.</p>
                <div id="style-list" style="display:flex;flex-direction:column;gap:8px;"></div>
            </div>

            <div class="settings-section settings-divider">
                <h3 class="cyan" style="display: flex; justify-content: space-between; align-items: center;">
                    Tài nguyên (công cụ &amp; model)
                    <button id="btn-open-datadir" class="btn-secondary" style="font-size:12px;padding:4px 12px;gap:4px;">
                        <i class="ph ph-folder-open"></i> Mở thư mục
                    </button>
                </h3>
                <p class="desc" style="margin-bottom:10px;">Công cụ và model được lưu ở <code id="datadir-path">...</code>. Không cần tải trước: khi chạy, app tự tải phần còn thiếu.</p>
                <div id="resource-list">
                    <div style="font-size:13px;font-weight:600;color:var(--text-primary);margin:14px 0 2px;">1. Bộ nhận diện giọng nói (Whisper)</div>
                    <div style="font-size:12px;color:var(--text-secondary);margin-bottom:8px;">Chỉ cần 1 bản. Máy có card NVIDIA thì app dùng bản GPU, không thì bản CPU.</div>
                    <div id="res-group-whisper" style="display:flex;flex-direction:column;gap:8px;"></div>

                    <div style="font-size:13px;font-weight:600;color:var(--text-primary);margin:14px 0 2px;">2. Xử lý âm thanh &amp; video (FFmpeg)</div>
                    <div style="font-size:12px;color:var(--text-secondary);margin-bottom:8px;">Bắt buộc, dùng ở cả 3 bước.</div>
                    <div id="res-group-ffmpeg" style="display:flex;flex-direction:column;gap:8px;"></div>

                    <div style="font-size:13px;font-weight:600;color:var(--text-primary);margin:14px 0 2px;">3. Model nhận diện</div>
                    <div style="font-size:12px;color:var(--text-secondary);margin-bottom:8px;">Chỉ cần model đang chọn. Model càng lớn nghe càng chuẩn nhưng chạy chậm và tải nặng hơn. Đổi model rồi bấm Lưu cấu hình.</div>
                    <select id="cfg-whisper-model" style="width: 100%; margin-bottom: 8px;"></select>
                    <div id="res-group-model" style="display:flex;flex-direction:column;gap:8px;"></div>

                    <div style="font-size:13px;font-weight:600;color:var(--text-primary);margin:14px 0 2px;">4. Bộ dịch trên máy (llama.cpp)</div>
                    <div style="font-size:12px;color:var(--text-secondary);margin-bottom:8px;">Chỉ cần khi chọn Dịch trên máy: bộ chạy + model dịch đang chọn. Model lớn dịch tốt hơn nhưng nặng và cần card đồ họa mạnh hơn. Đổi model rồi bấm Lưu cấu hình.</div>
                    <div id="res-group-llm" style="display:flex;flex-direction:column;gap:8px;margin-bottom:8px;"></div>
                    <select id="cfg-local-llm" style="width: 100%; margin-bottom: 8px;"></select>
                    <div id="res-group-llm-model" style="display:flex;flex-direction:column;gap:8px;"></div>
                </div>
            </div>
        </div>

        <div class="settings-footer">
            <button id="btn-save-settings" class="btn-primary">Lưu cấu hình</button>
        </div>
    </div>
    `;
}

// ===== Tài nguyên (công cụ & model tải về) =====
let downloadingId = null;

function fmtMB(bytes) {
    return (bytes / 1048576).toFixed(0);
}

function loadResources(selectedModel, selectedLLM) {
    const App = window.go && window.go.main && window.go.main.App;
    if (!App) return;
    App.GetDataDir().then(dir => { document.getElementById('datadir-path').textContent = dir; });
    App.ListResources().then(list => {
        const sel = document.getElementById('cfg-whisper-model');
        const current = selectedModel || sel.value;
        sel.innerHTML = list.filter(r => r.group === 'model').map(r =>
            `<option value="${r.id}">${r.name} (~${r.size_mb} MB)${r.installed ? ' ✓ đã tải' : ''}</option>`).join('');
        sel.value = current;
        if (!sel.value) sel.value = 'base';

        const llmSel = document.getElementById('cfg-local-llm');
        const curLLM = selectedLLM !== undefined ? selectedLLM : llmSel.value;
        llmSel.innerHTML = '<option value="">Tự chọn theo máy (có card NVIDIA: 9B, không thì 4B)</option>' +
            list.filter(r => r.group === 'llm-model').map(r =>
                `<option value="${r.id}">${r.name} (~${r.size_mb} MB)${r.installed ? ' ✓ đã tải' : ''}</option>`).join('');
        llmSel.value = curLLM || '';

        const renderItem = r => {
            let status, action;
            if (downloadingId === r.id) {
                status = `<span class="res-status" style="color:var(--accent-cyan)">Đang tải...</span>`;
                action = `<button class="btn-secondary res-cancel" style="font-size:12px;padding:4px 12px;">Hủy</button>`;
            } else if (r.installed) {
                status = `<span class="res-status" style="color:#22c55e">${r.in_use ? 'Đang dùng' : 'Đã tải'}</span>`;
                action = `<button class="btn-secondary res-delete" data-id="${r.id}" style="font-size:12px;padding:4px 12px;" ${downloadingId ? 'disabled' : ''}>Xóa</button>`;
            } else {
                status = `<span class="res-status" style="color:var(--text-secondary)">Chưa tải</span>`;
                action = `<button class="btn-secondary res-download" data-id="${r.id}" style="font-size:12px;padding:4px 12px;" ${downloadingId ? 'disabled' : ''}>Tải</button>`;
            }
            return `<div class="res-item" data-id="${r.id}" style="border:1px solid var(--border-subtle);border-radius:8px;padding:8px 12px;">
                <div style="display:flex;align-items:center;gap:10px;">
                    <div style="flex:1;min-width:0;">
                        <div style="font-weight:600;">${r.name} <span style="color:var(--text-secondary);font-weight:400;">~${r.size_mb} MB</span></div>
                        <div style="font-size:12px;color:var(--text-secondary);">${r.desc}</div>
                    </div>
                    ${status}
                    ${action}
                </div>
                <div class="res-progress" style="display:${downloadingId === r.id ? 'block' : 'none'};margin-top:6px;">
                    <div style="height:4px;background:rgba(255,255,255,0.1);border-radius:2px;overflow:hidden;">
                        <div class="res-bar" style="height:100%;width:0%;background:var(--accent-cyan);transition:width .2s;"></div>
                    </div>
                    <div class="res-text" style="font-size:11px;color:var(--text-secondary);margin-top:2px;"></div>
                </div>
            </div>`;
        };
        for (const g of ['whisper', 'ffmpeg', 'model', 'llm', 'llm-model']) {
            document.getElementById('res-group-' + g).innerHTML = list.filter(r => r.group === g).map(renderItem).join('');
        }
    }).catch(err => console.error('Error listing resources:', err));
}

function setupResourceEvents() {
    const App = window.go && window.go.main && window.go.main.App;
    if (!App || !window.runtime) return;
    const listEl = document.getElementById('resource-list');
    listEl.addEventListener('click', (e) => {
        const btn = e.target.closest('button');
        if (!btn) return;
        if (btn.classList.contains('res-download')) {
            downloadingId = btn.dataset.id;
            loadResources();
            App.DownloadResource(btn.dataset.id);
        } else if (btn.classList.contains('res-cancel')) {
            App.CancelDownload();
        } else if (btn.classList.contains('res-delete')) {
            App.DeleteResource(btn.dataset.id)
                .then(() => { showToast('Đã xóa', 'success'); loadResources(); })
                .catch(err => showToast('Lỗi xóa: ' + err, 'error'));
        }
    });
    window.runtime.EventsOn('resource:progress', (p) => {
        if (downloadingId !== p.id) {
            downloadingId = p.id; // tải tự động khi chạy pipeline
            loadResources();
            return;
        }
        const item = listEl.querySelector(`.res-item[data-id="${p.id}"]`);
        if (!item) return;
        const pct = p.total > 0 ? Math.floor(p.done * 100 / p.total) : 0;
        item.querySelector('.res-bar').style.width = pct + '%';
        item.querySelector('.res-text').textContent = p.total > 0
            ? `${fmtMB(p.done)} / ${fmtMB(p.total)} MB (${pct}%)`
            : `${fmtMB(p.done)} MB`;
    });
    window.runtime.EventsOn('resource:done', (d) => {
        if (d.error) showToast(d.error, 'error');
        else showToast('Đã tải xong', 'success');
        downloadingId = null;
        loadResources();
    });
}

function initSettingsEvents() {
    if (window.go && window.go.main && window.go.main.App) {
        window.go.main.App.GetConfig().then(cfg => {
            document.getElementById('cfg-llm-base').value = cfg.llm_base_url || "";
            document.getElementById('cfg-llm-model').value = cfg.llm_model || "";
            document.getElementById('cfg-llm-key').value = cfg.llm_api_key || "";
            document.getElementById('cfg-tts-engine').value = cfg.tts_engine || "edge";
            document.getElementById('cfg-tts-voice').value = cfg.tts_voice || "vi-VN-HoaiMyNeural";
            document.getElementById('cfg-tts-rate').value = cfg.tts_rate || "+10%";
            document.getElementById('cfg-tts-max-speed').value = String(cfg.tts_max_speed || 1.3);
            
            // Show/hide voice based on engine
            const engineSelect = document.getElementById('cfg-tts-engine');
            const advancedGroup = document.getElementById('group-tts-advanced');
            engineSelect.addEventListener('change', () => {
                if (engineSelect.value === 'edge') {
                    advancedGroup.style.display = 'flex';
                } else {
                    advancedGroup.style.display = 'none';
                }
            });
            engineSelect.dispatchEvent(new Event('change'));

            // Dịch trên máy thì ẩn ô cấu hình API
            const trSelect = document.getElementById('cfg-translate-engine');
            trSelect.value = cfg.translate_engine || 'local';
            trSelect.addEventListener('change', () => {
                const local = trSelect.value === 'local';
                document.getElementById('group-llm-api').style.display = local ? 'none' : 'block';
                document.getElementById('translate-engine-desc').textContent = local
                    ? 'Dùng model Qwen3.5 chạy ngay trên máy bằng llama.cpp: không tốn tiền, không gửi phụ đề ra ngoài. Lần đầu dịch app tự tải bộ chạy (~37 MB) và model (2.6–5.4 GB, xem mục Tài nguyên). Dịch chậm hơn và kém hơn model lớn qua API một chút.'
                    : 'Gửi phụ đề tới server LLM tương thích OpenAI (proxy cục bộ dùng tài khoản ChatGPT/Grok, hoặc API trả phí).';
            });
            trSelect.dispatchEvent(new Event('change'));

            loadResources(cfg.whisper_model || "base", cfg.local_llm_model || "");
        }).catch(err => console.error("Error loading config:", err));
    }

    document.getElementById('btn-toggle-key').addEventListener('click', (e) => {
        const input = document.getElementById('cfg-llm-key');
        const icon = e.currentTarget.querySelector('i');
        if (input.type === 'password') {
            input.type = 'text';
            icon.className = 'ph ph-eye-slash';
        } else {
            input.type = 'password';
            icon.className = 'ph ph-eye';
        }
    });

    document.getElementById('btn-open-datadir').addEventListener('click', () => {
        if (window.go && window.go.main && window.go.main.App) window.go.main.App.OpenDataDir();
    });
    setupResourceEvents();

    document.getElementById('btn-save-settings').addEventListener('click', () => {
        if (!window.go || !window.go.main || !window.go.main.App) return;

        // Load config hiện tại trước để giữ nguyên các field không có trong form
        // (custom_styles, translation_style, tts_max_speed, ducking, cache, v.v.)
        window.go.main.App.GetConfig().then(existing => {
            // Lấy style đang chọn ở Home (nếu có)
            const homeSel = document.getElementById('home-style-select');
            const translationStyle = homeSel ? homeSel.value : (existing.translation_style || 'default');
            const newCfg = Object.assign({}, existing, {
                llm_base_url: document.getElementById('cfg-llm-base').value,
                llm_model: document.getElementById('cfg-llm-model').value,
                llm_api_key: document.getElementById('cfg-llm-key').value,
                tts_engine: document.getElementById('cfg-tts-engine').value,
                tts_voice: document.getElementById('cfg-tts-voice').value,
                tts_rate: document.getElementById('cfg-tts-rate').value,
                tts_max_speed: parseFloat(document.getElementById('cfg-tts-max-speed').value) || 1.3,
                whisper_model: document.getElementById('cfg-whisper-model').value,
                translate_engine: document.getElementById('cfg-translate-engine').value,
                local_llm_model: document.getElementById('cfg-local-llm').value,
                translation_style: translationStyle,
            });
            return window.go.main.App.SaveConfig(newCfg);
        }).then(() => {
            showToast('Đã lưu cấu hình thành công!', 'success');
            loadResources(document.getElementById('cfg-whisper-model').value, document.getElementById('cfg-local-llm').value);
        }).catch(err => {
            showToast('Lỗi lưu cấu hình: ' + err, 'error');
        });
    });

    // Voice Preview
    const audioPlayer = new Audio();
    document.getElementById('btn-preview-voice').addEventListener('click', (e) => {
        const btn = e.currentTarget;
        const icon = btn.querySelector('i');
        const engine = document.getElementById('cfg-tts-engine').value;
        const voice = document.getElementById('cfg-tts-voice').value;
        const rate = document.getElementById('cfg-tts-rate').value;

        if (window.go && window.go.main && window.go.main.App) {
            btn.disabled = true;
            icon.className = 'ph ph-spinner ph-spin';
            
            window.go.main.App.PreviewVoice(engine, voice, rate).then(base64data => {
                audioPlayer.src = base64data;
                audioPlayer.play();
                btn.disabled = false;
                icon.className = 'ph ph-speaker-high';
            }).catch(err => {
                showToast('Lỗi nghe thử: ' + err, 'error');
                btn.disabled = false;
                icon.className = 'ph ph-speaker-high';
            });
        }
    });

    // Test API Connection
    document.getElementById('btn-test-api').addEventListener('click', () => {
        const baseURL = document.getElementById('cfg-llm-base').value;
        const model = document.getElementById('cfg-llm-model').value;
        const key = document.getElementById('cfg-llm-key').value;
        const btn = document.getElementById('btn-test-api');

        if (!baseURL) {
            showToast('Vui lòng nhập Base URL trước!', 'warning');
            return;
        }

        btn.innerHTML = '<i class="ph ph-spinner ph-spin"></i> Đang...';
        btn.disabled = true;

        if (window.go && window.go.main && window.go.main.App) {
            window.go.main.App.TestLLMAPI(baseURL, model, key)
                .then(res => {
                    showToast(res, 'success');
                })
                .catch(err => {
                    showToast('Lỗi kết nối: ' + err, 'error');
                })
                .finally(() => {
                    btn.innerHTML = '<i class="ph ph-plugs-connected"></i> Kiểm tra';
                    btn.disabled = false;
                });
        } else {
            showToast('Backend chưa kết nối', 'error');
            btn.innerHTML = '<i class="ph ph-plugs-connected"></i> Kiểm tra';
            btn.disabled = false;
        }
    });

    // Phong cách dịch trong Settings
    initStylesSection();
}

// ==================== STYLE EDITOR ====================

// State của modal
let _styleModalData = { id: '', isBuiltin: false, builtinPrompt: '' };

// Tải danh sách phong cách và điền vào select (trang chủ + settings)
function loadStylesIntoSelect(selectEl, selectedId) {
    if (!window.go || !window.go.main || !window.go.main.App) return;
    window.go.main.App.ListStyles().then(styles => {
        if (!selectEl) return;
        selectEl.innerHTML = '';
        styles.forEach(s => {
            const opt = document.createElement('option');
            opt.value = s.id;
            // Thêm dấu ✎ cho custom/đã sửa
            opt.textContent = s.custom ? `✎ ${s.name}` : s.name;
            if (s.id === selectedId) opt.selected = true;
            selectEl.appendChild(opt);
        });
    }).catch(() => {});
}

// Ô chọn gắn phụ đề ở Bước 3: đọc từ config, đổi là lưu ngay
function initHomeSubtitleMode() {
    const sel = document.getElementById('home-subtitle-mode');
    if (!sel || !window.go || !window.go.main || !window.go.main.App) return;
    window.go.main.App.GetConfig().then(cfg => {
        sel.value = cfg.subtitle_mode || 'none';
    }).catch(() => {});
    sel.addEventListener('change', () => {
        window.go.main.App.GetConfig().then(cfg => {
            return window.go.main.App.SaveConfig(Object.assign({}, cfg, { subtitle_mode: sel.value }));
        }).catch(err => showToast('Lỗi lưu tùy chọn phụ đề: ' + err, 'error'));
    });
}

// Khởi động style picker ở home page
function initHomeStylePicker() {
    const sel = document.getElementById('home-style-select');
    if (!sel) return;
    // Lấy style đang lưu trong config làm giá trị mặc định
    if (window.go && window.go.main && window.go.main.App) {
        window.go.main.App.GetConfig().then(cfg => {
            loadStylesIntoSelect(sel, cfg.translation_style || 'anime');
        }).catch(() => loadStylesIntoSelect(sel, 'anime'));
    }
}

// Khởi động phần quản lý phong cách trong Settings
function initStylesSection() {
    document.getElementById('btn-new-style')?.addEventListener('click', () => openStyleModal(null));
    renderStyleList();
}

// Vẽ lại danh sách phong cách trong Settings
function renderStyleList() {
    const listEl = document.getElementById('style-list');
    if (!listEl || !window.go || !window.go.main || !window.go.main.App) return;

    window.go.main.App.ListStyles().then(styles => {
        listEl.innerHTML = '';
        styles.forEach(s => {
            const isOverridden = s.custom; // custom cùng ID builtin = đã ghi đè
            const row = document.createElement('div');
            row.style.cssText = 'display:flex;align-items:center;gap:8px;padding:10px 14px;border-radius:10px;background:rgba(255,255,255,0.03);border:1px solid var(--border-subtle);';
            row.innerHTML = `
                <div style="flex:1;min-width:0;">
                    <div style="font-size:13px;font-weight:600;display:flex;align-items:center;gap:6px;">
                        ${s.name}
                        ${isOverridden ? '<span style="font-size:10px;padding:1px 6px;border-radius:4px;background:rgba(0,240,255,0.1);color:var(--accent-cyan);font-weight:500;">đã sửa</span>' : ''}
                    </div>
                    <div style="font-size:11px;color:var(--text-muted);margin-top:2px;">${s.desc || ''}</div>
                </div>
                <button class="btn-secondary" onclick="openStyleModal('${s.id}')" style="font-size:12px;padding:4px 10px;gap:4px;white-space:nowrap;">
                    <i class="ph ph-pencil-simple"></i> Sửa
                </button>
                ${isOverridden ? `<button class="btn-secondary" onclick="resetBuiltinStyle('${s.id}')" style="font-size:12px;padding:4px 10px;gap:4px;white-space:nowrap;color:#facc15;">
                    <i class="ph ph-arrow-counter-clockwise"></i> Về gốc
                </button>` : ''}
                ${s.custom && !isBuiltinId(s.id) ? `<button onclick="deleteCustomStyle('${s.id}')" style="background:none;border:none;cursor:pointer;color:#f87171;padding:4px 6px;" title="Xoá phong cách này"><i class="ph ph-trash"></i></button>` : ''}
            `;
            listEl.appendChild(row);
        });
    }).catch(() => {});
}

// Các ID builtin
const _builtinIds = ['default','narration','costume','wuxia','timetravel','modern','horror','anime','korean','hollywood'];
function isBuiltinId(id) { return _builtinIds.includes(id); }

// Mở modal: id=null → tạo mới; id=string → sửa
function openStyleModal(id) {
    if (!window.go || !window.go.main || !window.go.main.App) return;

    window.go.main.App.ListStyles().then(styles => {
        const modal = document.getElementById('style-modal');
        const titleEl = document.getElementById('style-modal-title');
        const nameEl = document.getElementById('style-modal-name');
        const promptEl = document.getElementById('style-modal-prompt');
        const resetBtn = document.getElementById('btn-modal-reset');

        if (id === null) {
            // Tạo mới
            titleEl.textContent = 'Tạo phong cách mới';
            nameEl.value = '';
            promptEl.value = '';
            _styleModalData = { id: '', isBuiltin: false, builtinPrompt: '' };
            resetBtn.style.display = 'none';
        } else {
            const found = styles.find(s => s.id === id);
            if (!found) return;
            titleEl.textContent = isBuiltinId(id) ? `Sửa phong cách: ${found.name}` : `Sửa: ${found.name}`;
            nameEl.value = found.name;
            promptEl.value = found.prompt || '';
            _styleModalData = { id: found.id, isBuiltin: isBuiltinId(id), builtinPrompt: '' };

            // Lấy prompt gốc để nút "Về mặc định" hoạt động
            if (isBuiltinId(id)) {
                // Gọi backend lấy builtin prompt (trước khi có custom override)
                window.go.main.App.GetBuiltinStylePrompt(id).then(p => {
                    _styleModalData.builtinPrompt = p;
                    resetBtn.style.display = found.custom ? 'flex' : 'none';
                }).catch(() => {
                    resetBtn.style.display = 'none';
                });
            } else {
                resetBtn.style.display = 'none';
            }
        }

        modal.style.display = 'flex';
        setTimeout(() => promptEl.focus(), 50);
    });
}

function closeStyleModal() {
    document.getElementById('style-modal').style.display = 'none';
}

function resetStylePrompt() {
    if (_styleModalData.builtinPrompt) {
        document.getElementById('style-modal-prompt').value = _styleModalData.builtinPrompt;
    }
}

function saveStyleModal() {
    const nameEl = document.getElementById('style-modal-name');
    const promptEl = document.getElementById('style-modal-prompt');
    const name = nameEl.value.trim();
    const prompt = promptEl.value.trim();

    if (!name) { showToast('Vui lòng nhập tên phong cách!', 'warning'); return; }
    if (!prompt) { showToast('Vui lòng nhập nội dung prompt!', 'warning'); return; }

    const id = _styleModalData.id || ('custom_' + Date.now());
    const style = { id, name, desc: '', prompt };

    if (!window.go || !window.go.main || !window.go.main.App) return;

    const saveBtn = document.getElementById('btn-style-modal-save');
    saveBtn.disabled = true;
    saveBtn.innerHTML = '<i class="ph ph-spinner ph-spin"></i> Đang lưu...';

    window.go.main.App.SaveCustomStyle(style).then(() => {
        showToast('Đã lưu phong cách!', 'success');
        closeStyleModal();
        renderStyleList();
        // Cập nhật select ở trang chủ
        const homeSel = document.getElementById('home-style-select');
        if (homeSel) loadStylesIntoSelect(homeSel, homeSel.value);
    }).catch(err => {
        showToast('Lỗi lưu: ' + err, 'error');
    }).finally(() => {
        saveBtn.disabled = false;
        saveBtn.innerHTML = '<i class="ph ph-floppy-disk"></i> Lưu';
    });
}

function deleteCustomStyle(id) {
    if (!confirm('Xoá phong cách này không?')) return;
    window.go.main.App.DeleteCustomStyle(id).then(() => {
        showToast('Đã xoá phong cách.', 'success');
        renderStyleList();
        const homeSel = document.getElementById('home-style-select');
        if (homeSel) loadStylesIntoSelect(homeSel, homeSel.value);
    }).catch(err => showToast('Lỗi xoá: ' + err, 'error'));
}

function resetBuiltinStyle(id) {
    if (!confirm('Đặt lại prompt về mặc định gốc của phong cách này không?')) return;
    window.go.main.App.DeleteCustomStyle(id).then(() => {
        showToast('Đã đặt lại về prompt gốc.', 'success');
        renderStyleList();
        const homeSel = document.getElementById('home-style-select');
        if (homeSel) loadStylesIntoSelect(homeSel, id);
    }).catch(err => showToast('Lỗi: ' + err, 'error'));
}

// Đóng modal khi click nền
document.addEventListener('click', (e) => {
    const modal = document.getElementById('style-modal');
    if (modal && e.target === modal) closeStyleModal();
});
