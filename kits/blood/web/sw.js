import { cacheName, completeMark, versions } from './versions.js'

const BUILD = '__BUILD__'
// Each file with the digest of its content in this build.
const FILES = __FILES__
const { scope } = self.registration
const own = cacheName(scope, BUILD)

async function install() {
  const cache = await caches.open(own)
  // A file from another build fails the check, so a half-finished deployment is never installed.
  await cache.addAll(FILES.map(([file, integrity]) =>
    new Request(new URL(file, scope), { cache: 'reload', integrity })))
  await cache.put(completeMark(scope), new Response())
  const [used] = await versions(scope)
  const outdated = (await caches.keys()).filter(name =>
    name.startsWith(cacheName(scope)) && name !== own && name !== used)
  await Promise.all(outdated.map(name => caches.delete(name)))
  await self.skipWaiting()
}

self.addEventListener('install', event => event.waitUntil(install()))
self.addEventListener('activate', event => event.waitUntil(self.clients.claim()))

async function respond(request) {
  const [used] = await versions(scope)
  return (used && await caches.match(request.mode === 'navigate' ? scope : request, {
    cacheName: used,
    ignoreVary: true,
  })) || fetch(request)
}

self.addEventListener('fetch', event => {
  const { request } = event
  if (request.method !== 'GET' || !request.url.startsWith(scope)) return
  // A second copy can live under this scope, even before its own worker installs.
  if (request.mode === 'navigate') {
    const path = new URL(request.url).pathname
    const base = new URL(scope).pathname
    if (path !== base && path !== base + 'index.html') return
  }
  event.respondWith(respond(request))
})
