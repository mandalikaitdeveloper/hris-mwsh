# 0018 Metrics, traces, and their tool

Status: Proposed 2026-12-31. The owner chooses with the deployment target. Blocks the first deploy, not the first module.

## Context

Logs with a request id exist (S03, `docs/conventions/operations.md`). The alerts of that file need numbers over time: error rate,
p95 per route, waits for a connection, age of the oldest job.
One small team runs one API, one worker, two web servers, and one PostgreSQL.

## Options

| Option | Good | Bad |
|---|---|---|
| A. Logs and SQL only: request log, `pg_stat_statements`, a check from outside | Nothing new to run | A p95 needs a query over logs; an alert needs a script |
| B. OpenTelemetry in the programs, sent by OTLP to one receiver (recommended) | One standard for Go, the web servers, and later the phones. The receiver can change without new code | A dependency, and a receiver to run or to rent |
| C. The Prometheus client and a server that collects | Simple and well known for metrics | No traces; a second tool for the web servers |

## Decision

Proposed: **A until the first deploy, then B, metrics first**. Traces come when a slow request crosses two programs and the logs
do not explain it.

- Metrics: requests by route pattern and status, their duration, `pool.Stat()`, jobs by kind and state, age of the oldest waiting job.
- Labels are route patterns, status codes, and job kinds. **Never an id, a name, a path with values, or SQL parameters.** They are
  personal data, and each value makes a new series.
- `traceparent` joins the web server and the API. `X-Request-Id` stays, because a person can read it to the support.
- A failing receiver never slows or stops a request.

## Questions for the owner

1. May telemetry leave the country, or the servers of the group? It decides between a rented and an own receiver.
2. Who gets an alert at night?

## Consequences

- The first job of B is a trial: check the current versions, and measure the cost per request.
- `docs/conventions/privacy.md` names the receiver.

## Revisit when

- The receiver costs more time per month than it saves.
