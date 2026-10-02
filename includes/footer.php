        </div>
    </main>
</div>

<!-- On-Page DOM Spotlight Highlighter ("Di Kotakin Langsung di Halaman") -->
<div id="spotlightMask" class="spotlight-mask-overlay" style="display: none;" role="dialog" aria-modal="true">
    <div id="spotlightBox" class="spotlight-box"></div>
    <div id="spotlightPopover" class="spotlight-popover">
        <div class="spotlight-popover-header">
            <span class="spotlight-step-tag" id="spotlightStepTag">Langkah 1 dari 6</span>
            <button type="button" class="spotlight-btn-close" onclick="closeSpotlightTour(true)" aria-label="Tutup Panduan">&times;</button>
        </div>
        <div class="spotlight-popover-body">
            <div class="spotlight-popover-title-row">
                <div class="spotlight-popover-icon" id="spotlightIcon"></div>
                <h3 class="spotlight-popover-title" id="spotlightTitle">Judul Panduan</h3>
            </div>
            <p class="spotlight-popover-desc" id="spotlightDesc">Deskripsi langkah panduan.</p>
            <div class="spotlight-popover-tip" id="spotlightTip">
                <svg class="spotlight-tip-icon" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                <span id="spotlightTipText">Tips singkat fitur ini.</span>
            </div>
        </div>
        <div class="spotlight-popover-footer">
            <div class="spotlight-dots" id="spotlightDots"></div>
            <div class="spotlight-actions">
                <button type="button" class="spotlight-btn-skip" onclick="closeSpotlightTour(true)">Lewati</button>
                <button type="button" class="spotlight-btn-prev" id="spotlightBtnPrev" onclick="prevSpotlightStep()">Sebelumnya</button>
                <button type="button" class="spotlight-btn-next" id="spotlightBtnNext" onclick="nextSpotlightStep()">
                    <span id="spotlightNextLabel">Lanjut</span>
                    <svg id="spotlightNextIcon" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="9 18 15 12 9 6"/></svg>
                </button>
            </div>
        </div>
    </div>
</div>

<!-- Custom Modern Logout Confirmation Modal -->
<div id="logoutConfirmModal" class="logout-modal-overlay" role="dialog" aria-modal="true" aria-labelledby="logoutModalTitle">
    <div class="logout-modal-card">
        <div class="logout-modal-icon-wrap">
            <div class="logout-modal-icon">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
                    <polyline points="16 17 21 12 16 7"></polyline>
                    <line x1="21" y1="12" x2="9" y2="12"></line>
                </svg>
            </div>
        </div>
        <div class="logout-modal-content">
            <h3 id="logoutModalTitle" class="logout-modal-title">Konfirmasi Keluar</h3>
            <p class="logout-modal-desc">
                Apakah Anda yakin ingin mengakhiri sesi dan keluar dari akun TugasKu?
            </p>
        </div>
        <div class="logout-modal-actions">
            <button type="button" class="btn btn-secondary logout-btn-cancel" onclick="closeLogoutModal()">
                Tetap di Sini
            </button>
            <a href="<?= BASE_URL ?>/auth/logout" class="btn btn-danger logout-btn-confirm" id="confirmLogoutLink" onclick="triggerLogoutAnimation(event, this)">
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
                    <polyline points="16 17 21 12 16 7"></polyline>
                    <line x1="21" y1="12" x2="9" y2="12"></line>
                </svg>
                Ya, Keluar
            </a>
        </div>
    </div>
</div>

<!-- Fullscreen Modern Logout Transition Overlay -->
<div id="logoutScreenOverlay" class="logout-screen-overlay" aria-hidden="true">
    <div class="logout-screen-backdrop"></div>
    <div class="logout-screen-card">
        <div class="logout-spinner-wrap">
            <div class="logout-spinner-ring"></div>
            <div class="logout-screen-icon-center">
                <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"></rect>
                    <path d="M7 11V7a5 5 0 0 1 10 0v4"></path>
                </svg>
            </div>
        </div>
        <div class="logout-screen-brand">
            Tugas<span style="font-style: italic; color: #818cf8;">Ku</span><span style="color: #818cf8;">.</span>
        </div>
        <h3 class="logout-screen-title">Mengamankan Sesi...</h3>
        <p class="logout-screen-sub">Menutup akun secara aman dan menghapus data sesi aktif.</p>
        <div class="logout-progress-bar">
            <div class="logout-progress-fill"></div>
        </div>
    </div>
</div>

