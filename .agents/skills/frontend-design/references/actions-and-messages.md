# Actions, messages, and states

Rules: DS-B01 to DS-B06, DS-M01 to DS-M09, DS-C08.

## Placement

| Action | Place | Example |
|---|---|---|
| Changes the object, does not finish the task | Header, right | "Ubah", "Cetak" |
| Finishes the task | Footer | "Simpan", "Tambah", "Batal" |
| Works on the table or selected rows | Toolbar | "Hapus (3)" |
| Works on one row | Last column | row menu |
| Goes back | Header, left | back link |

- A link navigates. A button acts.
- The negative path is at the left, the forward path at the right. On a phone the forward path is on top.
- Reset of a filter dialog sits at the far left.

## Emphasis

| Role | `Button` variant |
|---|---|
| Primary action | `default`; save: `success` |
| Second action | `outline` |
| Toolbar or row | `ghost` or `outline` |
| "Batal", "Tutup" | `outline` |
| Destroys data or ends access | `destructive`, behind `AlertDialog` |
| "Setujui" and "Tolak" | `success` and `destructive`, no other primary beside them |

## Which message goes where

First check whether a better design removes the message.

| Case | Channel |
|---|---|
| An action finished | `toast.success` |
| Nothing changed | `toast.info` |
| One field is wrong | at the field |
| The save failed | `Alert` above the submit button, with the focus |
| State of a page or section | `Alert` under its header |
| The user must decide | `AlertDialog` |
| A bulk action has mixed results | `Dialog` with the failed rows and reasons |
| The route cannot load | the error page of the route |
| The answer of a save was lost | `Alert` (`warning`); the primary becomes "Kirim Ulang" (DS-M07) |
| Saved, but the refresh failed | the success toast, then an `Alert` (`warning`) with "Muat Ulang" |
| The record changed elsewhere | the banner of DS-M09 |
| No network, new version (EMP) | the strip of DS-EMP05 and DS-EMP06 |

- Never use a toast for an error, a warning, or a decision.
- Show one strip per region. Do not stack strips.
- A lasting state has no close button.

## Confirmation

- Confirm what destroys saved data, ends access, or drops unsaved work. Do not confirm a routine action: a needless dialog
  teaches the user to click it away.
- The question names the action and the object. The button repeats the verb.
- A Group action asks with the count and the names of the Companies: "Terapkan ke 3 perusahaan?"

## Busy

- The first load shows a skeleton. A later read keeps the rows, dimmed.
- A pending button is disabled and shows the wait text: "Menyimpan..."
- Work above 10 seconds runs in the worker (`backend-jobs`). Show `Progress` with a label and say that the user may leave.
- One busy sign per region.

## Status color

| Meaning | Token |
|---|---|
| Blocked, rejected, failed | `destructive` |
| Needs attention, near a limit | `warning` |
| Approved, active, done | `success` |
| Guidance | `info` |
| Draft, inactive, no meaning | `muted` pair |

- One status has one color on every screen. Its label and color come from `<feature>.labels.ts` (FU07).
- Never judge a person with a color. A red badge marks a record that needs work, not an employee.
