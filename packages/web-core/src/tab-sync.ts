import type { QueryKey } from "@tanstack/react-query";

type TabMessage = { account: string; keys: readonly QueryKey[] };

/** A tab of another release can send another shape (FT03). No Zod: this file is a part of the first load. */
function isTabMessage(data: unknown): data is TabMessage {
    const { account, keys } = (data ?? {}) as Partial<Record<keyof TabMessage, unknown>>; // reason: checked below
    return typeof account === "string" && Array.isArray(keys) && keys.every((key) => Array.isArray(key));
}

/**
 * Tells the other tabs of one app which query keys changed (FD10). A message holds the account id and keys, never data.
 * A message of another account means a new sign-in or a sign-out: this tab loads again.
 *
 * `onReload` runs directly before that load. The browser asks about a draft while the load starts, so a page that must not
 * ask has to know it by then (FS14).
 */
export function createTabSync(
    app: string,
    account: string,
    onKeys: (keys: readonly QueryKey[]) => void,
    onReload?: () => void,
) {
    const channel = new BroadcastChannel(`hris-${app}`);
    let open = true;
    const close = () => {
        open = false;
        channel.close();
    };
    channel.onmessage = ({ data }: MessageEvent<unknown>) => {
        if (!isTabMessage(data)) return; // a reload could drop a draft
        if (data.account === account) return onKeys(data.keys);
        close(); // one reload is enough
        onReload?.();
        window.location.reload();
    };
    channel.postMessage({ account, keys: [] } satisfies TabMessage);
    return {
        changed: (...keys: QueryKey[]) => channel.postMessage({ account, keys } satisfies TabMessage),
        close,
        /** The session of this tab is over: the other tabs load again, and this one hears nothing more (BR25). */
        ended: () => {
            if (!open) return;
            channel.postMessage({ account: "", keys: [] } satisfies TabMessage);
            close();
        },
    };
}
