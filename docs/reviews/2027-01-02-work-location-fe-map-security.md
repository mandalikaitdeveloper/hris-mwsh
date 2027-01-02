# Frontend Security Review — work location, track fe-map (T9, T10)

- Reviewed commit: `9b2893d` (`git diff b925f77 HEAD`), app `hr-web`.
- Reviewer: a session that did not build the code (claude-sonnet-5-6).
- Entry points reviewed: 1 (`mapStyleFn` → no API operation).
- Result: no must-fix finding. One medium, two low, one note.

## Findings

| ID | Severity | Rule | Place | Disposition |
|---|---|---|---|---|
| F1 | Medium, should fix | FS08, ADR 0029 | `apps/hr-web/src/features/location/map/map-engine.ts:66`, `apps/hr-web/src/start.ts:34`, `apps/hr-web/.env.example:20` | fixed in `ee826ab` |
| F2 | Low, should fix | FS01, FS05 | `apps/hr-web/src/features/location/map/map.functions.ts:4` | fixed in `e1d749f` |
| F3 | Low, should fix | FS03, FS08 | `apps/hr-web/src/features/location/map/components/location-map.tsx:101` | fixed in `136d543`; the link risk is accepted: only the chosen style host can set it |
| F4 | Note | `privacy.md` §3 rule 5 | `docs/architecture/0029-map-and-address-search.md:41` | accepted; the orchestrator changes ADR 0029 and the README |

Proof on the built app (scratch route, port 3211): the foreign host got 0 requests, also after a redirect from the style host, and the worker file answered with its policy with and without `MAP_STYLE_URL`.

### F1 — The policy does not limit the hosts of vector tiles

**Problem.** The map worker is a static file, and its answer has no `Content-Security-Policy`.
A worker from a network address takes its policy from its own answer, not from the page.
So `connect-src` does not apply to its requests. MapLibre loads vector tiles in the worker
(`maplibre-gl/src/source/vector_tile_worker_source.ts:89`).

**Evidence.**

1. Probe `/tmp/work-location/sec/worker-probe.ts`: the real `map-engine` build of the builder, headless Chrome, the policy of the app.
2. The style names vector tiles, raster tiles, and an attribution image on a second host.
3. The page blocked each raster tile (`connect-src`) and the image (`img-src`).
4. The second host got 6 vector tile requests, with `Origin` of the app, without `Referer` and cookie.
5. With a policy header on the worker file, the second host got 0 requests.
6. On the built app, port 3211, a file under `/assets/` has no `Content-Security-Policy`. `/health` has one.
7. The build does not hold the worker file yet, because no route imports the map before T13.

**Risk.** The style host, or a party that controls its answers, sends vector tile requests to any host.
That host learns the IP address of an HR person, the app origin, and the viewed area.
A tile address on the app origin also gets the session cookie [Likely, fetch default; not tested]. The answer stays in the tile parser.

**False statements.** `.env.example:20` and the builder report say that another host is blocked. This is not true for vector tiles.

**Proposed fix (test first).**

1. In `transformRequest`, refuse each address whose origin is not the origin of `styleUrl`.
2. Send a `Content-Security-Policy` header with the worker file, for example with Nitro `routeRules`. This also covers redirects.
3. At T13, check both on the built app, with a style that names a second host.

### F2 — The public reason of `mapStyleFn` covers only the host

**Problem.** The comment says that the address is no secret, because each policy names its host.
The policy names the origin only. The function returns the full address with path and query.
`mapStyle` accepts a query (`apps/hr-web/src/server/env.ts:25`), for example `?key=…`.

**Evidence.** `map.functions.test.ts` calls the function without a cookie and gets the full address.
The CSRF check does not stop a script that sets its own headers.

**Risk.** Tile services often put an API key in the query. Then a person without a session reads it and uses the quota.
A signed-in HR person reads it in each case, because the browser needs it.
A referrer limit on such a key cannot work, because the app sends no referrer.

**Proposed fix.** Add `.middleware([sessionOnly])`. Only a signed-in page uses the map. Else, extend these texts:

- The comment and `.env.example`: a key in this address is public to every visitor. Use only a key that is limited by origin.
- The public list of `frontend-security-review`: it does not name the map style today.

### F3 — Attribution HTML of the style host can cover the page and set its own referrer policy

**Problem.** MapLibre inserts the attribution of a source as HTML, after its sanitizer.
The sanitizer keeps `class`, `href`, `target`, and `referrerpolicy` (`maplibre-gl/src/util/dom.ts:17-20`).

