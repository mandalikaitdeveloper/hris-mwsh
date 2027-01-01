/**
 * The choices of the rights editor. The keys are opaque: the catalog of the API says which one needs which, and which one
 * this person may give or take (FS12). The API checks each save again (BR8, BR9, BR18, BR19).
 */
import type { RightsModule } from "./organization.server";

/** Each key of the catalog, chosen or not. */
export type Rights = Record<string, boolean>;

/** The value of "Tidak Ada". No key looks like it. */
export const NO_LEVEL = "none";

const everyRight = ({ levels, actions }: RightsModule) => [...levels, ...actions];

export function toRights(modules: RightsModule[], keys: readonly string[]): Rights {
    return Object.fromEntries(modules.flatMap(everyRight).map(({ key }) => [key, keys.includes(key)]));
}

/** The chosen keys of one module, and each key that they need. */
function heldIn(module: RightsModule, rights: Rights): Set<string> {
    const all = everyRight(module);
    const held = new Set<string>();
    const take = (key: string) => {
        if (held.has(key)) return;
        held.add(key);
        all.find((right) => right.key === key)?.requires.forEach(take);
    };
    for (const { key } of all) if (rights[key]) take(key);
    return held;
}

export const heldRights = (modules: RightsModule[], rights: Rights) =>
    modules.flatMap((module) => [...heldIn(module, rights)]);

export function levelOf(module: RightsModule, rights: Rights): string {
    const held = heldIn(module, rights);
    return module.levels.findLast(({ key }) => held.has(key))?.key ?? NO_LEVEL;
}

/** An action stays only while the new level still gives what it needs. "Tidak Ada" clears each of them. */
export function chooseLevel(module: RightsModule, rights: Rights, level: string): Rights {
    const next = { ...rights };
    for (const { key } of module.levels) next[key] = key === level;
    const levels = heldIn({ ...module, actions: [] }, next);
    for (const { key } of module.levels) next[key] = levels.has(key);
    for (const { key, requires } of module.actions)
        next[key] = rights[key] === true && level !== NO_LEVEL && requires.every((needed) => levels.has(needed));
    return next;
}

/** Whether this person may give or take every right that differs. */
function open(module: RightsModule, before: Rights, after: Rights): boolean {
    const [old, next] = [heldIn(module, before), heldIn(module, after)];
    return everyRight(module).every(({ key, grantable }) => grantable || old.has(key) === next.has(key));
}

export const levelChoices = (module: RightsModule, rights: Rights) =>
    [{ key: NO_LEVEL, label: "Tidak Ada" }, ...module.levels].map(({ key, label }) => ({
        value: key,
        label,
        disabled: !open(module, rights, chooseLevel(module, rights, key)),
    }));

export const toggleOpen = (module: RightsModule, rights: Rights, key: string) =>
    open(module, rights, { ...rights, [key]: !rights[key] });

/** The rights of a role in words, for a panel: each module that gives something, with its level and its actions. */
export function summaryOf(modules: RightsModule[], keys: readonly string[]) {
    const rights = toRights(modules, keys);
    return modules.flatMap((module) => {
        const held = heldIn(module, rights);
        const level = module.levels.find(({ key }) => key === levelOf(module, rights));
        const names = [level, ...module.actions.filter(({ key }) => held.has(key))].flatMap((right) =>
            right ? [right.label] : [],
        );
        return names.length > 0 ? [{ label: module.label, text: names.join(", ") }] : [];
    });
}
