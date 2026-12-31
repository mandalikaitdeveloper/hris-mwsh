/**
 * The fragment of the change between the apps (ADR 0023). A key and a state travel only here, so no server log and no
 * Referer sees them. Both are base64url text. Anything else reads as nothing.
 */
const PART = "[A-Za-z0-9_-]{1,100}";
const BOTH = new RegExp(`^#(${PART})\\.(${PART})$`);
const ONE = new RegExp(`^#(${PART})$`);

export const switchFragment = (key: string, state: string) => `#${key}.${state}`;

export function readSwitchFragment(hash: string): { key: string; state: string } | null {
    const [, key, state] = BOTH.exec(hash) ?? [];
    return key && state ? { key, state } : null;
}

/** The send page gets the state alone. */
export const readSwitchState = (hash: string): string | null => ONE.exec(hash)?.[1] ?? null;
