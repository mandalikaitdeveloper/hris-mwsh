# 0002 Local services without Docker

Status: Accepted 2026-12-30

## Context

The developer machine runs PostgreSQL 18 and Redis 8 as Homebrew services, shared with other projects.

## Decision

| Service | Local value |
|---|---|
| PostgreSQL | Database `hris_core_dev`; tests create temporary databases with the prefix `hris_core_test_` |
| Redis | Index 6 for development, index 7 for tests |
| File storage | MinIO on `127.0.0.1:9000`, bucket `hris-core-dev` (ADR 0024) |
| API | `127.0.0.1:3200` |
| HR web | `http://localhost:3201` |
| Employee web | `http://localhost:3202` |

- CI uses service containers, because the runner has no Homebrew services.
- A tool may drop only a database whose name starts with `hris_core_`.

## Consequences

- The database names `hris`, `hris_dev`, and `hris_test` on this machine belong to other work. Never use them.
- Check an index with `redis-cli -n <n> dbsize` before you take a new one. Never flush a shared index.

## Revisit when

- A second developer cannot reproduce the setup, or a service version must differ per project.
