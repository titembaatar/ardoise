if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/service_worker.js').catch((err) => {
    console.error('Service worker registration failed:', err);
  });

  if (window.location.pathname.endsWith('/rounds/new')) {
    navigator.serviceWorker.ready.then((registration) => {
      registration.active?.postMessage({
        type: 'sweep-picker',
        url: window.location.href,
      });
    });
  }
}
