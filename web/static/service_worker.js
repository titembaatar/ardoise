const SHELL_CACHE = 'ardoise-shell-v1';
const LIVE_CACHE = 'ardoise-live-v1';

const SHELL_ASSETS = [
  '/static/css/main.css',
  '/static/js/ui.js',
  '/static/js/tab.js',
  '/static/js/pinpad.js',
  '/static/js/live.js',
  '/static/icons/icon-192.png',
  '/static/icons/icon-512.png',
  '/static/icons/icon-180.png',
];

const LIVE_DATA_PATTERNS = [
  /^\/$/,
  /^\/tabs\/\d+$/,
  /^\/fragments\/tabs$/,
  /^\/fragments\/tabs\/\d+$/,
  /^\/fragments\/picker$/,
];

function isLiveDataPath(pathname) {
  return LIVE_DATA_PATTERNS.some((re) => re.test(pathname));
}

self.addEventListener('install', (event) => {
  self.skipWaiting();
  event.waitUntil(
    caches.open(SHELL_CACHE).then((cache) => cache.addAll(SHELL_ASSETS))
  );
});

self.addEventListener('activate', (event) => {
  const currentCaches = [SHELL_CACHE, LIVE_CACHE];
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(
        keys.filter((k) => !currentCaches.includes(k)).map((k) => caches.delete(k))
      )
    )
  );
  self.clients.claim();
});

self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url);

  if (SHELL_ASSETS.includes(url.pathname)) {
    event.respondWith(handleShellAsset(event.request));
    return;
  }

  if (event.request.method === 'GET' && isLiveDataPath(url.pathname)) {
    event.respondWith(handleLiveData(event.request));
    return;
  }
});

self.addEventListener('message', (event) => {
  if (event.data && event.data.type === 'tabs-changed') {
    event.waitUntil(sweepActiveTabs());
  }
});

async function handleShellAsset(request) {
  return caches.open(SHELL_CACHE).then((cache) =>
    cache.match(request).then((cached) => {
      const networkFetch = fetch(request)
        .then((response) => {
          cache.put(request, response.clone());
          return response;
        })
        .catch(() => cached);

      return cached || networkFetch;
    })
  );
}

async function handleLiveData(request) {
  return fetch(request)
    .then((response) => {
      if (response.ok) {
        const copy = response.clone();
        caches.open(LIVE_CACHE).then((cache) => cache.put(request, copy));
      }
      return response;
    })
    .catch(async () => {
      const cache = await caches.open(LIVE_CACHE);
      const cached = await cache.match(request);
      if (cached) return cached;
      throw new Error('offline and no cached copy available');
    });
}

async function sweepActiveTabs() {
  let response;
  try {
    response = await fetch('/fragments/tabs');
  } catch {
    return;
  }
  if (!response.ok) return;

  const cache = await caches.open(LIVE_CACHE);
  await cache.put('/fragments/tabs', response.clone());

  const html = await response.text();
  const activeIds = new Set();
  for (const match of html.matchAll(/\/tabs\/(\d+)/g)) {
    activeIds.add(match[1]);
  }

  await Promise.all(
    [...activeIds].map(async (id) => {
      try {
        const tabResponse = await fetch(`/tabs/${id}`);
        if (tabResponse.ok) {
          await cache.put(`/tabs/${id}`, tabResponse);
        }
      } catch {
      }
    })
  );

  const cachedKeys = await cache.keys();
  await Promise.all(
    cachedKeys
    .filter((req) => {
      const match = new URL(req.url).pathname.match(/^\/tabs\/(\d+)$/);
      return match && !activeIds.has(match[1]);
    })
    .map((req) => cache.delete(req))
  );
}
