# PWA: `apps/employee-web`

Rules: FA13, FA14, FS14, DS-EMP04 to DS-EMP08. Decision: ADR 0005. `hr-web` has no manifest and no service worker.

**Proven on 2026-12-30** with TanStack Start 1.170, Vite 8.4, and Nitro 3 in Chromium: the build list, the offline page, no
private answer in a cache, the update with a kept draft, and the removal of the old cache. Not tested: a real phone, iOS,
and the install itself.

## Files

Copy them from `../templates/pwa/`:

| Template | Place in the app |
|---|---|
| `service-worker.plugin.ts` | `service-worker.plugin.ts`, last in `plugins` of `vite.config.ts` |
| `sw.js` | `src/sw.js` |
| `app-update.ts` | `src/lib/app-update.ts` |
| `update-strip.tsx` | `src/components/layout/update-strip.tsx`, rendered in `__root.tsx` |
| `offline.html`, `manifest.webmanifest` | `public/` |

The small Vite plugin writes `/sw.js` in the browser build with the list of the hashed files. It adds no package, and every
line of the service worker is in this repo. `vite-plugin-pwa` 2.0 also builds a service worker with this stack (tested on
2026-12-30, build only). It brings Workbox, whose runtime caching makes it easy to store an answer. Use it only after the user
agrees, and without `runtimeCaching`.

## Manifest

- Link it in `head` of `__root.tsx`: `{ rel: "manifest", href: "/manifest.webmanifest" }`.
- Chromium needs `name` or `short_name`, icons of 192px and 512px, `start_url`, and `display`, over HTTPS or localhost
  (<https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps/Guides/Making_PWAs_installable>).
- `id` stays `/` for ever: a new value makes a second app on the phone.
- Name, icons, and colors are data of the deployment (DS-C03). The template holds neutral values. Serve the manifest from a
  server route when one build must serve several deployments.
- Add a maskable icon and an `apple-touch-icon`. Set `viewport-fit=cover` for the safe areas (DS-EMP04).

## What the service worker does

| Request | Answer | Stored |
|---|---|---|
| A page (`mode: "navigate"`) | the network; `offline.html` when it fails | no |
| A hashed file of the list | the cache, then the network | in the install step only |
| `/bff/icon/192`, the public icon that each frame shows | the network, then the cache | in the install step only |
| Everything else: server function, other `/bff/*`, photo, signed URL, stream | the browser handles it, without the service worker | no |

- `cache.put` does not exist in this file. So no signed-in page and no answer can enter a cache, also by mistake.
- Each version has its own cache. The `activate` step removes the old ones.
- The scope is `/`, because the file is at the root. Never move it: a phone keeps the old address.
- `offline.html` has no script, no name, and no data. It loads without the app.
- The old files stay in the cache until the update. So an open app can still load a later part of its own version.

## Update

1. The browser finds a changed `/sw.js`. The new version installs and waits.
2. The strip shows "Versi baru tersedia." with "Muat Ulang" (DS-EMP06). An open form keeps its values.
3. The button sends `"activate"`. The new version takes over, and the page loads once.
4. An installed app stays open for days. So the app checks again each time it becomes visible.

- The proxy sends `/sw.js`, the manifest, and the HTML with a check on each request (`docs/conventions/operations.md`).
- An old version calls the server functions of the new server until the update. A changed `X-App-Build` makes the app
  look for the new service worker at once (`app-update.ts`). When a function is gone: `reliability.md`.
- To remove the service worker for good, ship a `sw.js` that deletes its caches and calls
  `self.registration.unregister()`. A deleted file alone changes nothing on the phone.

## Install

- Offer it after the first finished task, never on the first visit (DS-EMP07).
- `beforeinstallprompt` exists in Chromium only. Keep the event, and call `prompt()` in the click.
- iOS has no such event. Show the steps "Bagikan" and "Tambah ke Layar Utama". From iOS 16.4 other browsers can install too.
- `matchMedia("(display-mode: standalone)")` tells you that the installed app runs. Read it after the hydration.
- An installed app on iOS can have its own storage, apart from the browser. Plan a new sign-in there. **[Likely]**

## No network

- The strip "Tidak ada koneksi." follows a failed request and the `online` and `offline` events. `navigator.onLine` alone only
  says that a network exists, not that the server answers.
- TanStack Query pauses its requests without a network. A paused mutation must not look saved (DS-EMP05). Set
  `networkMode: "always"` on a mutation, so it fails at once and the form can say so.
- Never keep a mutation in a store for later. That is the open decision "offline clock-in".

## Data on the device (FS14)

| Store | At sign-out, session end, account change |
|---|---|
| Query cache | `queryClient.clear()`, or a full page load |
| Other tabs | the tab channel (FD10) |
| Cookie | the server clears it, also when the API fails |
| `localStorage`, `sessionStorage`, IndexedDB | no personal data is allowed. Clear a new store in the same function |
| Cache Storage | nothing to clear: it holds build files only |

A phone can go to another person. Back after the sign-out must show no private page: `Cache-Control: no-store` and the full
load do that. Test it. Do not send `Clear-Site-Data: "cookies"` or `"*"`: it clears the cookies of the whole registered
domain (<https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Clear-Site-Data>), so it can also end the session
of `hr-web`.

A device permission of a later decision also needs its entry in `Permissions-Policy` (`src/start.ts`), for example
`geolocation=(self)`. Until then all are off.

## Open decisions: do not build

Offline clock-in, location check, photo or biometrics, device binding, and push notifications (`AGENTS.md` → Open
decisions). Each one changes this file: a store on the device, a permission, or a message channel. Ask the user first.

These facts hold in every case: the server time decides, and the client time, location, and photo are claims (FS09).

## Tests

- [ ] The checks of `docs/testing/browser-ui.md` → PWA checks, on a production build.
- [ ] A test reads every cache after a signed-in run and finds only files of the list and `offline.html`.
- [ ] A second build shows the strip, keeps the draft, and leaves one cache after "Muat Ulang".
- [ ] After the sign-out, a second Account sees nothing of the first one.
- [ ] A real Android phone: install, camera or location prompt when used, keyboard over the save button.
