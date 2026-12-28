import { cacheName, completeMark, versions } from "./versions.ts";

declare const self: ServiceWorkerGlobalScope;
declare const BUILD: string;
declare const FILES: string[];

const { scope } = self.registration;
const own = cacheName(scope, BUILD);

async function install() {
  const cache = await caches.open(own);
  await cache.addAll(FILES.map((file) => new Request(file, { cache: "reload" })));
  await cache.put(completeMark(scope), new Response());
  // Anything between the version in use and this one is outdated or incomplete.
  const [used] = await versions(scope);
  const outdated = (await caches.keys()).filter(
    (name) => name.startsWith(cacheName(scope, "")) && name !== used && name !== own,
  );
  await Promise.all(outdated.map((name) => caches.delete(name)));
  // Safe at any time: a new worker keeps serving the version in use.
  await self.skipWaiting();
}

async function respond(request: Request): Promise<Response> {
  const [used] = await versions(scope);
  const cached =
    used &&
    (await caches.match(request.mode === "navigate" ? scope : request, {
      cacheName: used,
      ignoreVary: true,
    }));
  return cached || fetch(request);
}

self.addEventListener("install", (event) => event.waitUntil(install()));
self.addEventListener("fetch", (event) => {
  const { method, url } = event.request;
  if (method === "GET" && url.startsWith(scope)) event.respondWith(respond(event.request));
});
