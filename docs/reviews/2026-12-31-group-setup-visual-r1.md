# Visual check, round 1: Group setup

Date: 2026-12-31 · Commit: `ad6163b` · Runner: Claude Haiku, effort high, live Orca browser, 1280 and 1440 px · Database: `hris_core_group_setup`, invented data.
This is no UAT: it looks at the screens of T12 to T16 before the last tasks. The coordinator looked at five of the pictures too. The pictures stay in `/tmp/group-setup/visual/`.

Ten of eleven cases passed. The tree, the rights table, the copy, the Positions, and the forms have no sideways scroll, one `h1`, and a visible focus ring.

| Id | Severity | Finding | Disposition |
|---|---|---|---|
| D1 | medium | The system administrator lands in a Company after the sign-in, not in the Group | rejected: BR34 of `auth` opens the last used Company, else the first by name. Without a Company it opens the Group mode |
| D2 | low | Three controls per row in the Positions | accepted as an exception, written into DS-G04 |
| D3 | low | "Simpan" in the sheet of a new Company | accepted: "Tambah" |
| D4 | low | The status dialog has no line "Berlaku untuk 1 Perusahaan" | rejected: its title names the Company, which DS-HR05 asks for |
| D5 | low | The delete dialog of a Group role shows an extra line | accepted |
| D6 | low | The refusal of `/group` shows the breadcrumb "Grup" to a person without the Group mode | accepted |
| D7 | question | The holders of a Jabatan have no names | known: T7 passes the names |
| D8 | question | A code that is taken shows "Lengkapi: Kode.", although the field is filled | accepted: the line separates empty and wrong fields, "Lengkapi: …" and "Perbaiki: …" |
| D9 | low, coordinator | A help text of the rights says "sesi", which DS-W06 forbids | accepted |

Open for the UAT: axe, the double click, "Menyimpan...", the banner of a changed record, a lost answer, the dialog before removed rights, the logo, the people, and the Group start.
