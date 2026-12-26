// Display Controller - Theme Controller (Light / Dark / Auto)

(function() {
    const setupThemeController = () => {
        const modeIndicator = document.getElementById('theme-mode-indicator');
        const switches = document.querySelectorAll('input[name="theme-mode-switch"]');

        const getSavedMode = () => {
            try {
                return localStorage.getItem('theme_mode') || localStorage.getItem('rfid_theme_mode') || 'auto';
            } catch (e) {
                return 'auto';
            }
        };

        const saveMode = (mode) => {
            try {
                localStorage.setItem('theme_mode', mode);
                document.cookie = `theme_mode=${encodeURIComponent(mode)};path=/;max-age=31536000;SameSite=Lax`;
            } catch (e) {}
        };

        const applyTheme = (mode) => {
            const isDark = (mode === 'dark' || mode === 'darkmode') || 
                           (mode === 'auto' && window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
            const activeTheme = isDark ? 'dark' : 'light';
            const doc = document.documentElement;

            doc.setAttribute('data-theme', activeTheme);
            doc.setAttribute('data-theme-mode', mode);

            if (isDark) {
                doc.classList.add('dark');
                doc.classList.remove('light');
            } else {
                doc.classList.add('light');
                doc.classList.remove('dark');
            }

            if (modeIndicator) {
                modeIndicator.textContent = mode;
            }

            switches.forEach((radio) => {
                radio.checked = (radio.value === mode);
            });
        };

        const currentMode = getSavedMode();
        applyTheme(currentMode);

        switches.forEach((radio) => {
            // Also handle label clicks
            const label = radio.closest('label');
            if (label) {
                label.addEventListener('click', () => {
                    radio.checked = true;
                    radio.dispatchEvent(new Event('change', { bubbles: true }));
                });
            }

            radio.addEventListener('change', (e) => {
                if (e.target.checked) {
                    const newMode = e.target.value;
                    saveMode(newMode);
                    applyTheme(newMode);

                    // Close dropdown if open
                    const dropdown = document.getElementById('theme-mode-dropdown');
                    if (dropdown) {
                        const elem = document.activeElement;
                        if (elem && elem.blur) elem.blur();
                    }
                }
            });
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
