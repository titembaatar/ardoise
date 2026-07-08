function applyTheme(theme) {
    const isLight = document.documentElement.dataset.theme.endsWith('-light');
    document.documentElement.dataset.theme = isLight ? theme + '-light' : theme;
    const link = document.querySelector('link[href*="/static/css/themes/"]');
    if (link) link.href = '/static/css/themes/' + theme + '.css';
}

function toggleLightMode() {
    const current = document.documentElement.dataset.theme;
    const isLight = current.endsWith('-light');
    document.documentElement.dataset.theme = isLight
        ? current.slice(0, -6)
        : current + '-light';
}

function applyAccent(accent) {
    document.documentElement.dataset.accent = accent;
}
