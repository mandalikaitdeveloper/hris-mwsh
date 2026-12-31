---
name: frontend-forms
description: 'Forms with React Hook Form + Zod 4 and POST server functions: schema that satisfies the DTO, 422/409 mapping, sheets, reason dialogs, unsaved changes, stale version, Idempotency-Key, lost answer. Use for create, edit, sign-in, or confirm forms: "bikin form", "validasi".'
---

# Frontend: Forms and Mutations

Rules: FF01–FF08, FD09, FD11, FS01, FS09, FS10, DS-O01 to DS-O06, DS-M01, DS-M07, DS-M09. Read `frontend-dev-flow` first.
Working code: `../frontend-dev-flow/templates/example/apps/hr-web/src/features/division/components/` →
`division-form.tsx` (create and edit), `deactivate-dialog.tsx` (S11 mutation).

## 1. Schema

```ts
export const divisionForm = z.object({
    name: z.string().trim().min(1, "Nama divisi wajib diisi.").max(100, "Nama divisi maksimal 100 karakter."),
}) satisfies z.ZodType<Schemas["CreateDivisionRequest"]>;
```

- Use the DTO field names. Each message says how to fix the value.
- The input of the server function is a second schema around it: `z.object({ context: activeContext, body: divisionForm })`.
- A status, balance, total, owner, person, or Company is never a field (FS09).
- When a field and the DTO differ in type, convert at the field. `useForm` knows both types: `z.input` for the fields and
  `z.output` for the submit. Never `z.coerce` (FF04).

## 2. Form

```tsx
const form = useForm({ resolver: zodResolver(divisionForm), defaultValues: { name: division?.name ?? "" } });
const save = useMutation({
    mutationFn: (body: Values) => createDivisionFn({ data: { context, body } }),
    onSuccess: () => {
        toast.success(DIVISION_TEXT.saved);
        refresh(divisionQueries.all(context));
        onClose();
    },
    onError: (cause) => applyFormError(form, cause, DIVISION_ERRORS),
});
```

```tsx
<form noValidate method="post" onSubmit={form.handleSubmit((body) => save.mutateAsync(body).catch(() => {}))}>
    <TextField control={form.control} name="name" label="Nama Divisi" required />
    <FormAlert>{form.formState.errors.root?.server?.message}</FormAlert>
    <Button type="submit" variant="success" disabled={save.isPending}>
        {save.isPending ? "Menyimpan..." : "Simpan"}
    </Button>
</form>
```

- `zodResolver` comes from `@hookform/resolvers/zod`. Give every field a default value.
- `mutateAsync(...).catch(() => {})` keeps `handleSubmit` busy until the answer; `onError` handles the failure.
- `autoComplete`: the right token for the own data of the person, "off" for data about another person (FF09).
- `method="post"`: a submit before the hydration must not write the values into the URL.
- A field component uses `useController`. It owns label, required mark, `aria-invalid`, and message (DS-O01).
- Read another field with `useWatch({ control, name })`, not with `form.watch()`.
- The submit button follows DS-O04: disabled while a field is open, an edit has no change, the request runs, or the save succeeded. Use the shared
  parts of `packages/ui` and `packages/web-core`, never an own condition. The form uses `mode: "onTouched"`, so the reason shows before a submit.
  Pages of the brand frame only use the busy state.

## 3. Server errors (FF06)

`applyFormError(form, cause, <FEATURE>_ERRORS)` of `packages/web-core`:

| Answer | Shown |
|---|---|
| 422 or 409 `conflict` with details of known fields | at the fields; the first one gets the focus. `required` and `taken` have a fixed text or the one of `<FEATURE>_ERRORS`; `invalid` shows the text of the API |
| a detail that no field shows | also the form message |
| 409, 403, 404, 429 | the form message with the known text |
| 5xx, unknown | the generic text with "Kode bantuan" |
| 401 | the query client ends the session and opens the sign-in page |

A failed save keeps the input. `FormAlert` takes the focus. An error never goes to a toast (DS-M01).

## 4. Special cases

| Case | Pattern |
|---|---|
| Create or edit, at most 8 fields | a right `Sheet`. The parent mounts the form to open it, so it starts with fresh values |
| Changed form closes | "Buang perubahan?" with "Buang" and "Batal": `DiscardDialog`; on a page also `useBlocker` (below) |
| A choice from another module | the reference combobox and its options operation (`rbac`); never the list of that module |
| Reason needed | `AlertDialog` with one required field "Alasan" and the verb as its button |
| The record changes while the form is open | the banner of DS-M09; the draft stays (`live-updates`) |
| 409 `stale_version` | keep the draft and its `version`; "Muat Ulang" is the only way to take the new row |
| 409 `invalid_state` | show the text, refresh the list, and offer to close |
| File | `file-upload` |

Page form with unsaved changes:

```tsx
const { isDirty, isSubmitSuccessful } = form.formState;
const blocker = useBlocker({
    shouldBlockFn: () => isDirty && !isSubmitSuccessful,
    enableBeforeUnload: isDirty && !isSubmitSuccessful,
    withResolver: true,
});
// blocker.status === "blocked": show DiscardDialog, then blocker.proceed() or blocker.reset()
```

## 5. S11 mutation: status, balance, money

1. `const [idempotencyKey] = useState(() => crypto.randomUUID())`: one key per opened dialog.
2. Send it in the input of the server function. A retry sends the same key **and the same body**.
3. `isUncertain(cause)` is true for a lost network and a 5xx: the change may have happened. Show "Status penyimpanan belum
   pasti", make the fields read-only, and offer "Kirim Ulang" and "Periksa Data" (DS-M07).
4. 409 `idempotency_in_progress`: wait and send again. 422 `idempotency_key_reused`: the body changed, so open a new form.
5. The browser never says "gagal" for an answer that it did not get. A save without a key sends the user to the list first:
   set `no_connection` in `<FEATURE>_ERRORS`.

`crypto.randomUUID()` needs HTTPS or `localhost`. A phone that opens `http://<LAN address>` has neither: test with HTTPS.

## 6. `employee-web`

- One column, fields of 44px with 16px text, and the right keyboard: `inputMode`, `autoComplete`, `enterKeyHint` (DS-EMP03).
- The save button stays above the keyboard (DS-EMP04).
- `networkMode: "always"` on a mutation: without a network it fails at once and says so (DS-EMP05).

## Check

- [ ] Works with the keyboard, on a slow network, and with a double click.
- [ ] Tests: field error, form message, input kept, banner with a kept draft.
- [ ] An S11 form has a test that a retry sends the same key.
