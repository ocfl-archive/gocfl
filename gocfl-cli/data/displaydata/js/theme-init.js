/**
 * Early Theme Initializer for Display Controller (FOUC Prevention).
 * Executes synchronously in the <head> before rendering to prevent layout or color flashes.
 */
(function() {
    function getCookie(name) {
        var match = document.cookie.match(new RegExp('(?:^|;\\s*)' + name + '=([^;]+)'));
        return match ? decodeURIComponent(match[1]) : null;
    }

    function getStorage(name) {
        try { return localStorage.getItem(name); } catch(e) { return null; }
    }

    function resolveTheme(mode) {
        if (mode === 'dark' || mode === 'darkmode') return 'dark';
        if (mode === 'light' || mode === 'lightmode') return 'light';
        var isDark = Boolean(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
        return isDark ? 'dark' : 'light';
    }

    function syncTheme() {
        var doc = document.documentElement;
        var mode = getStorage('theme_mode') || getCookie('theme_mode') || getStorage('rfid_theme_mode') || getCookie('rfid_theme_mode') || doc.getAttribute('data-theme-mode') || 'auto';
        var activeTheme = resolveTheme(mode);

        doc.setAttribute('data-theme', activeTheme);
        doc.setAttribute('data-theme-mode', mode);

        if (activeTheme === 'dark') {
            doc.classList.add('dark');
            doc.classList.remove('light');
        } else {
            doc.classList.add('light');
            doc.classList.remove('dark');
        }
    }

    syncTheme();
})();
