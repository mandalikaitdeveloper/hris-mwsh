# SSE: web app

`EventSource` sends a GET and cannot call a server function. So a stream uses a **server route**. It is one of the few
exceptions to the rule "the browser enters only through a server function", and it makes the same checks (FS01). The code
passed the type check with TanStack Start 1.170 on 2026-12-30. All paths are planned.

## Server route

`src/app/bff.c.$companyId.imports.$importId.events.ts` in `apps/hr-web`:

```ts
import { company } from "@hris/web-core/active-context";
import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import { env } from "#/server/env";
import { requireOperation } from "#/server/operation";

const Params = z.object({ companyId: z.uuid(), importId: z.uuid() });

export const Route = createFileRoute("/bff/c/$companyId/imports/$importId/events")({
  server: {
    handlers: {
      GET: async ({ request, params }) => {
        const ids = Params.safeParse(params);
        if (!ids.success) return new Response(null, { status: 404 });
        const { token } = await requireOperation("GET /hr/employees/imports/{id}/events", company(ids.data.companyId));
        const upstream = await fetch(new URL(`/hr/employees/imports/${ids.data.importId}/events`, env.API_URL), {
          headers: { authorization: `Bearer ${token}`, "x-company-id": ids.data.companyId },
          signal: request.signal, // ends the API stream when the browser leaves
        });
        if (!upstream.ok || !upstream.body) return new Response(null, { status: upstream.ok ? 502 : upstream.status });
        return new Response(upstream.body, {
          headers: {
            "content-type": "text/event-stream",
            "cache-control": "no-store, no-transform",
            "x-accel-buffering": "no",
          },
        });
      },
    },
  },
});
```

- `request.signal` ends the API stream when the browser leaves. Without it, dead streams pile up.
- Do not use the normal request timeout for this call, and do not read the body.
- A status other than 200 makes `EventSource` stop its retries. The client then polls.
- **[Likely]** The server adapter passes the stream through without a buffer and aborts the signal. Prove both with the
  production build in the first job that uses SSE.

## Client

In `packages/web-core`:

```ts
const POLL_MS = 5_000;
const MAX_FAILURES = 3;

/** Opens the stream while the page is visible. `read` runs after each event, each connect, and each poll. */
export function followLive(url: string, read: () => void): () => void {
  let source: EventSource | undefined;
  let timer: ReturnType<typeof setInterval> | undefined;
  let failures = 0;

  const stop = () => {
    source?.close();
    source = undefined;
    clearInterval(timer);
    timer = undefined;
  };
  const start = () => {
    if (document.hidden || source || timer) return;
    if (failures >= MAX_FAILURES) {
      timer = setInterval(read, POLL_MS);
      return;
    }
    source = new EventSource(url);
    source.onopen = () => {
      failures = 0;
      read();
    };
    source.onmessage = () => read();
    source.onerror = () => {
      failures += 1;
      // The browser retries by itself, except after a refused answer (readyState CLOSED).
      if (failures >= MAX_FAILURES || source?.readyState === EventSource.CLOSED) {
        failures = MAX_FAILURES;
        stop();
        start();
      }
    };
  };
  const onVisibility = () => {
    stop();
    if (document.hidden) return;
    failures = 0;
    start();
    read();
  };
  document.addEventListener("visibilitychange", onVisibility);
  start();
  return () => {
    document.removeEventListener("visibilitychange", onVisibility);
    stop();
  };
}
```

The hook, for React 19.2 or later:

```tsx
import { useEffect, useEffectEvent } from "react";
import { followLive } from "./follow-live";

/** Follows one subject. Pass `null` when it is finished. */
export function useLive(url: string | null, read: () => void) {
  const onChange = useEffectEvent(read);
  useEffect(() => {
    if (url === null) return;
    return followLive(url, () => onChange());
  }, [url]);
}
```

- `read` invalidates the query keys of the screen. Never write an event into the cache.
- Pass `null` when the job has a final status. A finished job needs no stream.
- A read that answers 401 follows the session rules (`frontend-auth`).
- Show the state with `Progress` and a label. Announce the start and the end, not each step.

## Deploy

- The proxy speaks HTTP/2 to the browser. With HTTP/1.1 a browser opens 6 connections per site, and streams in a few tabs
  block every other request
  (<https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events>).
- The proxy does not buffer the stream, and its idle timeout is longer than the 15 seconds of the comment.
- The service worker of `employee-web` never handles `text/event-stream`.

## Tests

- [ ] Three failures switch to polling, and the screen still ends in the right state.
- [ ] A hidden tab has no open stream. A visible one reads once and opens it again.
- [ ] Leaving the page closes the stream of the browser and of the API.
- [ ] The route without a session, without the right, and with a bad id gives no stream.
