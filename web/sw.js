const id = "yoripane-ui-v2";
const ui = [
  "/",
  "/client.js",
  "/style.css",
  "/pair.js",
  "/app.webmanifest",
  "/icon-180.png",
  "/icon-192.png",
  "/icon-512.png",
];
self.addEventListener("install", (e) =>
  e.waitUntil(caches.open(id).then((c) => c.addAll(ui))),
);
self.addEventListener("activate", (e) =>
  e.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter((n) => n.startsWith("yoripane-ui-") && n !== id)
            .map((n) => caches.delete(n)),
        ),
      ),
  ),
);
self.addEventListener("fetch", (e) => {
  const url = new URL(e.request.url);
  if (
    e.request.method !== "GET" ||
    url.origin !== location.origin ||
    url.search ||
    !ui.includes(url.pathname)
  )
    return;
  e.respondWith(fetch(e.request).catch(() => caches.match(url.pathname)));
});
