const CACHE = '2moons-sg-v1';
const SHELL = ['/', '/game', '/manifest.webmanifest', '/images/orbital-dock.svg'];

self.addEventListener('install', (event) => {
	event.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting()));
});

self.addEventListener('activate', (event) => {
	event.waitUntil(
		caches.keys()
			.then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
			.then(() => self.clients.claim())
	);
});

self.addEventListener('fetch', (event) => {
	const req = event.request;
	if (req.method !== 'GET' || new URL(req.url).origin !== self.location.origin || req.url.includes('/api/')) return;
	event.respondWith(
		fetch(req)
			.then((res) => {
				if (res.ok) {
					const copy = res.clone();
					caches.open(CACHE).then((c) => c.put(req, copy));
				}
				return res;
			})
			.catch(() => caches.match(req).then((cached) => cached || caches.match('/game')))
	);
});

self.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const url = event.notification.data?.url || '/game';
	event.waitUntil(
		self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clients) => {
			const win = clients.find((c) => c.url.includes('/game'));
			return win ? win.focus() : self.clients.openWindow(url);
		})
	);
});

self.addEventListener('push', (event) => {
	let data = { title: '2MOONS: Second Genesis', body: 'Alerta del servidor', url: '/game' };
	try {
		if (event.data) data = { ...data, ...event.data.json() };
	} catch { /* payload plano */ }
	event.waitUntil(
		self.registration.showNotification(data.title, {
			body: data.body,
			icon: data.icon || '/images/orbital-dock.svg',
			badge: '/images/orbital-dock.svg',
			tag: '2moons-critical',
			renotify: true,
			data: { url: data.url || '/game' }
		})
	);
});
