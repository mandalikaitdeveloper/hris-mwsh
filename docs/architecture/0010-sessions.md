# 0010 Sessions

Status: Accepted 2026-12-30. Not built yet.

## Context

The web server signs requests to the API for the user. A revoke must work at once, and the browser must not
hold anything the API accepts directly from another origin.

## Decision

- A session is a row in PostgreSQL. The token is 32 random bytes; the database stores its SHA-256 hash.
- The browser holds the token only in the cookie `__Host-hris-session`: HttpOnly, Secure, SameSite=Lax.
- The web server sends it to the API as `Authorization: Bearer`. The API loads the session, the Account, and
  its permission keys on each request, so a revoke or a role change applies at the next request.
- Passwords use Argon2id. A DTO with a secret redacts it in every log and `%v` output (S03).
- The API trusts the client IP header only together with the web server's own secret (S15).

Open decisions: session lifetime, idle time, and whether MFA is required (`AGENTS.md` → Open decisions).

## Consequences

- One indexed read per request. No refresh token and no token signing key exist.

## Revisit when

- A client other than `apps/web` needs the API.
