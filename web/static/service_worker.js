const SHELL_CACHE = 'ardoise-shell-v1';
const LIVE_CACHE  = 'ardoise-live-v1';

const SHELL_ASSETS = [
  '/static/css/main.css',
  '/static/js/ui.js',
  '/static/js/tab.js',
  '/static/js/pinpad.js',
  '/static/js/offline_queue.js',
  '/static/js/tabs_merge.js',
  '/static/js/live.js',
  '/static/js/basket.js',
  '/static/js/queue_sync.js',
  '/static/js/service_worker_register.js',
  '/static/icons/icon-192.png',
  '/static/icons/icon-512.png',
  '/static/icons/icon-180.png',
];

const LIVE_DATA_PATTERNS = [
  /^\/$/,
  /^\/tabs\/\d+$/,
  /^\/rounds\/new$/,
  /^\/tabs\/\d+\/rounds\/new$/,
  /^\/fragments\/tabs$/,
  /^\/fragments\/tabs\/\d+$/,
  /^\/fragments\/picker$/,
];

const IGNORE_SEARCH_PATTERNS = [
  /^\/rounds\/new$/,
  /^\/tabs\/\d+\/rounds\/new$/,
];

function isLiveDataPath(pathname) {
  return LIVE_DATA_PATTERNS.some((re) => re.test(pathname));
}

function shouldIgnoreSearch(pathname) {
  return IGNORE_SEARCH_PATTERNS.some((re) => re.test(pathname));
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
    event.respondWith(handleLiveData(event.request, url.pathname));
    return;
  }
});

self.addEventListener('message', (event) => {
  if (!event.data) return;

  if (event.data.type === 'tabs-changed') {
    event.waitUntil(sweepActiveTabs());
  }

  if (event.data.type === 'sweep-picker') {
    event.waitUntil(sweepPickerFragments());
  }
});

async function handleShellAsset(request) {
  const cache  = await caches.open(SHELL_CACHE);
  const cached = await cache.match(request);
  const networkFetch = fetch(request)
    .then((response) => {
      cache.put(request, response.clone());
      return response;
    })
    .catch(() => cached);
  return cached || networkFetch;
}

async function handleLiveData(request, pathname) {
  try {
    const response = await fetch(request);
    if (response.ok) {
      const copy  = response.clone();
      const cache = await caches.open(LIVE_CACHE);
      await cache.put(request, copy);

      if (pathname === '/' || pathname === '/fragments/tabs') {
        sweepActiveTabs();
      }
    }
    return response;
  } catch {
    const cache  = await caches.open(LIVE_CACHE);
    const ignoreSearch = shouldIgnoreSearch(pathname);
    const cached = await cache.match(request, { ignoreSearch });
    if (cached) return cached;
    throw new Error('offline and no cached copy available');
  }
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

  const html      = await response.text();
  const activeIds = new Set();
  for (const match of html.matchAll(/\/tabs\/(\d+)/g)) {
    activeIds.add(match[1]);
  }

  await Promise.all(
    [...activeIds].map(async (id) => {
      try {
        const res = await fetch(`/tabs/${id}`);
        if (res.ok) await cache.put(`/tabs/${id}`, res);
      } catch {}
    })
  );

  const keys = await cache.keys();
  await Promise.all(
    keys
    .filter((req) => {
      const m = new URL(req.url).pathname.match(/^\/tabs\/(\d+)$/);
      return m && !activeIds.has(m[1]);
    })
    .map((req) => cache.delete(req))
  );
}

async function sweepPickerFragments() {
  const cache = await caches.open(LIVE_CACHE);
  const keys = await cache.keys();
  const roundPageKey = keys.find((req) =>
    new URL(req.url).pathname.endsWith('/rounds/new')
  );
  if (!roundPageKey) return;
  const roundPage = await cache.match(roundPageKey);
  if (!roundPage) return;
  const html    = await roundPage.text();
  const catUrls = new Set();
  for (const match of html.matchAll(/hx-get="(\/fragments\/picker\?cat_id=\d+[^\"]*)"/g)) {
    catUrls.add(match[1]);
  }

  await Promise.all(
    [...catUrls].map(async (catPath) => {
      try {
        const catResponse = await fetch(catPath);
        if (!catResponse.ok) return;
        await cache.put(catPath, catResponse.clone());

        const catHtml = await catResponse.text();
        const subUrls = new Set();
        for (const match of catHtml.matchAll(/hx-get="(\/fragments\/picker\?cat_id=\d+&sub_cat_id=\d+[^\"]*)"/g)) {
          subUrls.add(match[1]);
        }

        await Promise.all(
          [...subUrls].map(async (subPath) => {
            try {
              const subResponse = await fetch(subPath);
              if (subResponse.ok) await cache.put(subPath, subResponse);
            } catch {}
          })
        );
      } catch {}
    })
  );
}
