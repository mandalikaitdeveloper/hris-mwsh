# 0023 Change between the web apps

Status: Accepted 2026-12-31 (owner, start bundle of the sign-in screens). Built.

## Context

The API gives a one-time key for the other app (ADR 0022). The two web apps have two origins and share no cookie. The key must travel through the browser. The way
from the HR app to the employee app asks the person for nothing.

So a plain link with a key in the fragment has a hole. An attacker makes a key of the own Account and sends the link. The victim opens it and is signed in as the
attacker, without a sign. Later the victim would clock in for the attacker. The origin check does not help: the page of the employee app itself sends the key.

| Option | For | Against |
|---|---|---|
| A. Key in a link | Two steps | The hole above |
| B. Ask "Masuk sebagai <nama>?" each time | Simple | People confirm without reading; one more step each day |
| C. The target app starts, and checks a random state at the end | Closes the hole without a question; the pattern of OAuth `state` | One more redirect |

## Decision

**C**.

1. The button opens `/switch` of the target app. Its server makes a random state (32 bytes), stores it in the cookie `__Host-hris-<app>-switch` for 2 minutes, and
   redirects to `/switch/send#<state>` of the source app.
2. The page of the source app sends one POST to its own server, which makes the key with the live session. The page replaces the address with
   `/switch/receive#<key>.<state>` of the target app.
3. The page of the target app removes the fragment from the address and sends both values to its own server. The server compares the state with the cookie in
   constant time, deletes the cookie, and only then uses the key.

- `/switch/send` without a state opens the start page and makes no key.
- A state that is missing or different → `/login?reason=switch`, and the API never sees the key.
- The address of the other app is an environment variable. No address comes from the request.
- A foreign page can start the way. The victim then changes with the own session to the own Account, which does no harm.
- The browser can already hold a session of the target app. The server ends it at the API before it stores the new one. When that call fails, the change goes on: the new cookie
  replaces the old token, which exists nowhere else, so nobody can use the old session. It ends by its idle time.

## Consequences

- Both apps need the address of the other one, and both need three small pages.
- A state and a key stay in fragments only. No server log and no Referer sees them.
- A native app later opens the web app in a browser with the same steps.

## Revisit when

- Both apps move below one site with a shared sign-in, or passkeys replace the handoff.
