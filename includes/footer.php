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
        if (!modal) return;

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

        titleEl.textContent = title;
        descEl.textContent = message;
        btnOk.textContent = confirmText;
        btnCancel.textContent = cancelText;

        // Reset class icon & button
        iconContainer.className = 'app-confirm-icon type-' + type;
        btnOk.className = 'btn ' + (type === 'danger' ? 'btn-danger' : (type === 'warning' ? 'btn-primary' : 'btn-primary'));

        if (type === 'danger') {
            iconSvg.innerHTML = '<polyline points="3 6 5 6 21 6"></polyline><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"></path><line x1="10" y1="11" x2="10" y2="17"></line><line x1="14" y1="11" x2="14" y2="17"></line>';
        } else if (type === 'warning') {
            iconSvg.innerHTML = '<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path><line x1="12" y1="9" x2="12" y2="13"></line><line x1="12" y1="17" x2="12.01" y2="17"></line>';
        } else {
            iconSvg.innerHTML = '<circle cx="12" cy="12" r="10"></circle><line x1="12" y1="16" x2="12" y2="12"></line><line x1="12" y1="8" x2="12.01" y2="8"></line>';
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

    document.getElementById('appConfirmBtnOk').addEventListener('click', function() {
        if (typeof currentConfirmCallback === 'function') {
            currentConfirmCallback();
        }
        closeConfirmModal();
    });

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
            iconSvg = '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>';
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
    // Intercept Native confirm(...) Globally
    // ==========================================
    document.addEventListener('click', function(e) {
        if (e.target.closest('#appConfirmModal')) return;

        const btn = e.target.closest('a, button, input[type="submit"]');
        if (!btn) return;
        if (btn.dataset.appConfirmed === 'true') return;

        let confirmMsg = btn.getAttribute('data-confirm');
        let isFormSubmit = false;

        // Check button inline onclick
        if (!confirmMsg) {
            const rawOnclick = btn.getAttribute('onclick') || '';
            const match = rawOnclick.match(/confirm\(\s*(?:['"`](.*?)['"`]|([^)]+))\s*\)/i);
            if (match) {
                confirmMsg = match[1] || match[2];
            }
        }

        // Check enclosing form onsubmit
        const form = btn.form || btn.closest('form');
        if (!confirmMsg && form && (btn.type === 'submit' || btn.tagName === 'BUTTON' || btn.tagName === 'INPUT')) {
            const rawOnsubmit = form.getAttribute('onsubmit') || '';
            const match = rawOnsubmit.match(/confirm\(\s*(?:['"`](.*?)['"`]|([^)]+))\s*\)/i);
            if (match && form.dataset.appConfirmed !== 'true') {
                confirmMsg = match[1] || match[2];
                isFormSubmit = true;
            }
        }

        if (confirmMsg) {
            e.preventDefault();
            e.stopImmediatePropagation();

            const isDanger = /hapus|delete|keluar|lepas|batal/i.test(confirmMsg);
            const isWarning = /yakin|warning/i.test(confirmMsg);

            showConfirmModal({
                title: isDanger ? 'Konfirmasi Hapus' : 'Konfirmasi Tindakan',
                message: confirmMsg,
                type: isDanger ? 'danger' : (isWarning ? 'warning' : 'primary'),
                confirmText: isDanger ? 'Ya, Hapus' : 'Ya, Lanjutkan',
                cancelText: 'Batal',
                onConfirm: function() {
                    btn.dataset.appConfirmed = 'true';
                    if (btn.tagName === 'A' && btn.href && !btn.href.startsWith('javascript:')) {
                        window.location.href = btn.href;
                    } else if (form) {
                        form.dataset.appConfirmed = 'true';
                        if (btn.name && btn.value) {
                            let hidden = form.querySelector('input[data-sub-btn="' + btn.name + '"]');
                            if (!hidden) {
                                hidden = document.createElement('input');
                                hidden.type = 'hidden';
                                hidden.name = btn.name;
                                hidden.setAttribute('data-sub-btn', btn.name);
                                form.appendChild(hidden);
                            }
                            hidden.value = btn.value;
                        }
                        form.onsubmit = null;
                        HTMLFormElement.prototype.submit.call(form);
                    } else {
                        btn.click();
                    }
                }
            });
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
        const confirmModal = document.getElementById('appConfirmModal');
        if (confirmModal && confirmModal.classList.contains('active') && e.target === confirmModal) {
            closeConfirmModal();
        }
    });
</script>
<script src="<?= BASE_URL ?>/assets/js/app.js"></script>
<script src="<?= BASE_URL ?>/assets/js/ai-assistant.js"></script>
</body>
</html>

