# Review: release branches, round 1

Reviewed commit: `723612f` · Reviewer: Codex CLI, `gpt-6-luna`, effort medium, read-only (`codex exec -s read-only`, the owner's choice) ·
Plan: [release branches](../plans/2027-01-01-release-branches.md)

## Slice scripts

Verdict: APPROVED
Summary: Release script uses allow-listed paths, temporary index, and non-forced pushes. Pushes require `--push`; `baseRef` now selects `dev`.
Findings:
Coverage: Read plan and ADR 0026 in full; reviewed complete `scripts/release.ts`, `scripts/release.test.ts`, `scripts/base-branch.ts`, `scripts/check-protected-branch.ts`, `scripts/check-plan-gate.ts`, and changed `gh.ts` sections.
Limitations: Did not run tests or commands that write, per instruction. No runtime verification.

## Slice rules

Verdict: REVISE
Summary: [Certain] Aturan branch bertentangan: `start-feature` mewajibkan base `dev`, lalu mengizinkan task memilih base lain. Ini juga melanggar batas 20 kata untuk kalimat prosedural.
Findings:
- id: F1
  severity: medium
  path: .agents/skills/start-feature/SKILL.md:17
  evidence: “Each job starts from `dev`” lalu “If the task names a different base, follow it.” Task yang menetapkan `main` dapat membuat branch dari `main`, bertentangan dengan ADR 0026.
  fix: Hapus pengecualian base lain, atau jelaskan batasnya agar aturan tetap konsisten dengan ADR 0026 dan batas kalimat prosedural.
Coverage: Membaca penuh kedua dokumen yang diminta. Membaca file target dan script release; meninjau diff serta hasil `rg` untuk aturan branch dan remote.
Limitations: Tidak menjalankan git, tes, atau pemeriksaan referensi/workflow. Tidak memverifikasi perilaku remote atau CI.

## Dispositions

- F1: accepted. The sentence about another base is gone. `start-feature` names the one other start: a track branch of a plan.
