import { expect, test } from "vitest";
import { MODULES } from "./fake-api";
import {
    chooseLevel,
    copyRights,
    countOf,
    diffOf,
    heldRights,
    levelChoices,
    levelOf,
    NO_LEVEL,
    type Rights,
    searchModules,
    toggleOpen,
    toRights,
} from "./rights";
import { replaceKeysBody } from "./rights.schema";

const [tree, people] = MODULES;
const [see, edit, erase, give] = ["tree:see", "tree:edit", "tree:erase", "tree:give"];
const rights = (...keys: string[]): Rights => toRights(MODULES, keys);
const held = (value: Rights) => heldRights(MODULES, value).sort();

test("a level is the highest one that the role holds (BR5)", () => {
    expect(levelOf(tree, rights())).toBe(NO_LEVEL);
    expect(levelOf(tree, rights(see))).toBe(see);
    expect(levelOf(tree, rights(see, edit))).toBe(edit);
});

test("Kelola switches Lihat on, by the requires of the catalog (BR5)", () => {
    expect(held(chooseLevel(tree, rights(), edit))).toEqual([edit, see]);
    expect(held(chooseLevel(tree, rights(see, edit), see))).toEqual([see]);
});

test("Tidak Ada clears the actions of its module, and touches no other module", () => {
    const before = rights(see, edit, erase, "people:see");
    expect(held(chooseLevel(tree, before, NO_LEVEL))).toEqual(["people:see"]);
});

test("Kelola to Lihat keeps an action that needs Lihat only", () => {
    expect(held(chooseLevel(tree, rights(see, edit, erase), see))).toEqual([erase, see]);
});

test("an action switches the level to Lihat at least", () => {
    const ticked = { ...rights(), [erase]: true };
    expect(levelOf(tree, ticked)).toBe(see);
    expect(held(ticked)).toEqual([erase, see]);
});

test("a level that would give or take a right that the actor may not is closed (BR9, BR19)", () => {
    const open = (value: Rights, module = people) =>
        levelChoices(module, value)
            .filter(({ disabled }) => !disabled)
            .map(({ label }) => label);
    // The actor may give "Lihat" of the people, and not "Kelola".
    expect(open(rights())).toEqual(["Tidak Ada", "Lihat"]);
    // The role holds "Kelola": taking it away is closed too.
    expect(open(rights("people:see", "people:edit"))).toEqual(["Kelola"]);
    // "Tidak Ada" would take "Atur hak akses", which this actor may not take.
    expect(open(rights(see, give), tree)).toEqual(["Lihat", "Kelola"]);
});

test("a tick is open only when the actor may give each right that it moves", () => {
    expect(toggleOpen(tree, rights(), erase)).toBe(true);
    expect(toggleOpen(tree, rights(see), give)).toBe(false);
    expect(toggleOpen(tree, rights(see, give), give)).toBe(false);
});

test("the labels of the levels follow the copy table (DS-W10)", () => {
    expect(levelChoices(tree, rights()).map(({ label }) => label)).toEqual(["Tidak Ada", "Lihat", "Kelola"]);
});

test("the request holds opaque keys, a reason of the list, and a version", () => {
    const body = { keys: [see], reason: "other", version: 1 };
    expect(replaceKeysBody.safeParse(body).success).toBe(true);
    expect(replaceKeysBody.safeParse({ ...body, reason: "x" }).success).toBe(false);
    expect(replaceKeysBody.safeParse({ ...body, keys: Array(101).fill(see) }).success).toBe(false);
});

test("the count of a module is its level and its actions that are held, of all of them", () => {
    expect(countOf(tree, rights())).toEqual({ held: 0, all: 3 });
    expect(countOf(tree, rights(edit, erase))).toEqual({ held: 2, all: 3 });
    expect(countOf(people, rights("people:see"))).toEqual({ held: 1, all: 1 });
});

test("the difference counts the keys that the draft adds and takes", () => {
    expect(diffOf(MODULES, [see], rights(see))).toEqual({ added: 0, removed: 0 });
    expect(diffOf(MODULES, [see, erase], rights(see, edit))).toEqual({ added: 1, removed: 1 });
    // A tick alone brings the level that it needs.
    expect(diffOf(MODULES, [], { ...rights(), [erase]: true })).toEqual({ added: 2, removed: 0 });
});

test("the search finds a module by its name, and an extra right by its name", () => {
    const found = (text: string) =>
        searchModules(MODULES, text).map(({ label, actions }) => [label, actions.map((action) => action.label)]);
    expect(found(" ")).toHaveLength(2);
    expect(found("struktur")).toEqual([["Struktur Organisasi", ["Hapus permanen", "Atur hak akses"]]]);
    expect(found("PERMANEN")).toEqual([["Struktur Organisasi", ["Hapus permanen"]]]);
    expect(found("kelola").map(([label]) => label)).toEqual(["Struktur Organisasi", "Pengguna"]);
    expect(found("zzz")).toEqual([]);
});

test("a copy takes each right that the actor may give from the source (L11)", () => {
    const copied = copyRights(MODULES, rights(see, erase), [see, edit]);
    expect(held(copied.rights)).toEqual([edit, see]);
    expect(copied.kept).toEqual([]);
});

test("a copy keeps the target value of a right that the actor may not give, and names it (BR9, BR19)", () => {
    const kept = copyRights(MODULES, rights(see, give), ["people:see", "people:edit"]);
    // "Atur hak akses" stays, so the level that it needs stays too.
    expect(held(kept.rights)).toEqual(["people:see", give, see].sort());
    expect(kept.kept).toEqual(["Struktur Organisasi: Atur hak akses", "Pengguna: Kelola"]);
});

test("a copy leaves out a right that needs one the actor may not give", () => {
    const module = {
        ...tree,
        levels: tree.levels.map((level) => ({ ...level, grantable: false })),
    };
    const copied = copyRights([module], toRights([module], []), [see, erase]);
    expect(heldRights([module], copied.rights)).toEqual([]);
    expect(copied.kept).toEqual(["Struktur Organisasi: Lihat", "Struktur Organisasi: Hapus permanen"]);
});
