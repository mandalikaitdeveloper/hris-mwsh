# Stale data: second tab, second user

## Tab channel (FD10)

In `packages/web-core`: `tab-sync.ts` exists. It knows no identity: the app passes its name and the id of the Account.

```ts
import type { QueryKey } from "@tanstack/react-query";

type TabMessage = { account: string; keys: readonly QueryKey[] };

export function createTabSync(app: string, account: string, onKeys: (keys: readonly QueryKey[]) => void) {
  const channel = new BroadcastChannel(`hris-${app}`);
  channel.onmessage = ({ data }: MessageEvent<TabMessage>) => {
    if (data.account === account) return onKeys(data.keys);
    channel.close(); // one reload is enough
    window.location.reload();
  };
  channel.postMessage({ account, keys: [] } satisfies TabMessage);
  return {
    changed: (...keys: QueryKey[]) => channel.postMessage({ account, keys } satisfies TabMessage),
    close: () => channel.close(),
  };
}
```

- The signed-in layout opens it in an effect and closes it in the cleanup, on sign-out, and on an account change.
- One helper does both steps after a mutation: invalidate in this tab, then `changed(...)` for the others. A feature never
  calls `postMessage`.
- The other tab runs `invalidateQueries` for each key. Send the short prefix with the active context. A key holds no name,
  email, or search text (FS11).
- A message with another Account means a new sign-in in this browser. The tab loads again: it would show one person and act
  as another. Each tab announces its Account when it opens, and the sign-out sends an empty one.
- The two apps have different origins, so they never hear each other. That is intended.
- A switch of the Company is not an account change. It is a navigation of one tab (DS-HR03).

## Page without a draft

Nothing to build. TanStack Query reads again on focus and on reconnect when the data is older than `staleTime`. Do not switch
these off. Show the old rows, dimmed, until the new ones arrive.

## Open edit form (FD11)

1. The form copies the record and its `version` when it opens. Later reads never write into the form. Do not pass the live
   query result to the `values` option of React Hook Form: it resets the fields.
2. While the form is open, the detail query runs with `refetchInterval: 60_000`. TanStack Query pauses it in a hidden tab;
   leave `refetchIntervalInBackground` off.
3. Compare during render: `const changed = record.data !== undefined && record.data.version !== openedVersion`.
4. `changed` shows the banner of DS-M09 above the form. The user can keep typing.
5. "Muat Ulang" fills the form from the new record and takes its `version`. With a draft, it first asks "Buang perubahan?".
6. A save with the old `version` stays possible. The API answers 409 `stale_version`, and the form shows the same text.
7. The record is gone (404): the banner says "Data ini tidak ditemukan. Mungkin sudah dihapus.", and the save button goes away.
8. After an own save, take the new `version` from the answer. Otherwise the own save raises the banner.

A create form has no record to watch. A choice in it can become inactive; the save says so.

## API

- Each edit DTO has a required `version`. The `UPDATE` holds `AND version = @version` and adds 1 (D12).
- The detail DTO returns `version`. Every write that changes a visible field adds 1, also a status change and a job.
