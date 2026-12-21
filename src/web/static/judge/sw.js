// The judge page's service worker, scoped to /judge/: network first, the cache answering when the laptop cannot be
// reached, so the page reloads offline. It keeps and trusts only the app's own responses, told apart by headers and
// never by body text: a tunnel's warning page (HTTP 200) or error page carries ngrok-error-code and no app header.
// The judge API is outside /judge/ and never cached.

const cacheName = "judge-v1";
const scopePath = "/judge/";
const pageFiles = ["/judge/", "/judge/app.js", "/judge/judge.js", "/judge/store.js", "/judge/api.js", "/judge/i18n.js",
  "/judge/view.js", "/judge/sender.js", "/judge/judge.css"];
const networkTimeoutMs = 4000;

const fromApp = res =>
  res?.ok === true && res.headers.get("X-Puzzle-Timer") === "1" && !res.headers.has("ngrok-error-code");

async function fetchFromLaptop(path) {
  const abort = new AbortController();
  const timer = setTimeout(() => abort.abort(), networkTimeoutMs);
  try {
    return await fetch(path, {
      headers: { "ngrok-skip-browser-warning": "1" }, cache: "no-store", signal: abort.signal,
    });
  } finally {
    clearTimeout(timer);
  }
}

self.addEventListener("install", event => {
  event.waitUntil((async () => {
    const cache = await caches.open(cacheName);
    for (const path of pageFiles) {
      const res = await fetchFromLaptop(path);
      if (!fromApp(res)) throw new Error(`${path} did not come from the app (HTTP ${res.status})`);
      await cache.put(path, res);
    }
    await self.skipWaiting();
  })());
});

self.addEventListener("activate", event => {
  event.waitUntil((async () => {
    for (const name of await caches.keys()) {
      if (name !== cacheName) await caches.delete(name);
    }
    await self.clients.claim();
  })());
});

self.addEventListener("fetch", event => {
  const request = event.request;
  const url = new URL(request.url);
  if (request.method !== "GET" || url.origin !== location.origin || !url.pathname.startsWith(scopePath)) return;
  if (url.pathname === scopePath + "sw.js") return;
  // Kept by path alone: the QR code's #pin=... never reaches a request, and ?lang= does not change the page.
  event.respondWith(networkFirst(url.pathname + url.search, url.pathname));
});

async function networkFirst(path, key) {
  const cache = await caches.open(cacheName);
  let res = null;
  try {
    res = await fetchFromLaptop(path);
  } catch {
    res = null;
  }
  if (fromApp(res)) {
    await cache.put(key, res.clone());
    return res;
  }
  const cached = await cache.match(key);
  return cached ?? res ?? Response.error();
}
