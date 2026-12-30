import type { QueryKey } from "@tanstack/react-query";

type TabMessage = { account: string; keys: readonly QueryKey[] };

/**
 * Tells the other tabs of one app which query keys changed (FD10). A message holds the account id and keys, never data.
 * A message of another account means a new sign-in or a sign-out: this tab loads again.
 */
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
