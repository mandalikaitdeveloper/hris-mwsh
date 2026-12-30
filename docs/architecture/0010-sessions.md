# 0010 Sessions

Status: Accepted 2026-12-30. Built 2026-12-31.

## Context

The web server signs requests to the API for the user. A revoke must work at once, and the browser must not
hold anything the API accepts directly from another origin.

## Decision

- A session is a row in PostgreSQL. The token is 32 random bytes; the database stores its SHA-256 hash.
- A session has one audience: `hr` for `/hr/*` or `employee` for `/me/*`. A token of one audience answers 401 on
  the other group (S20).
- The browser holds the token only in a cookie: `__Host-hris-hr-session` in `hr-web` and
  `__Host-hris-employee-session` in `employee-web`. Both are HttpOnly, Secure, and SameSite=Lax.
- The web server sends it to the API as `Authorization: Bearer`. The API loads the session, the Account, and
  its permission keys on each request, so a revoke or a role change applies at the next request.
- Passwords use Argon2id. A DTO with a secret redacts it in every log and `%v` output (S03).
- The API trusts the client IP header only together with the web server's own secret (S15).

A later native app keeps its `employee` token in the secure storage of the platform.

Values (ADR 0022): an `hr` session lives 12 hours, 30 minutes without use at most, and needs a second factor. An `employee` session has no
fixed end and ends after 30 days without use.

## Consequences

- One indexed read per request. No refresh token and no token signing key exist.

## Revisit when

- The native app starts: check device binding and token rotation.
