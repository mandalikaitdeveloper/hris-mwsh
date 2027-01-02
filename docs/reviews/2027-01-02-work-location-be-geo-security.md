# Security review: work locations, track be-geo

Date: 2027-01-02 · Scope: `apps/api/internal/platform/geozone/` and `apps/api/internal/platform/geocode/` (T1 at `35b7095`, T2 at `6e1796c`) ·
Reviewer: the building session · Status: CLOSED (SR1 to SR4 fixed in `981a3b5`, SR5 accepted)

Operations reviewed: 0. The two packages have no HTTP operation. The contract track adds `GET /places` and `GET /zone`.

## 🔴 Must fix

None found.

## 🟡 Should fix

1. **SR1 — `geocode/dial.go` `public` — address ranges that reach internal IPv4 pass (S21).** Severity: medium.
   Risk: `64:ff9b::a00:5` (NAT64), `2002:0a00:0005::` (6to4), and `0.1.2.3` pass the check. On a network with NAT64 or 6to4, a hostile DNS answer
   for the configured host could reach an internal service. The setting names the host, so the attacker must control its DNS.
   Fix: also refuse `0.0.0.0/8`, `240.0.0.0/4`, `::/96`, `64:ff9b::/96`, `64:ff9b:1::/48`, and `2002::/16`; add them to the table test.
2. **SR2 — `geocode/geocode.go` `New` — the response header has no own limit (S23).** Severity: low.
   Risk: the transport accepts about 10 MB of headers, above the 256 KB of the body limit.
   Fix: set `MaxResponseHeaderBytes: 16 << 10` on the transport; test a larger header for `ErrUnavailable`.
3. **SR3 — `geocode/geocode.go` `decode` — a label has no length limit and keeps control characters (S23).** Severity: low.
   Risk: one label of about 256 KB reaches the browser and the cache. A label longer than the 500 characters of `address` cannot be saved.
   Fix: drop a result whose `display_name` has more than 500 characters or a control character.
4. **SR4 — `geocode/geocode.go` `parseEndpoint` — an internal IP literal passes the start check (S21, ADR 0028).** Severity: low.
   Risk: `GEOCODER_URL=https://10.0.0.5` starts, then each call is refused. The dial check still protects the network.
   Fix: in `parseEndpoint`, refuse an IP literal that is not loopback and fails `public`.

## Open, not a security finding

- **SR5 — `geozone/geozone.go` — `check-backend-rules.ts` reports D18 four times for the zone names of the closed list (ADR 0014).**
  Disposition: accepted. The orchestrator adds a narrow exemption for `/platform/geozone/` with a test on the plan branch.
  The four D18 lines stay until that merge. The plan branch now has the exemption.

## Dispositions

| ID | Disposition | Fix |
|---|---|---|
| SR1 | fixed | `981a3b5` |
| SR2 | fixed | `981a3b5` |
| SR3 | fixed | `981a3b5` |
| SR4 | fixed | `981a3b5` |
| SR5 | accepted | exemption on the plan branch |

## Coverage (owasp.md)

- Idempotency: n/a: no operation that posts or sends a change.
- Race conditions: not found: checked the cache mutex with `-race`; the limit is one atomic Redis script.
- N+1: n/a: no query.
- Checked, not found: OWASP-A01 to OWASP-A10, API1 to API10, except the items below.
- OWASP-A01, API7: found: SR1, SR4.
- API4, API10: found: SR2, SR3.
- API1, API3, API5, API9, OWASP-A07: n/a: no operation in these packages.

## ✅ Checked, no issue

- S21: the host comes from the setting only; `https`, or `http` of this machine; every resolved address is checked before any connection; the
  client connects to the checked address; no proxy; no redirect.
- S03, S04: the log line holds a request id and a fixed cause. No error or log holds the search text, the address with it, or a setting value.
- C04, C07: 5 second limit; the request context ends the call.
- C02: the mutex guards the map only.
- S23: typed decode, 256 KB body limit, coordinate range, at most 5 places.
- S15, S22: one call per second for the application; an unreachable Redis refuses the call. The cache holds at most 200 answers for 24 hours.
- S08: `govulncheck ./...` reports no vulnerability with `tzf` v2.3.1.
- A03, A06: no import of a module; no mutable package variable.

## For the contract track

- S15, AB3: add the limit of 20 calls per minute per Account and 100 per client address. This package limits the application only.
- H02: limit `q` to 3 to 200 characters. This package accepts any length.
- Stop the start of the API when `geocode.New` returns an error.
- Map `geocode.ErrUnavailable` to 503 `unavailable`. Pass the `apierror` of the limit through.
