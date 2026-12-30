# Objects and forms

Rules: DS-F03, DS-F04, DS-O01 to DS-O06. `frontend-forms` owns how a form is built.

## Sheet or page

Check the wizard first (`floorplans.md`). Use a right `Sheet` only when every line is true. Otherwise use an object page.

| Test | Sheet allowed when |
|---|---|
| Fields | 8 or fewer |
| Structure | one group, no section navigation |
| Line items | none. One fixed list of number fields without add or remove is allowed |
| Context | the user stays on the page that opened it |

- A dialog holds a decision, and at most one short input, such as a reason.
- A sheet is full width on a phone. Header and footer stay visible. The first focus is on the first field.
- The Company of the record shows in the sheet header when the form runs in the Group mode.

## Structure

- Order the fields as the user thinks. Group related fields under a title. A form with one group uses the form title.
- Do not hide a group behind a collapsed panel. Ask for fewer fields.
- Keep a unit on the row of its field. Align numbers right.
- Ask for personal data only when the task needs it. The helper text says why when it is not obvious.

## Control

| Need | Control |
|---|---|
| On or off, at once | `Switch` |
| On or off, saved with the form | `Checkbox` |
| One of up to 8 visible options | `RadioGroup` |
| One of 2 to 12 | `Select` |
| One of 13 to about 200 | combobox |
| One of more, or a record of another module | combobox with server search (`rbac` → options) |
| Several | multi-select combobox |
| Date, range, month | the date fields of `packages/ui` |

- Preselect only a safe default. A select that may stay empty shows "(Belum dipilih)".
- When two options can have one name, the second line tells them apart (the `hint` of the options endpoint).
- Limit a date by the business rule of the module, not by a guess.
- A code with leading zeros, such as an employee number, is text, never a number field.
- EMP: set `inputMode` and `autoComplete`, so the phone shows the right keyboard.

## Hidden, text, read-only, disabled

| State | Use when |
|---|---|
| Hidden | the user can never use it: permission or state |
| Text | the value is never editable |
| Read-only | it matters now and cannot change now |
| Disabled | the way to enable it is obvious |

## Validation

- Validate the whole form on save. The API is the authority (FF06).
- The message sits at the field and says how to fix it. It goes away as soon as the value is valid.
- Several errors in a long form also show an `Alert` above the submit button, which gets the focus (DS-M01).
- A warning does not block a save. An error does.

## Save, cancel, unsaved changes

- Footer: "Batal" at the left, the finishing action at the right. Create ends with "Tambah" or "Buat", edit with "Simpan".
- After a save, show the stored record and a toast. For serial entry, return to the list.
- A changed form asks "Buang perubahan?" with "Batal" and "Buang", for "Batal", Esc, a click outside, a navigation, and a
  switch of the Company.
- A lost answer keeps the form open (DS-M07). A changed record shows the banner of DS-M09.

## Delete and end

- `AlertDialog` names the object: "Hapus divisi Keuangan?" For several objects, give the count.
- Hide the action in a state that never allows it. Say what blocks it when the user can fix that.
- An action that ends access or a period of work names its effect and its date.

## Mass edit

- Offer it when the selected rows share editable fields. Use a sheet with the count: "Ubah 12 Karyawan".
- The first choice of each field is "Pertahankan Nilai". "Simpan" works after one field differs.
