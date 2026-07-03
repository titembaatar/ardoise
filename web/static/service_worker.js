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
  /^\/tabs\/temp-[0-9a-f-]+$/,
  /^\/rounds\/new$/,
  /^\/tabs\/\d+\/rounds\/new$/,
  /^\/fragments\/tabs$/,
  /^\/fragments\/tabs\/\d+$/,
  /^\/fragments\/picker$/,
];

function isLiveDataPath(pathname) {
  return LIVE_DATA_PATTERNS.some((re) => re.test(pathname));
}

function cacheKeyFor(request, pathname) {
  if (/^\/rounds\/new$/.test(pathname) || /^\/tabs\/\d+\/rounds\/new$/.test(pathname)) {
    return '/rounds/new';
  }
  if (/^\/tabs\/temp-[0-9a-f-]+$/.test(pathname)) {
    return '/tabs/temp-shell';
  }
  return request;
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

  if (event.data.type === 'warm-cache') {
    event.waitUntil(warmCache());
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
  const key = cacheKeyFor(request, pathname);
  if (/^\/tabs\/temp-[0-9a-f-]+$/.test(pathname)) {
    const cache  = await caches.open(LIVE_CACHE);
    const cached = await cache.match(key);
    if (cached) return cached;
  }

  try {
    const response = await fetch(request);
    if (response.ok) {
      const copy  = response.clone();
      const cache = await caches.open(LIVE_CACHE);
      await cache.put(key, copy);

      if (pathname === '/' || pathname === '/fragments/tabs') {
        sweepActiveTabs();
      }
    }
    return response;
  } catch {
    const cache  = await caches.open(LIVE_CACHE);
    const cached = await cache.match(key);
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
      const p = new URL(req.url).pathname;
      const realTab = p.match(/^\/tabs\/(\d+)$/);
      if (realTab) return !activeIds.has(realTab[1]);
      if (/^\/tabs\/temp-[0-9a-f-]+$/.test(p)) return true;
      return false;
    })
    .map((req) => cache.delete(req))
  );
}

async function warmCache() {
  const cache = await caches.open(LIVE_CACHE);
  if (!(await cache.match('/rounds/new'))) {
    try {
      const res = await fetch('/rounds/new');
      if (res.ok) await cache.put('/rounds/new', res.clone());
    } catch {}
  }

  if (!(await cache.match('/tabs/temp-shell'))) {
    try {
      const res = await fetch('/tabs/temp-00000000-0000-0000-0000-000000000000');
      if (res.ok) await cache.put('/tabs/temp-shell', res.clone());
    } catch {}
  }

  let categoriesRes;
  try {
    categoriesRes = await fetch('/api/categories');
  } catch {
    return;
  }
  if (!categoriesRes.ok) return;

  const categories = await categoriesRes.json();

  await Promise.all(
    categories.map(async (cat) => {
      const catPath = `/fragments/picker?cat_id=${cat.Id}`;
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
