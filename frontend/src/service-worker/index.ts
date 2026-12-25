import { self } from '$app/service-worker';
import { immutable, assets } from '$app/manifest';
import { version } from '$app/env';

const name = 'orin-shell-' + version;
const paths = new Set([...immutable,...assets].map(file => new URL(file.path, self.location.href).pathname));

self.addEventListener('install', event => {
  event.waitUntil(caches.open(name).then(cache => cache.addAll(['/offline', ...[...paths].filter(path=>!path.includes('/ocr/') && !/tesseract-core|worker\.min\./.test(path))])));
});
self.addEventListener('activate', event => {
  event.waitUntil(caches.keys().then(keys => Promise.all(keys
    .filter(key => key.startsWith('orin-shell-') && key !== name)
    .map(key => caches.delete(key)))));
});
self.addEventListener('fetch', event => {
  const request = event.request;
  const url = new URL(request.url);
  if (request.method !== 'GET' || url.origin !== self.location.origin) return;
  if (paths.has(url.pathname) || url.pathname === '/offline') {
    event.respondWith(caches.open(name).then(async cache => (await cache.match(url.pathname)) ?? fetch(request)));
  } else if (request.mode === 'navigate' && !url.pathname.startsWith('/auth/')) {
    event.respondWith(fetch(request).catch(() => Response.redirect(new URL('/offline', url))));
  }
});
