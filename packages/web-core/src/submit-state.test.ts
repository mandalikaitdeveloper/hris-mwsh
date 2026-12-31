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
