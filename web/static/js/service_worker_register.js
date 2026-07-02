if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/service_worker.js').catch((err) => {
    console.error('Service worker registration failed:', err);
  });

  navigator.serviceWorker.ready.then((registration) => {
    registration.active?.postMessage({ type: 'warm-cache' });
  });
}
