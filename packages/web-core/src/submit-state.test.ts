// @vitest-environment happy-dom
import { act, cleanup, renderHook } from "@testing-library/react";
import { useForm } from "react-hook-form";
import { afterEach, describe, expect, it } from "vitest";
import { z } from "zod";
import { useSubmitState } from "./submit-state";

afterEach(cleanup);

const schema = z.object({ name: z.string().trim().min(1), code: z.string().min(1).max(3) });
const labels = { name: "Nama", code: "Kode" };
type Values = z.infer<typeof schema>;
type Mutation = { isPending: boolean; isSuccess: boolean; submittedAt: number };

const idle: Mutation = { isPending: false, isSuccess: false, submittedAt: 0 };
const filled: Values = { name: "PT Satu", code: "PTS" };

function setup({ values = filled, edit = false } = {}) {
    return renderHook(
        (mutation: Mutation) => {
            const form = useForm<Values>({ defaultValues: values });
            const state = useSubmitState({ form, mutation, schema, labels, edit });
            // The page reads the errors, so the form tells about them.
            const errors = form.formState.errors;
            return { form, state, errors };
        },
        { initialProps: idle },
    );
}
const change = (view: ReturnType<typeof setup>, name: keyof Values, value: string) =>
    act(() => view.result.current.form.setValue(name, value, { shouldDirty: true }));
const serverError = (view: ReturnType<typeof setup>, name: keyof Values | "root.server") =>
    act(() => view.result.current.form.setError(name, { type: "server", message: "Sudah dipakai." }));

describe("useSubmitState (DS-O04)", () => {
    it("is open for a complete new form", () => {
        expect(setup().result.current.state).toEqual({
            blocked: false,
            busy: false,
            unchanged: false,
            empty: [],
            wrong: [],
        });
    });

    it("separates empty and wrong fields, each in the order of the labels", () => {
        const view = setup({ values: { name: "", code: "TERLALU" } });
        expect(view.result.current.state).toMatchObject({ blocked: true, empty: ["Nama"], wrong: ["Kode"] });
        change(view, "name", "PT Satu");
        expect(view.result.current.state).toMatchObject({ blocked: true, empty: [], wrong: ["Kode"] });
        change(view, "code", "PTS");
        expect(view.result.current.state.blocked).toBe(false);
        change(view, "name", "");
        change(view, "code", "");
        expect(view.result.current.state).toMatchObject({ blocked: true, empty: ["Nama", "Kode"], wrong: [] });
    });

    it("counts a field with only spaces as empty, as the schema trims it", () => {
        const view = setup({ values: { name: "  ", code: "PTS" } });
        expect(view.result.current.state).toMatchObject({ blocked: true, empty: ["Nama"], wrong: [] });
    });

    describe("a list", () => {
        const line = z.object({ role: z.uuid(), note: z.string().max(3) });
        const listSchema = z.object({ lines: z.array(line).min(1).max(2) });
        type List = z.infer<typeof listSchema>;
        const role = "cccccccc-cccc-4ccc-8ccc-ccccccccccc1";
        const complete = { role, note: "" };
        const missing = { role: "", note: "" };
        const stateOf = (lines: List["lines"], refused = false) => {
            const view = renderHook(() => {
                const form = useForm<List>({ defaultValues: { lines } });
                const labels = { lines: "Jabatan" };
                const state = useSubmitState({ form, mutation: idle, schema: listSchema, labels, edit: false });
                return { form, state };
            });
            if (refused) act(() => view.result.current.form.setError("lines", { type: "server", message: "x" }));
            const { blocked, empty, wrong } = view.result.current.state;
            return { blocked, empty, wrong };
        };
        const isOpen = { blocked: true, empty: ["Jabatan"], wrong: [] };
        const isWrong = { blocked: true, empty: [], wrong: ["Jabatan"] };

        it("is empty without a line, and while a line misses its choice", () => {
            expect(stateOf([])).toEqual(isOpen);
            expect(stateOf([missing])).toEqual(isOpen);
            expect(stateOf([complete, missing])).toEqual(isOpen);
            expect(stateOf([complete])).toEqual({ blocked: false, empty: [], wrong: [] });
        });

        it("is wrong with a wrong value, also beside a line that misses its choice", () => {
            expect(stateOf([{ role: "x", note: "" }])).toEqual(isWrong);
            expect(stateOf([missing, { role, note: "long" }])).toEqual(isWrong);
        });

        it("is wrong when the list itself is refused, by the schema or by the server", () => {
            expect(stateOf([complete, complete, complete])).toEqual(isWrong);
            expect(stateOf([complete, complete, missing])).toEqual(isWrong);
            expect(stateOf([complete], true)).toEqual(isWrong);
            expect(stateOf([missing], true)).toEqual(isWrong);
        });
    });

    it("blocks an edit form without a change", () => {
        const view = setup({ edit: true });
        expect(view.result.current.state).toMatchObject({ blocked: true, unchanged: true, empty: [], wrong: [] });
        change(view, "name", "PT Dua");
        expect(view.result.current.state).toMatchObject({ blocked: false, unchanged: false });
        change(view, "name", "PT Satu");
        expect(view.result.current.state).toMatchObject({ blocked: true, unchanged: true });
    });

    it("is busy while the request runs", () => {
        const view = setup();
        view.rerender({ isPending: true, isSuccess: false, submittedAt: 1 });
        expect(view.result.current.state).toMatchObject({ blocked: true, busy: true });
    });

    it("stays blocked after a save until something changes", () => {
        const view = setup();
        view.rerender({ isPending: true, isSuccess: false, submittedAt: 1 });
        view.rerender({ isPending: false, isSuccess: true, submittedAt: 1 });
        expect(view.result.current.state).toMatchObject({ blocked: true, busy: false, unchanged: true });
        change(view, "name", "PT Dua");
        expect(view.result.current.state).toMatchObject({ blocked: false, unchanged: false });
    });

    it("keeps a change that was typed while the save ran", () => {
        const view = setup();
        view.rerender({ isPending: true, isSuccess: false, submittedAt: 1 });
        change(view, "name", "PT Dua");
        view.rerender({ isPending: false, isSuccess: true, submittedAt: 1 });
        expect(view.result.current.state.blocked).toBe(false);
    });

    it("opens again after a failed save", () => {
        const view = setup();
        view.rerender({ isPending: true, isSuccess: false, submittedAt: 1 });
        view.rerender({ isPending: false, isSuccess: false, submittedAt: 1 });
        expect(view.result.current.state.blocked).toBe(false);
    });

    it("never blocks for the form message of the server", () => {
        const view = setup();
        serverError(view, "root.server");
        expect(view.result.current.state).toMatchObject({ blocked: false, empty: [], wrong: [] });
    });

    it("blocks a filled field that the server refused as a wrong one until that field changes", () => {
        const view = setup();
        serverError(view, "code");
        expect(view.result.current.state).toMatchObject({ blocked: true, empty: [], wrong: ["Kode"] });
        change(view, "name", "PT Dua");
        expect(view.result.current.state).toMatchObject({ empty: [], wrong: ["Kode"] });
        change(view, "code", "PTD");
        expect(view.result.current.state).toMatchObject({ blocked: false, empty: [], wrong: [] });
        expect(view.result.current.errors.code).toBeUndefined();
    });
});
