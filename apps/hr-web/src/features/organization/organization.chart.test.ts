import { expect, test } from "vitest";
import { DIREKSI, HR, JABATAN, STRUCTURE } from "./fake-api";
import {
    descendantsOf,
    fitZoom,
    foldableIds,
    hitsOf,
    isFolded,
    matchesName,
    pathOf,
    stepZoom,
    totalsOf,
} from "./organization.chart";
import { buildTree } from "./organization.tree";

const [top] = buildTree(STRUCTURE);
if (!top) throw new Error("the fixture has a top Division");

test("a box counts its own Jabatan and their people, not the Divisions below (L6)", () => {
    expect(totalsOf(top)).toEqual({ roles: 1, people: 1 });
});

test("a folded box says how many Divisions it hides, at every depth (L6)", () => {
    expect(descendantsOf(top)).toBe(1);
    const deep = buildTree({
        divisions: [
            { id: "a", parent_id: null, name: "A", version: 1 },
            { id: "b", parent_id: "a", name: "B", version: 1 },
            { id: "c", parent_id: "b", name: "C", version: 1 },
        ],
        roles: [],
    });
    expect(deep.map(descendantsOf)).toEqual([2]);
});

test("only a Division with a Division below can fold", () => {
    expect(foldableIds(buildTree(STRUCTURE))).toEqual([DIREKSI]);
});

test("a choice of the person wins over the start state of a box", () => {
    expect(isFolded({}, "a", false)).toBe(false);
    expect(isFolded({}, "a", true)).toBe(true);
    expect(isFolded({ a: false }, "a", true)).toBe(false);
    expect(isFolded({ a: true }, "a", false)).toBe(true);
});

test("a search marks the Divisions and the Jabatan that match, without a difference of capitals (L6)", () => {
    expect([...hitsOf(buildTree(STRUCTURE), " hr ")]).toEqual([HR, JABATAN]);
    expect([...hitsOf(buildTree(STRUCTURE), "manag")]).toEqual([JABATAN]);
    expect(hitsOf(buildTree(STRUCTURE), "  ").size).toBe(0);
    expect(matchesName("PT Contoh Satu", "satu")).toBe(true);
    expect(matchesName("PT Contoh Satu", "")).toBe(false);
});

test("the zoom goes in steps between 50% and 150% (L6)", () => {
    expect(stepZoom(100, 1)).toBe(110);
    expect(stepZoom(100, -1)).toBe(90);
    expect(stepZoom(150, 1)).toBe(150);
    expect(stepZoom(50, -1)).toBe(50);
    expect(stepZoom(73, 1)).toBe(80);
    expect(stepZoom(73, -1)).toBe(70);
});

test("Pas Layar shows the whole chart, never above 100% and never below 50% (L6)", () => {
    const size = (width: number, height: number) => ({ width, height });
    expect(fitZoom(size(800, 600), size(1000, 300))).toBe(80);
    expect(fitZoom(size(800, 600), size(400, 1000))).toBe(60);
    expect(fitZoom(size(800, 600), size(200, 100))).toBe(100);
    expect(fitZoom(size(800, 600), size(9000, 100))).toBe(50);
    expect(fitZoom(size(0, 0), size(0, 0))).toBe(100);
});

test("the path of a Division runs from the top (L8)", () => {
    expect(pathOf(STRUCTURE.divisions, HR)).toEqual(["Direksi", "HR"]);
    expect(pathOf(STRUCTURE.divisions, "gone")).toEqual([]);
});