**Evidence.** The probe sent a hostile attribution. The page kept
`<a href="https://evil.test/x" referrerpolicy="unsafe-url" target="_blank" class="fixed inset-0 z-50">`.

**What is stopped.** The sanitizer removed `<script>`, `onerror`, and `style`. `img-src` blocked the image of a foreign host.
The nonce policy blocks inline script.

**Risk.** Only the host of the style or the TileJSON can set this text.

- Classes of our stylesheet can put a false link over the whole page [Likely; the probe had no Tailwind].
- A click with `unsafe-url` sends the page address to another host. It holds the Company id and the Location id, no personal data.

**Proposed fix.** Add `contain-paint` to the box of the map. Then a `fixed` child stays inside the box.
Accept the link risk, or remove `referrerpolicy` from the attribution links.

### F4 — The documents name only the IP address

The tile service also gets the `Origin` of `hr-web` and the tile numbers. The tile numbers show the area that HR looks at.
At zoom 16, this is the neighborhood of the workplace. No employee data goes there.

**Proposed fix.** Add this sentence to ADR 0029 → Consequences and to the module README → Personal data.

## Judged, no finding

1. **Policy value.** The probe `/tmp/work-location/sec/url-probe.ts` ran the regex of `env.ts` on 24 values.
   - Refused: upper case, `;`, space, tab, newline, comma, `%` in the host, user part, fragment, IPv6, `localhost.evil.test`.
   - Accepted: port, query, IPv4, a trailing dot, `https://./s`. Each gives one origin, so one source and no second directive.
2. **Unchanged policy.** `start.test.ts:81` compares the full policy without the setting. The dev script source is in that string.
   The builder log `fe-map-headers.log` covers the built app; this review repeated only the case with the setting.
3. **Every page gets the directives.** Accepted.
   - `worker-src 'self'` opens no more than the fallback `script-src` did.
   - `blob:` images need a script of the app to make them.
   - The one extra `connect-src` origin matters only after a script injection, which the nonce policy blocks.
4. **Browser to tile service.** The page sends `Referrer-Policy: no-referrer`, and `transformRequest` sets it for each request.
   The vector tile hit of the probe had no `Referer` and no cookie. `Origin` is sent, as the builder report says.
5. **Logs.** The `error` listener stops the console output of MapLibre. The `catch` logs nothing.
6. **Map lifetime.** The effect removes the pin and the map. A late chunk makes no map.
   A wrong number shows no pin (`geometry.ts` `isOnEarth`), and the component test covers it.
7. **Style size.** MapLibre sets no size limit. A huge style harms only the own tab. Accepted.

## Checklist

- Authorization: one server function, public with `// public:`; see F2. No server route. No bypass.
- Active context: n/a, the style is a setting of the deployment; the query key holds no Company.
- Input: n/a, `mapStyleFn` has no input and changes no data.
- Data to the browser: one field, `styleUrl`; see F2. No module state with request data.
- Session and origin: unchanged. `createCsrfMiddleware` stays.
- Content and redirects: no `dangerouslySetInnerHTML`; the policy keeps the nonce; see F1 and F3.
- Errors and logs: no value in a log or in an own URL. The variable is in `.env.example`. No `VITE_` variable.
- Integrity: n/a, no mutation.
- PWA: n/a, `hr-web` only.
- Uploads and packages: `bun audit` found no vulnerability.

## Packages

- `maplibre-gl` 6.23.1, pinned, BSD-3-Clause.
- The new packages in `bun.lock` are MIT, ISC, BSD-2-Clause, BSD-3-Clause, or MIT OR Apache-2.0.
- No new package has a `preinstall`, `install`, or `postinstall` script.

### Coverage (owasp.md)
- Idempotency: n/a: no POST that changes data.
- Race conditions: n/a: no state change.
- N+1: not found: one query with `staleTime` infinity for the style.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except the items below.
- OWASP-A02 and API8: found: findings F1 and F3.
- OWASP-A05: found: finding F3.
- API10: found: finding F1.

## Limits

- The probe used headless Chrome only. No Safari, no Firefox.
- The real component is not in a route yet. Check F1, F3, the worker MIME type, and the public function again after T13.
- The probe did not test a redirect of a tile request.
- The licence notices of the web bundle were not checked in a build with the map.
- The public tile service was not called by this review.