<!-- Universal Modern Confirmation Modal Styles (Self-Contained for Live Reliability) -->
<style>
.app-confirm-overlay {
    position: fixed !important;
    inset: 0 !important;
    background: rgba(15, 23, 42, 0.65) !important;
    backdrop-filter: blur(6px) !important;
    -webkit-backdrop-filter: blur(6px) !important;
    display: none !important;
    align-items: center !important;
    justify-content: center !important;
    z-index: 999999 !important;
    padding: 1.25rem !important;
    opacity: 0 !important;
    transition: opacity 0.25s cubic-bezier(0.16, 1, 0.3, 1) !important;
    box-sizing: border-box !important;
}
.app-confirm-overlay.active {
    display: flex !important;
    opacity: 1 !important;
}
.app-confirm-card {
    background: #ffffff !important;
    border-radius: 20px !important;
    box-shadow: 0 25px 60px -15px rgba(15, 23, 42, 0.25), 0 0 0 1px rgba(15, 23, 42, 0.08) !important;
    width: 100% !important;
    max-width: 440px !important;
    padding: 2rem !important;
    text-align: center !important;
    transform: scale(0.92) translateY(12px) !important;
    transition: transform 0.28s cubic-bezier(0.16, 1, 0.3, 1), opacity 0.28s ease !important;
    box-sizing: border-box !important;
    color: #1e293b !important;
}
.app-confirm-overlay.active .app-confirm-card {
    transform: scale(1) translateY(0) !important;
}
.app-confirm-icon-wrap {
    display: flex !important;
    justify-content: center !important;
    margin-bottom: 1.25rem !important;
}
.app-confirm-icon {
    width: 60px !important;
    height: 60px !important;
    border-radius: 18px !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
}
.app-confirm-icon.type-danger {
    background: #fee2e2 !important;
    color: #dc2626 !important;
}
.app-confirm-icon.type-warning {
    background: #fef3c7 !important;
    color: #d97706 !important;
}
.app-confirm-icon.type-primary {
    background: #e0e7ff !important;
    color: #4f46e5 !important;
}
.app-confirm-title {
    font-size: 1.25rem !important;
    font-weight: 700 !important;
    color: #0f172a !important;
    margin: 0 0 0.5rem 0 !important;
    line-height: 1.35 !important;
}
.app-confirm-desc {
    font-size: 0.95rem !important;
    color: #64748b !important;
    line-height: 1.5 !important;
    margin: 0 0 1.75rem 0 !important;
    word-break: break-word !important;
}
.app-confirm-actions {
    display: flex !important;
    gap: 0.75rem !important;
    justify-content: center !important;
}
.app-confirm-actions .btn {
    flex: 1 !important;
    padding: 0.75rem 1rem !important;
    font-size: 0.95rem !important;
    font-weight: 600 !important;
    border-radius: 12px !important;
    cursor: pointer !important;
    border: none !important;
    transition: all 0.15s ease !important;
    text-align: center !important;
    text-decoration: none !important;
    display: inline-flex !important;
    align-items: center !important;
    justify-content: center !important;
    line-height: 1.4 !important;
}
.app-confirm-actions .btn-secondary {
    background: #f1f5f9 !important;
    color: #475569 !important;
}
.app-confirm-actions .btn-secondary:hover {
    background: #e2e8f0 !important;
    color: #1e293b !important;
}
.app-confirm-actions .btn-danger {
    background: #dc2626 !important;
    color: #ffffff !important;
}
.app-confirm-actions .btn-danger:hover {
    background: #b91c1c !important;
}
.app-confirm-actions .btn-primary {
    background: #4f46e5 !important;
    color: #ffffff !important;
}
.app-confirm-actions .btn-primary:hover {
    background: #4338ca !important;
}

/* Toast container inline styles to guarantee display */
.app-toast-container {
    position: fixed !important;
    bottom: 24px !important;
    right: 24px !important;
    z-index: 999999 !important;
    display: flex !important;
    flex-direction: column !important;
    gap: 10px !important;
    max-width: 90vw !important;
    width: 380px !important;
    pointer-events: none !important;
}
.app-toast {
    pointer-events: auto !important;
    background: #ffffff !important;
    border-radius: 12px !important;
    padding: 12px 16px !important;
    box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.1), 0 0 0 1px rgba(0,0,0,0.06) !important;
    display: flex !important;
    align-items: center !important;
    gap: 12px !important;
    animation: toastSlideIn 0.3s ease-out !important;
    transition: all 0.25s ease !important;
}
.app-toast.toast-hiding {
    opacity: 0 !important;
    transform: translateY(10px) scale(0.95) !important;
}
@keyframes toastSlideIn {
    from { opacity: 0; transform: translateY(16px); }
    to { opacity: 1; transform: translateY(0); }
}

