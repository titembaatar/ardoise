function applyTheme(theme) {
    document.documentElement.dataset.theme = theme;
    const link = document.querySelector('link[href*="/static/css/themes/"]');
    if (link) link.href = '/static/css/themes/' + theme + '.css';
}

function applyAccent(accent) {
    document.documentElement.dataset.accent = accent;
}
