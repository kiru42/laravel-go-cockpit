// cockpit-go service worker: notifications and the offline view.
// Pages are network first: a page that answered is kept (its HTML, and its Inertia JSON for in-app visits), so
// without network the last version of each page visited comes back. Built assets are cache first (their names
// change with each build). Writes are never cached: the page queues offline ticks itself (lib/outbox.ts).
const PAGES = 'cockpit-go-pages-v1';
const ASSETS = 'cockpit-go-assets-v1';
const SHELL = ['/manifest.webmanifest', '/icons/icon-192.png'];

self.addEventListener('install', (event) => {
    event.waitUntil(
        caches
            .open(ASSETS)
            .then((c) => c.addAll(SHELL))
            .then(() => self.skipWaiting()),
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) => Promise.all(keys.filter((k) => ![PAGES, ASSETS].includes(k)).map((k) => caches.delete(k))))
            .then(() => self.clients.claim()),
    );
});

// an Inertia visit and a full page load of the same URL answer different bodies: two keys
const pageKey = (request) => {
    const url = new URL(request.url);
    url.hash = '';
    return request.headers.get('X-Inertia') ? `${url.href}#inertia` : url.href;
};

async function networkFirst(request) {
    const cache = await caches.open(PAGES);
    try {
        const response = await fetch(request);
        if (response.ok && response.type === 'basic' && !response.redirected) {
            await cache.put(pageKey(request), response.clone());
        }
        return response;
    } catch {
        const cached = await cache.match(pageKey(request));
        if (cached) return cached;
        throw new Error('offline and never seen');
    }
}

async function cacheFirst(request) {
    const cache = await caches.open(ASSETS);
    const cached = await cache.match(request);
    if (cached) return cached;
    const response = await fetch(request);
    if (response.ok) await cache.put(request, response.clone());
    return response;
}

self.addEventListener('fetch', (event) => {
    const { request } = event;
    const url = new URL(request.url);
    if (request.method !== 'GET' || url.origin !== self.location.origin || url.pathname === '/healthz') return;
    if (url.pathname.startsWith('/build/') || url.pathname.startsWith('/icons/')) {
        event.respondWith(cacheFirst(request));
    } else if (request.mode === 'navigate' || request.headers.get('X-Inertia')) {
        event.respondWith(networkFirst(request));
    }
});

self.addEventListener('push', (event) => {
    let p = { title: 'Cockpit Go', body: '', url: '/today', tag: 'cockpit' };
    try {
        p = { ...p, ...event.data.json() };
    } catch {
        // a push without JSON keeps the default text
    }
    event.waitUntil(self.registration.showNotification(p.title, { body: p.body, tag: p.tag, data: { url: p.url } }));
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();
    const url = event.notification.data?.url ?? '/today';
    event.waitUntil(
        self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((list) => {
            for (const c of list) {
                if ('focus' in c) {
                    c.navigate(url);
                    return c.focus();
                }
            }
            return self.clients.openWindow(url);
        }),
    );
});
