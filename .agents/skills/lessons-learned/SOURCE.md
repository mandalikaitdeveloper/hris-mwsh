# Source of this skill

| Field | Value |
|---|---|
| Version | 1.3.0 |
| License | MIT (`LICENSE`) |

## Local files and edits

- `SOURCE.md` is local.
- `SKILL.md`: a shorter `description` (the listing budget of `scripts/check-skill-descriptions.ts`).

## Setup of this repo

Folder `docs/lessons/`, fold mode `ask`, trigger block in `AGENTS.md` only. `CLAUDE.md` imports that
file and `.gemini/settings.json` lists it. This repo runs scripts with Bun: write `bun` where
the text says `node`.

## Update

Edit the script and the skill in this repo. Then run `bun .agents/skills/lessons-learned/scripts/lessons.mjs init`: it updates
`docs/lessons/lessons.mjs`.
