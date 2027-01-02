import { type Operation, operations } from "@hris/api-client";

/** From the session answer of the API, for one active context. */
export type Rights = { permissions: readonly string[]; references: readonly string[] };
/** A list of keys means that one of them is enough. */
type Gate = { permission: string | readonly string[] } | { reference: string } | { session: true } | { public: true };
const gates: Record<Operation, Gate> = operations;

/** May this person call the operation? Hides an action in the UI; the server asks again (FS01, FS12). */
export function can(rights: Rights, name: Operation): boolean {
    const gate = gates[name];
    if ("permission" in gate) return [gate.permission].flat().some((key) => rights.permissions.includes(key));
    if ("reference" in gate) return rights.references.includes(gate.reference);
    return true; // `public` or `session`: no key
}
