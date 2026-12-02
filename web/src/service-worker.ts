/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

import { build, files, version } from '$service-worker';

declare const self: ServiceWorkerGlobalScope;

const CACHE = `repengine-cache-${version}`;
const ASSETS = [...build, ...files];
const ASSET_SET = new Set(ASSETS);

self.addEventListener('install', (event) => {
	async function addFilesToCache() {
		const cache = await caches.open(CACHE);
		await cache.addAll(ASSETS);
		await self.skipWaiting();
	}

	event.waitUntil(addFilesToCache());
});

self.addEventListener('activate', (event) => {
	async function deleteOldCaches() {
		for (const key of await caches.keys()) {
			if (key !== CACHE) {
				await caches.delete(key);
			}
		}
		await self.clients.claim();
	}

	event.waitUntil(deleteOldCaches());
});

self.addEventListener('fetch', (event) => {
	if (event.request.method !== 'GET') return;

	const url = new URL(event.request.url);

	// Bypass external origins, API routes, and auth endpoints
	if (
		url.origin !== self.location.origin ||
		url.pathname.startsWith('/api') ||
		url.pathname === '/login' ||
		url.pathname === '/register'
	) {
		return;
	}

	async function respond(): Promise<Response> {
		const cache = await caches.open(CACHE);

		// Cache-first for compiled build chunks and static assets (including /demos/repdb/*.webp)
		if (ASSET_SET.has(url.pathname)) {
			const cachedResponse = await cache.match(url.pathname);
			if (cachedResponse) {
				return cachedResponse;
			}
			const networkResponse = await fetch(event.request);
			if (networkResponse.ok) {
				await cache.put(url.pathname, networkResponse.clone());
			}
			return networkResponse;
		}

		// Network-first with cache fallback for HTML navigation
		try {
			const response = await fetch(event.request);

			if (response.status === 200 && response.type === 'basic') {
				await cache.put(event.request, response.clone());
			}

			return response;
		} catch (err) {
			const cachedResponse = await cache.match(event.request);
			if (cachedResponse) {
				return cachedResponse;
			}

			throw err;
		}
	}

	event.respondWith(respond());
});
