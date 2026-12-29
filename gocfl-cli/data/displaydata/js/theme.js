// Display Controller - Theme Controller (Light / Dark / Auto)

(function() {
    const getCookie = (name) => {
        const match = document.cookie.match(new RegExp('(?:^|;\\s*)' + name + '=([^;]+)'));
        return match ? decodeURIComponent(match[1]) : null;
    };

    const normalizeMode = (mode) => {
        if (mode === 'dark' || mode === 'darkmode') return 'dark';
        if (mode === 'light' || mode === 'lightmode') return 'light';
        return 'auto';
    };

    const setupThemeController = () => {
        const modeIndicator = document.getElementById('theme-mode-indicator');
        const switches = document.querySelectorAll('input[name="theme-mode-switch"]');
        const themeButtons = document.querySelectorAll('button.theme-btn[data-set-theme], [data-set-theme]');

        const getSavedMode = () => {
            try {
                const stored = localStorage.getItem('theme_mode') || localStorage.getItem('rfid_theme_mode');
                if (stored) return normalizeMode(stored);
            } catch (e) {}
            const fromCookie = getCookie('theme_mode') || getCookie('rfid_theme_mode');
            if (fromCookie) return normalizeMode(fromCookie);
            return 'auto';
        };

        const saveMode = (mode) => {
            try {
                localStorage.setItem('theme_mode', mode);
                document.cookie = `theme_mode=${encodeURIComponent(mode)};path=/;max-age=31536000;SameSite=Lax`;
            } catch (e) {}
        };

        const applyToDocument = (doc, mode, activeTheme, isDark) => {
            doc.setAttribute('data-theme', activeTheme);
            doc.setAttribute('data-theme-mode', mode);

            if (isDark) {
                doc.classList.add('dark');
                doc.classList.remove('light');
            } else {
                doc.classList.add('light');
                doc.classList.remove('dark');
            }
        };

        const applyTheme = (rawMode) => {
            const mode = normalizeMode(rawMode);
            const isDark = (mode === 'dark') ||
                           (mode === 'auto' && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
            const activeTheme = isDark ? 'dark' : 'light';

            applyToDocument(document.documentElement, mode, activeTheme, isDark);

            const detailIframe = document.getElementById('detailIframe');
            if (detailIframe) {
                try {
                    if (detailIframe.contentDocument && detailIframe.contentDocument.documentElement) {
                        applyToDocument(detailIframe.contentDocument.documentElement, mode, activeTheme, isDark);
                    }
                } catch (e) {}
            }

            if (modeIndicator) {
                modeIndicator.textContent = mode;
            }

            switches.forEach((radio) => {
                radio.checked = (normalizeMode(radio.value) === mode);
            });

            themeButtons.forEach((btn) => {
                const btnMode = normalizeMode(btn.getAttribute('data-set-theme'));
                if (btnMode === mode) {
                    btn.classList.add('active', 'menu-active');
                    btn.setAttribute('aria-pressed', 'true');
                } else {
                    btn.classList.remove('active', 'menu-active');
                    btn.setAttribute('aria-pressed', 'false');
                }
            });
        };

        const setMode = (mode) => {
            const normalized = normalizeMode(mode);
            saveMode(normalized);
            applyTheme(normalized);

            const elem = document.activeElement;
            if (elem && typeof elem.blur === 'function') {
                elem.blur();
            }
        };

        const currentMode = getSavedMode();
        applyTheme(currentMode);

        themeButtons.forEach((btn) => {
            btn.addEventListener('click', (e) => {
                e.preventDefault();
                const newMode = btn.getAttribute('data-set-theme');
                if (newMode) {
                    setMode(newMode);
                }
            });
        });

        switches.forEach((radio) => {
            const label = radio.closest('label');
            if (label) {
                label.addEventListener('click', () => {
                    radio.checked = true;
                    radio.dispatchEvent(new Event('change', { bubbles: true }));
                });
            }

            radio.addEventListener('change', (e) => {
                if (e.target.checked) {
                    setMode(e.target.value);
                }
            });
        });

        window.addEventListener('storage', (e) => {
            if (e.key === 'theme_mode' || e.key === 'rfid_theme_mode') {
                applyTheme(e.newValue || 'auto');
            }
        });

        if (window.matchMedia) {
            window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
                if (getSavedMode() === 'auto') {
                    applyTheme('auto');
                }
            });
        }
    };

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', setupThemeController);
    } else {
        setupThemeController();
    }

    window.setupThemeController = setupThemeController;
})();
