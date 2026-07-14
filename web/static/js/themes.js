function applyTheme(theme) {
	const isLight = document.documentElement.dataset.theme.endsWith('-light');
	document.documentElement.dataset.theme = isLight ? theme + '-light' : theme;
	const link = document.querySelector('link[href*="/static/css/themes/"]');
	if (link) link.href = '/static/css/themes/' + theme + '.css';
	notifyServiceWorkerSettingsChanged();
}

function applyAccent(accent) {
	document.documentElement.dataset.accent = accent;
	notifyServiceWorkerSettingsChanged();
}

function toggleLightMode() {
	const current = document.documentElement.dataset.theme;
	const isLight = current.endsWith('-light');
	document.documentElement.dataset.theme = isLight
		? current.slice(0, -6)
		: current + '-light';
	notifyServiceWorkerSettingsChanged();
}

function notifyServiceWorkerSettingsChanged() {
	if (navigator.serviceWorker && navigator.serviceWorker.controller) {
		navigator.serviceWorker.controller.postMessage({ type: 'settings-changed' });
	}
}