/* Upload & Processing Progress Modal */
.app-upload-overlay {
    position: fixed !important;
    inset: 0 !important;
    background: rgba(15, 23, 42, 0.72) !important;
    backdrop-filter: blur(8px) !important;
    -webkit-backdrop-filter: blur(8px) !important;
    display: none;
    align-items: center !important;
    justify-content: center !important;
    z-index: 10000000 !important;
    padding: 1.25rem !important;
    box-sizing: border-box !important;
    opacity: 0 !important;
    transition: opacity 0.25s cubic-bezier(0.16, 1, 0.3, 1) !important;
}
.app-upload-overlay.active {
    display: flex !important;
    opacity: 1 !important;
}
.app-upload-card {
    background: #ffffff !important;
    border-radius: 20px !important;
    box-shadow: 0 25px 60px -15px rgba(15, 23, 42, 0.35), 0 0 0 1px rgba(15, 23, 42, 0.08) !important;
    width: 100% !important;
    max-width: 440px !important;
    padding: 1.75rem !important;
    transform: scale(0.92) translateY(12px) !important;
    transition: transform 0.28s cubic-bezier(0.16, 1, 0.3, 1) !important;
    box-sizing: border-box !important;
    color: #1e293b !important;
}
.app-upload-overlay.active .app-upload-card {
    transform: scale(1) translateY(0) !important;
}
.app-upload-header {
    display: flex !important;
    align-items: center !important;
    gap: 1rem !important;
    margin-bottom: 1.25rem !important;
}
.app-upload-icon-wrap {
    position: relative !important;
    width: 52px !important;
    height: 52px !important;
    flex-shrink: 0 !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
}
.app-upload-spinner {
    position: absolute !important;
    inset: 0 !important;
    border: 3px solid rgba(79, 70, 229, 0.15) !important;
    border-top-color: #4f46e5 !important;
    border-radius: 50% !important;
    animation: appUploadSpin 0.9s linear infinite !important;
}
.app-upload-icon-center {
    width: 38px !important;
    height: 38px !important;
    background: #eef2ff !important;
    border-radius: 50% !important;
    display: flex !important;
    align-items: center !important;
    justify-content: center !important;
    color: #4f46e5 !important;
    transition: all 0.25s ease !important;
}
.app-upload-icon-wrap.success .app-upload-spinner {
    display: none !important;
}
.app-upload-icon-wrap.success .app-upload-icon-center {
    background: #d1fae5 !important;
    color: #059669 !important;
}
.app-upload-icon-wrap.error .app-upload-spinner {
    display: none !important;
}
.app-upload-icon-wrap.error .app-upload-icon-center {
    background: #fee2e2 !important;
    color: #dc2626 !important;
}
@keyframes appUploadSpin {
    to { transform: rotate(360deg); }
}
.app-upload-title {
    font-size: 1.12rem !important;
    font-weight: 700 !important;
    color: #0f172a !important;
    margin: 0 0 0.2rem 0 !important;
    line-height: 1.3 !important;
}
.app-upload-desc {
    font-size: 0.82rem !important;
    color: #64748b !important;
    margin: 0 !important;
    line-height: 1.4 !important;
    white-space: nowrap !important;
    overflow: hidden !important;
    text-overflow: ellipsis !important;
}
.app-upload-bar-track {
    background: #f1f5f9 !important;
    height: 10px !important;
    border-radius: 999px !important;
    overflow: hidden !important;
    position: relative !important;
    margin: 0.6rem 0 !important;
}
.app-upload-bar-fill {
    height: 100% !important;
    border-radius: 999px !important;
    background: linear-gradient(90deg, #4f46e5 0%, #06b6d4 100%) !important;
    background-size: 200% 100% !important;
    animation: appUploadBarShimmer 2s linear infinite !important;
    transition: width 0.25s ease-out !important;
}
.app-upload-bar-fill.success {
    background: #10b981 !important;
}
.app-upload-bar-fill.error {
    background: #ef4444 !important;
}
@keyframes appUploadBarShimmer {
    0% { background-position: 100% 0; }
    100% { background-position: -100% 0; }
}
.app-upload-info-row {
    display: flex !important;
    justify-content: space-between !important;
    align-items: center !important;
    font-size: 0.82rem !important;
    font-weight: 600 !important;
}
.app-upload-percent {
    color: #4f46e5 !important;
    font-variant-numeric: tabular-nums !important;
}
.app-upload-size {
    color: #64748b !important;
    font-size: 0.78rem !important;
}
.app-upload-status-hint {
    display: flex !important;
    align-items: center !important;
    gap: 0.45rem !important;
    font-size: 0.8rem !important;
    color: #475569 !important;
    margin-top: 0.4rem !important;
}
.app-upload-pulse-dot {
    width: 7px !important;
    height: 7px !important;
    border-radius: 50% !important;
    background: #4f46e5 !important;
    animation: appUploadPulse 1.4s ease-in-out infinite !important;
    flex-shrink: 0 !important;
}
@keyframes appUploadPulse {
    0%, 100% { transform: scale(0.9); opacity: 0.5; }
    50% { transform: scale(1.3); opacity: 1; }
}
</style>

<!-- Universal Modern Confirmation Modal -->
<div id="appConfirmModal" class="app-confirm-overlay" role="dialog" aria-modal="true" aria-labelledby="appConfirmTitle">
    <div class="app-confirm-card">
        <div class="app-confirm-icon-wrap">
            <div class="app-confirm-icon type-danger" id="appConfirmIcon">
                <svg id="appConfirmIconSvg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
                    <polyline points="3 6 5 6 21 6"></polyline>
                    <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path>
                    <line x1="10" y1="11" x2="10" y2="17"></line>
                    <line x1="14" y1="11" x2="14" y2="17"></line>
                </svg>
            </div>
        </div>
        <h3 id="appConfirmTitle" class="app-confirm-title">Konfirmasi Tindakan</h3>
        <p id="appConfirmDesc" class="app-confirm-desc">Apakah Anda yakin ingin melanjutkan tindakan ini?</p>
        <div class="app-confirm-actions">
            <button type="button" class="btn btn-secondary" id="appConfirmBtnCancel" onclick="closeConfirmModal()">Batal</button>
            <button type="button" class="btn btn-danger" id="appConfirmBtnOk">Ya, Lanjutkan</button>
        </div>
    </div>
</div>

<!-- Universal Modern Upload & Processing Progress Modal -->
<div id="appUploadProgressModal" class="app-upload-overlay" role="dialog" aria-modal="true" style="display: none;">
    <div class="app-upload-card">
        <div class="app-upload-header">
            <div class="app-upload-icon-wrap" id="uploadProgressIconWrap">
                <div class="app-upload-spinner" id="uploadProgressSpinner"></div>
                <div class="app-upload-icon-center" id="uploadProgressIconCenter">
                    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
                        <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path>
                        <polyline points="17 8 12 3 7 8"></polyline>
                        <line x1="12" y1="3" x2="12" y2="15"></line>
                    </svg>
                </div>
            </div>
            <div class="app-upload-text-group" style="flex: 1; min-width: 0;">
                <h3 class="app-upload-title" id="uploadProgressTitle">Mengunggah Berkas...</h3>
                <p class="app-upload-desc" id="uploadProgressDesc">Mengirim berkas dan data ke server TugasKu...</p>
            </div>
        </div>

        <div class="app-upload-progress-section">
            <div class="app-upload-info-row">
                <span class="app-upload-percent" id="uploadProgressPercent">0%</span>
                <span class="app-upload-size" id="uploadProgressSize">0 KB / 0 KB</span>
            </div>
            <div class="app-upload-bar-track">
                <div class="app-upload-bar-fill" id="uploadProgressBarFill" style="width: 0%;"></div>
            </div>
            <div class="app-upload-status-hint" id="uploadProgressHint">
                <span class="app-upload-pulse-dot" id="uploadProgressDot"></span>
                <span id="uploadProgressHintText">Mengirim berkas ke server...</span>
            </div>
        </div>

        <div class="app-upload-actions" id="uploadProgressActions" style="display: none; margin-top: 1.25rem; text-align: right;">
            <button type="button" class="btn btn-secondary btn-sm" onclick="closeUploadProgressModal()">Tutup</button>
        </div>
    </div>
</div>

<!-- Floating Toast Container -->
<div id="appToastContainer" class="app-toast-container"></div>

<script>
    window.BASE_URL = '<?= BASE_URL ?>';

    // ==========================================
    // Universal App Confirmation Modal
    // ==========================================
    let currentConfirmCallback = null;

    window.showConfirmModal = function(options) {
        options = options || {};
        const modal = document.getElementById('appConfirmModal');
        if (!modal) {
            if (typeof options.onConfirm === 'function') options.onConfirm();
            return;
        }

        const titleEl = document.getElementById('appConfirmTitle');
        const descEl = document.getElementById('appConfirmDesc');
        const btnOk = document.getElementById('appConfirmBtnOk');
        const btnCancel = document.getElementById('appConfirmBtnCancel');
        const iconContainer = document.getElementById('appConfirmIcon');
        const iconSvg = document.getElementById('appConfirmIconSvg');

        const title = options.title || 'Konfirmasi Tindakan';
        const message = options.message || 'Apakah Anda yakin ingin melanjutkan?';
        const type = options.type || 'danger'; // 'danger' | 'warning' | 'primary'
        const confirmText = options.confirmText || (type === 'danger' ? 'Ya, Hapus' : 'Konfirmasi');
        const cancelText = options.cancelText || 'Batal';

        if (titleEl) titleEl.textContent = title;
        if (descEl) descEl.textContent = message;
        if (btnOk) {
            btnOk.textContent = confirmText;
            btnOk.className = 'btn ' + (type === 'danger' ? 'btn-danger' : (type === 'warning' ? 'btn-primary' : 'btn-primary'));
        }
        if (btnCancel) btnCancel.textContent = cancelText;

        if (iconContainer) iconContainer.className = 'app-confirm-icon type-' + type;

        if (iconSvg) {
            if (type === 'danger') {
                iconSvg.innerHTML = '<polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line>';
            } else if (type === 'warning') {
                iconSvg.innerHTML = '<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path><line x1="12" y1="9" x2="12" y2="13"></line><line x1="12" y1="17" x2="12.01" y2="17"></line>';
            } else {
                iconSvg.innerHTML = '<circle cx="12" cy="12" r="10"></circle><line x1="12" y1="16" x2="12" y2="12"></line><line x1="12" y1="8" x2="12.01" y2="8"></line>';
            }
        }

        currentConfirmCallback = options.onConfirm || null;

        modal.classList.add('active');
        document.body.style.overflow = 'hidden';
    };

    window.closeConfirmModal = function() {
        const modal = document.getElementById('appConfirmModal');
        if (modal) {
            modal.classList.remove('active');
            document.body.style.overflow = '';
        }
        currentConfirmCallback = null;
    };

    const confirmBtnOkEl = document.getElementById('appConfirmBtnOk');
    if (confirmBtnOkEl) {
        confirmBtnOkEl.addEventListener('click', function() {
            const cb = currentConfirmCallback;
            closeConfirmModal();
            if (typeof cb === 'function') {
                cb();
            }
        });
    }

    // ==========================================
    // Universal Toast Notification
    // ==========================================
    window.showToast = function(message, type, duration) {
        type = type || 'success';
        duration = duration || 3500;
        const container = document.getElementById('appToastContainer');
        if (!container) return;

        const toast = document.createElement('div');
        toast.className = 'app-toast';

        let iconSvg = '';
        if (type === 'success') {
            iconSvg = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="20 6 9 17 4 12"/></svg>';
        } else if (type === 'error') {
            iconSvg = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>';
        } else if (type === 'warning') {
            iconSvg = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>';
        } else {
            iconSvg = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>';
        }

        toast.innerHTML = `
            <div class="app-toast-icon ${type}">${iconSvg}</div>
            <div class="app-toast-message">${message}</div>
            <button type="button" class="app-toast-close" onclick="this.closest('.app-toast').remove()">&times;</button>
        `;

        container.appendChild(toast);

        setTimeout(function() {
            toast.classList.add('toast-hiding');
            setTimeout(function() {
                if (toast.parentNode) toast.remove();
            }, 260);
        }, duration);
    };

    window.copyToClipboard = function(text, successMsg) {
        if (!text) return;
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).then(function() {
                showToast(successMsg || 'Tautan berhasil disalin ke clipboard!', 'success');
            }).catch(function() {
                promptFallback(text);
            });
        } else {
            promptFallback(text);
        }
        function promptFallback(val) {
            prompt('Salin tautan berikut:', val);
        }
    };

    // ==========================================
    // Reliable Confirmed Action Executor
    // ==========================================
    function executeConfirmedAction(btn, form) {
        if (!btn && !form) return;
        try {
            if (btn) btn.dataset.appConfirmed = 'true';
            if (form) form.dataset.appConfirmed = 'true';

            // If it's a link (<a>), check if it's an action link targeting /proses
            if (btn && btn.tagName === 'A') {
                const targetUrl = btn.href || btn.getAttribute('href');
                if (targetUrl && !targetUrl.startsWith('javascript:')) {
                    const isActionLink = targetUrl.includes('/proses?action=') || 
                                         targetUrl.includes('/proses.php?action=') || 
                                         targetUrl.includes('delete=') || 
                                         targetUrl.includes('delete_task=') || 
                                         targetUrl.includes('action=delete');

                    if (isActionLink) {
                        const topLine = document.getElementById('appTopProgressLine');
                        if (topLine) { topLine.style.width = '70%'; topLine.style.opacity = '1'; }

                        fetch(targetUrl + (targetUrl.includes('?') ? '&' : '?') + 'ajax=1', {
                            headers: { 'X-Requested-With': 'XMLHttpRequest' }
                        }).then(r => r.json()).then(res => {
                            if (topLine) { topLine.style.width = '100%'; setTimeout(() => { topLine.style.opacity = '0'; topLine.style.width = '0'; }, 300); }
                            if (res.success) {
                                showToast(res.message || 'Tindakan berhasil dilakukan.', 'success');
                                setTimeout(() => {
                                    if (res.redirect) window.location.href = res.redirect;
                                    else window.location.reload();
                                }, 350);
                            } else {
                                showToast(res.message || 'Gagal memproses tindakan.', 'error');
                            }
                        }).catch(() => {
                            window.location.href = targetUrl;
                        });
                        return;
                    }
                    window.location.href = targetUrl;
                    return;
                }
            }

            // If it's part of a form, submit cleanly via AJAX
            if (form) {
                if (typeof window.submitFormWithAjaxAndProgress === 'function') {
                    window.submitFormWithAjaxAndProgress(form);
                    return;
                }
                form.onsubmit = null;
                HTMLFormElement.prototype.submit.call(form);
                return;
            }

            // Fallback for standalone button
            if (btn) {
                btn.removeAttribute('onclick');
                btn.click();
            }
        } catch (err) {
            console.error('Error executing confirmed action:', err);
            if (btn && btn.tagName === 'A' && btn.href) {
                window.location.href = btn.href;
            }
        }
    }

    function decodeHtmlEntities(str) {
        if (!str) return '';
        const txt = document.createElement('textarea');
        txt.innerHTML = str;
        return txt.value;
    }

    // ==========================================
    // Intercept Native confirm(...) Globally with Fail-Safe
    // ==========================================
    document.addEventListener('click', function(e) {
        if (e.target.closest('#appConfirmModal') || e.target.closest('#logoutConfirmModal')) return;

        const btn = e.target.closest('a, button, input[type="submit"]');
        if (!btn) return;
        if (btn.dataset.appConfirmed === 'true') return;

        let confirmMsg = btn.getAttribute('data-confirm');
        let isFormSubmit = false;

        // Check button inline onclick
        if (!confirmMsg) {
            const rawOnclick = btn.getAttribute('onclick') || '';
            const match = rawOnclick.match(/confirm\(\s*(?:['"`]([\s\S]*?)['"`]|([^)]+))\s*\)/i);
            if (match) {
                confirmMsg = (match[1] || match[2] || '').trim();
            }
        }

        // Check enclosing form onsubmit
        const form = btn.form || btn.closest('form');
        if (!confirmMsg && form && (btn.type === 'submit' || btn.tagName === 'BUTTON' || btn.tagName === 'INPUT')) {
            const rawOnsubmit = form.getAttribute('onsubmit') || '';
            const match = rawOnsubmit.match(/confirm\(\s*(?:['"`]([\s\S]*?)['"`]|([^)]+))\s*\)/i);
            if (match && form.dataset.appConfirmed !== 'true') {
                confirmMsg = (match[1] || match[2] || '').trim();
                isFormSubmit = true;
            }
        }

        if (confirmMsg) {
            confirmMsg = decodeHtmlEntities(confirmMsg);

            e.preventDefault();
            e.stopImmediatePropagation();

            const isDanger = /hapus|delete|keluar|lepas|batal/i.test(confirmMsg);
            const isWarning = /yakin|warning/i.test(confirmMsg);

            const modal = document.getElementById('appConfirmModal');
            // Fail-safe: if modal DOM element is missing or inactive, fallback to native confirm
            if (!modal) {
                if (window.confirm(confirmMsg)) {
                    executeConfirmedAction(btn, form);
                }
                return false;
            }

            try {
                showConfirmModal({
                    title: isDanger ? 'Konfirmasi Hapus' : 'Konfirmasi Tindakan',
                    message: confirmMsg,
                    type: isDanger ? 'danger' : (isWarning ? 'warning' : 'primary'),
                    confirmText: isDanger ? 'Ya, Hapus' : 'Ya, Lanjutkan',
                    cancelText: 'Batal',
                    onConfirm: function() {
                        executeConfirmedAction(btn, form);
                    }
                });
            } catch (modalErr) {
                console.error('showConfirmModal failed, falling back to native confirm:', modalErr);
                if (window.confirm(confirmMsg)) {
                    executeConfirmedAction(btn, form);
                }
            }
            return false;
        }
    }, true);

    function openLogoutModal(event) {
        if (event) event.preventDefault();
        const modal = document.getElementById('logoutConfirmModal');
        if (modal) {
            modal.classList.add('active');
            document.body.style.overflow = 'hidden';
        }
    }

    function closeLogoutModal() {
        const modal = document.getElementById('logoutConfirmModal');
        if (modal) {
            modal.classList.remove('active');
            document.body.style.overflow = '';
        }
    }

    function triggerLogoutAnimation(event, link) {
        if (event) event.preventDefault();
        const targetUrl = link ? link.getAttribute('href') : (window.BASE_URL + '/auth/logout');
        closeLogoutModal();

        const overlay = document.getElementById('logoutScreenOverlay');
        if (overlay) {
            overlay.classList.add('active');
            document.body.style.overflow = 'hidden';
        }

        setTimeout(function() {
            window.location.href = targetUrl;
        }, 850);
    }

    document.addEventListener('keydown', function(e) {
        if (e.key === 'Escape') {
            closeLogoutModal();
            closeConfirmModal();
        }
    });

    document.addEventListener('click', function(e) {
        const modal = document.getElementById('logoutConfirmModal');
        if (modal && modal.classList.contains('active') && e.target === modal) {
            closeLogoutModal();
        }
    });
    // ==========================================
    // Universal AJAX Upload with Real-time Progress Bar
    // ==========================================
    let lastClickedSubmitButton = null;
    document.addEventListener('click', function(e) {
        const btn = e.target.closest('button[type="submit"], input[type="submit"]');
        if (btn) lastClickedSubmitButton = btn;
    }, true);

    function formatUploadSize(bytes) {
        if (!bytes || bytes <= 0) return '0 KB';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return (bytes / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i];
    }

    function openUploadProgressModal(options) {
        options = options || {};
        const modal = document.getElementById('appUploadProgressModal');
        if (!modal) return;

        const titleEl = document.getElementById('uploadProgressTitle');
        const descEl = document.getElementById('uploadProgressDesc');
        const percentEl = document.getElementById('uploadProgressPercent');
        const sizeEl = document.getElementById('uploadProgressSize');
        const barFill = document.getElementById('uploadProgressBarFill');
        const hintText = document.getElementById('uploadProgressHintText');
        const dot = document.getElementById('uploadProgressDot');
        const actions = document.getElementById('uploadProgressActions');
        const iconWrap = document.getElementById('uploadProgressIconWrap');
        const iconCenter = document.getElementById('uploadProgressIconCenter');

        if (titleEl) titleEl.textContent = options.title || 'Mengunggah Berkas...';
        if (descEl) descEl.textContent = options.desc || 'Mengirim berkas dan data ke server...';
        if (percentEl) percentEl.textContent = '0%';
        if (sizeEl) sizeEl.textContent = options.totalBytes ? ('0 KB / ' + formatUploadSize(options.totalBytes)) : 'Sedang memproses...';
        if (barFill) {
            barFill.style.width = '0%';
            barFill.className = 'app-upload-bar-fill';
        }
        if (hintText) hintText.textContent = options.hint || 'Mengirim berkas ke server...';
        if (dot) dot.style.display = 'inline-block';
        if (actions) actions.style.display = 'none';

        if (iconWrap) iconWrap.className = 'app-upload-icon-wrap';
        if (iconCenter) {
            iconCenter.innerHTML = '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"></path><polyline points="17 8 12 3 7 8"></polyline><line x1="12" y1="3" x2="12" y2="15"></line></svg>';
        }

        modal.style.display = 'flex';
        requestAnimationFrame(() => modal.classList.add('active'));
        document.body.style.overflow = 'hidden';
    }

    function updateUploadProgress(percent, loaded, total) {
        const percentEl = document.getElementById('uploadProgressPercent');
        const sizeEl = document.getElementById('uploadProgressSize');
        const barFill = document.getElementById('uploadProgressBarFill');

        if (percentEl) percentEl.textContent = percent + '%';
        if (sizeEl && total) sizeEl.textContent = formatUploadSize(loaded) + ' / ' + formatUploadSize(total);
        if (barFill) barFill.style.width = Math.min(100, Math.max(0, percent)) + '%';
    }

    function setUploadProgressHint(text) {
        const hintText = document.getElementById('uploadProgressHintText');
        if (hintText) hintText.textContent = text;
    }

    function showUploadSuccess(message) {
        const titleEl = document.getElementById('uploadProgressTitle');
        const descEl = document.getElementById('uploadProgressDesc');
        const percentEl = document.getElementById('uploadProgressPercent');
        const barFill = document.getElementById('uploadProgressBarFill');
        const hintText = document.getElementById('uploadProgressHintText');
        const dot = document.getElementById('uploadProgressDot');
        const iconWrap = document.getElementById('uploadProgressIconWrap');
        const iconCenter = document.getElementById('uploadProgressIconCenter');

        if (titleEl) titleEl.textContent = 'Berhasil Disimpan!';
        if (descEl) descEl.textContent = message || 'Data telah berhasil disimpan ke sistem TugasKu.';
        if (percentEl) percentEl.textContent = '100%';
        if (barFill) {
            barFill.style.width = '100%';
            barFill.classList.add('success');
        }
        if (hintText) hintText.textContent = 'Mengalihkan halaman...';
        if (dot) dot.style.display = 'none';

        if (iconWrap) iconWrap.className = 'app-upload-icon-wrap success';
        if (iconCenter) {
            iconCenter.innerHTML = '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>';
        }
    }

    function showUploadError(message) {
        const titleEl = document.getElementById('uploadProgressTitle');
        const descEl = document.getElementById('uploadProgressDesc');
        const barFill = document.getElementById('uploadProgressBarFill');
        const hintText = document.getElementById('uploadProgressHintText');
        const dot = document.getElementById('uploadProgressDot');
        const actions = document.getElementById('uploadProgressActions');
        const iconWrap = document.getElementById('uploadProgressIconWrap');
        const iconCenter = document.getElementById('uploadProgressIconCenter');

        if (titleEl) titleEl.textContent = 'Gagal Menyimpan';
        if (descEl) descEl.textContent = message || 'Terjadi kesalahan saat memproses data.';
        if (barFill) barFill.classList.add('error');
        if (hintText) hintText.textContent = 'Silakan periksa kembali berkas atau input formulir Anda.';
        if (dot) dot.style.display = 'none';
        if (actions) actions.style.display = 'block';

        if (iconWrap) iconWrap.className = 'app-upload-icon-wrap error';
        if (iconCenter) {
            iconCenter.innerHTML = '<svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>';
        }
    }

    function closeUploadProgressModal() {
        const modal = document.getElementById('appUploadProgressModal');
        if (modal) {
            modal.classList.remove('active');
            setTimeout(() => {
                modal.style.display = 'none';
                document.body.style.overflow = '';
            }, 250);
        }
    }

    // Top Progress Line for non-upload AJAX actions
    let topLine = document.getElementById('appTopProgressLine');
    if (!topLine) {
        topLine = document.createElement('div');
        topLine.id = 'appTopProgressLine';
        topLine.style.cssText = 'position:fixed;top:0;left:0;height:3px;width:0;background:linear-gradient(90deg,#4f46e5,#06b6d4);z-index:100000000;transition:width 0.3s ease,opacity 0.3s ease;pointer-events:none;opacity:0;';
        document.body.appendChild(topLine);
    }

    window.alert = function(msg) {
        if (typeof window.showToast === 'function') {
            window.showToast(msg, 'warning');
        }
    };

    window.submitFormWithAjaxAndProgress = function(form) {
        const actionUrl = form.getAttribute('action') || window.location.href;
        const method = (form.getAttribute('method') || 'POST').toUpperCase();
        const formData = new FormData(form);

        if (lastClickedSubmitButton && lastClickedSubmitButton.form === form && lastClickedSubmitButton.name) {
            formData.append(lastClickedSubmitButton.name, lastClickedSubmitButton.value || '');
        }

        formData.set('ajax', '1');

        let totalBytes = 0;
        let fileCount = 0;
        let sampleFileName = '';
        form.querySelectorAll('input[type="file"]').forEach(input => {
            if (input.files && input.files.length > 0) {
                for (let i = 0; i < input.files.length; i++) {
                    totalBytes += input.files[i].size;
                    fileCount++;
                    if (!sampleFileName) sampleFileName = input.files[i].name;
                }
            }
        });

        const hasUpload = fileCount > 0 && totalBytes > 0;
        if (hasUpload) {
            openUploadProgressModal({
                title: 'Mengunggah Berkas...',
                desc: fileCount === 1 ? sampleFileName : (fileCount + ' berkas dipilih'),
                hasFiles: true,
                totalBytes: totalBytes
            });
        } else {
            if (topLine) {
                topLine.style.width = '70%';
                topLine.style.opacity = '1';
            }
        }

        const submitBtns = form.querySelectorAll('button[type="submit"], input[type="submit"]');
        submitBtns.forEach(btn => {
            btn.disabled = true;
            if (!hasUpload && !btn.dataset.origHtml) {
                btn.dataset.origHtml = btn.innerHTML;
                btn.innerHTML = '<span style="display:inline-block;width:12px;height:12px;border:2px solid currentColor;border-top-color:transparent;border-radius:50%;animation:appUploadSpin 0.8s linear infinite;margin-right:6px;vertical-align:middle;"></span> Menyimpan...';
            }
        });

        const xhr = new XMLHttpRequest();
        xhr.open(method, actionUrl, true);
        xhr.setRequestHeader('X-Requested-With', 'XMLHttpRequest');
        xhr.setRequestHeader('Accept', 'application/json, text/javascript, */*; q=0.01');

        xhr.upload.onprogress = function(evt) {
            if (hasUpload && evt.lengthComputable) {
                const percent = Math.min(99, Math.round((evt.loaded / evt.total) * 100));
                updateUploadProgress(percent, evt.loaded, evt.total);
                if (percent >= 99) {
                    setUploadProgressHint('Menyimpan data dan memverifikasi berkas...');
                }
            }
        };

        xhr.onload = function() {
            submitBtns.forEach(btn => {
                btn.disabled = false;
                if (btn.dataset.origHtml) {
                    btn.innerHTML = btn.dataset.origHtml;
                    delete btn.dataset.origHtml;
                }
            });

            if (topLine) {
                topLine.style.width = '100%';
                setTimeout(() => { topLine.style.opacity = '0'; topLine.style.width = '0'; }, 300);
            }

            let res = null;
            try {
                res = JSON.parse(xhr.responseText);
            } catch (err) {}

            if (xhr.status >= 200 && xhr.status < 400) {
                if (res && res.success === false) {
                    if (hasUpload) showUploadError(res.message || 'Gagal memproses data.');
                    showToast(res.message || 'Gagal memproses data.', 'error');
                    return;
                }

                // Tutup modal aktif jika ada
                document.querySelectorAll('.modal-overlay.active').forEach(m => m.classList.remove('active'));
                document.body.style.overflow = '';

                const successMsg = (res && res.message) ? res.message : 'Berhasil disimpan!';
                if (hasUpload) {
                    showUploadSuccess(successMsg);
                }
                showToast(successMsg, 'success');

                let targetRedirect = (res && res.redirect) ? res.redirect : null;
                const appBaseUrl = '<?= BASE_URL ?>';
                if (targetRedirect && targetRedirect.startsWith('/') && appBaseUrl && !targetRedirect.startsWith(appBaseUrl)) {
                    targetRedirect = appBaseUrl + targetRedirect;
                }
                setTimeout(function() {
                    if (targetRedirect) {
                        window.location.href = targetRedirect;
                    } else {
                        window.location.reload();
                    }
                }, hasUpload ? 500 : 350);
            } else {
                const errMsg = (res && res.message) ? res.message : ('Terjadi kesalahan server (' + xhr.status + ')');
                if (hasUpload) showUploadError(errMsg);
                showToast(errMsg, 'error');
            }
        };

        xhr.onerror = function() {
            submitBtns.forEach(btn => {
                btn.disabled = false;
                if (btn.dataset.origHtml) {
                    btn.innerHTML = btn.dataset.origHtml;
                    delete btn.dataset.origHtml;
                }
            });
            if (topLine) {
                topLine.style.opacity = '0';
                topLine.style.width = '0';
            }
            if (hasUpload) showUploadError('Gagal menghubungi server. Periksa koneksi internet Anda.');
            showToast('Koneksi terputus atau gagal terhubung ke server.', 'error');
        };

        xhr.send(formData);
    };

    // Global Form Interceptor for AJAX and Progress
    document.addEventListener('submit', function(e) {
        const form = e.target;
        if (!form || form.tagName !== 'FORM') return;

        if (form.dataset.noAjax === 'true') return;

        const hasFileInputs = Array.from(form.querySelectorAll('input[type="file"]')).some(input => input.files && input.files.length > 0);
        const isMultipart = form.enctype && form.enctype.toLowerCase().includes('multipart');
        const actionUrl = form.getAttribute('action') || '';
        const isProsesOrUpload = actionUrl.includes('upload') || actionUrl.includes('proses');
        const isExplicitAjax = form.dataset.ajax === 'true';

        if (!hasFileInputs && !isMultipart && !isProsesOrUpload && !isExplicitAjax) {
            return;
        }

        if (form.checkValidity && !form.checkValidity()) {
            return;
        }

        e.preventDefault();
        submitFormWithAjaxAndProgress(form);
    }, false);
</script>
<script src="<?= BASE_URL ?>/assets/js/app.js"></script>
<script src="<?= BASE_URL ?>/assets/js/ai-assistant.js"></script>
</body>
</html>

