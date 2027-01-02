# L011 — A worker file without its own policy reached any host

Date: 2027-01-02 · Area: security · Source: review · Status: active
Keywords: CSP, connect-src, worker, service worker, maplibre, static file, FS08, security, map

## Symptom

The policy of the page allowed the map service only. The map worker still sent requests to another host.

## Cause

A worker that starts from a network file takes its policy from the answer of that file. It does not take the policy of
the page. The server sent the static file without a `Content-Security-Policy`.

## Rule

Give each worker file its own `Content-Security-Policy`, and prove on the built app that it cannot reach another host.

## Guard

`apps/hr-web/src/server/worker-policy.ts` with its test, and a check in the `frontend-security-review` skill.

## Evidence

`docs/reviews/2027-01-02-work-location-fe-map-security.md`, finding F1. Before the fix, the other host got 4 requests.
After the fix, it got 0.
