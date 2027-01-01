import { useEffect, useState } from "react";
import { type FieldValues, get, type Path, type UseFormReturn, useWatch } from "react-hook-form";

/** A Zod schema fits. It must have no async check: the button asks during the render. */
type Schema = {
    safeParse: (value: unknown) => { success: boolean; error?: { issues: { path: PropertyKey[] }[] } };
};

type Options<T extends FieldValues, O> = {
    form: UseFormReturn<T, unknown, O>;
    mutation: { isPending: boolean; isSuccess: boolean; submittedAt: number };
    /** The schema of the resolver. It finds the open fields before the person leaves them. */
    schema: Schema;
    /** The label of each field, in the order of the form. */
    labels: Record<keyof T & string, string>;
    /** An edit form: without a change there is nothing to save. */
    edit: boolean;
};

export type SubmitState = {
    blocked: boolean;
    busy: boolean;
    /** There is nothing to save: an edit form without a change, or a save that nothing changed since. */
    unchanged: boolean;
    /** The labels of the fields that miss a value. */
    empty: string[];
    /** The labels of the filled fields that the schema or the server refused. */
    wrong: string[];
};

/** Spaces alone are no value: the schemas trim them. */
const isEmpty = (value: unknown) =>
    value === undefined ||
    value === null ||
    (typeof value === "string" && value.trim() === "") ||
    (Array.isArray(value) && value.length === 0);

/**
 * When the submit button is disabled, and why (DS-O04). Give the form `mode: "onTouched"`, so a field shows its message
 * when the person leaves it.
 */
export function useSubmitState<T extends FieldValues, O>(options: Options<T, O>): SubmitState {
    const { form, mutation, schema, labels, edit } = options;
    useWatch({ control: form.control }); // renders again on each change
    const values = form.getValues();
    const { errors, isDirty, isSubmitting } = form.formState;

    // An error of the server never locks a form: the change of its field takes it away.
    useEffect(() => {
        const watching = form.watch((_, { name }) => {
            const field = name?.split(".")[0] as Path<T> | undefined; // reason: the first part of a path is a field
            if (field && form.getFieldState(field).error?.type === "server") form.clearErrors(field);
        });
        return () => watching.unsubscribe();
    }, [form]);

    // What the last request sent. A change that was typed while it ran stays a change.
    const current = JSON.stringify(values);
    const [sent, setSent] = useState({ at: 0, values: "" });
    if (mutation.submittedAt !== sent.at) setSent({ at: mutation.submittedAt, values: current });
    const saved = mutation.isSuccess && sent.values === current;

    const parsed = schema.safeParse(values);
    const paths = parsed.success ? [] : (parsed.error?.issues.map((issue) => issue.path) ?? []);
    const refused = new Set<PropertyKey | undefined>([...paths.map(([name]) => name), ...Object.keys(errors)]);
    /** A list whose lines only miss a choice is empty too. A wrong value or a refusal of the server makes it wrong. */
    const missesValue = (name: string) => {
        if (isEmpty(values[name])) return true;
        const inField = paths.filter((path) => path[0] === name);
        const missing = inField.every((path) => path.length > 1 && isEmpty(get(values, path.join("."))));
        return inField.length > 0 && missing && errors[name]?.type !== "server";
    };
    const open = Object.entries<string>(labels).filter(([name]) => refused.has(name));
    const labelsOf = (fields: [string, string][]) => fields.map(([, label]) => label);
    const empty = labelsOf(open.filter(([name]) => missesValue(name)));
    const wrong = labelsOf(open.filter(([name]) => !missesValue(name)));

    const busy = mutation.isPending || isSubmitting;
    const unchanged = saved || (edit && !isDirty);
    return { blocked: busy || unchanged || open.length > 0, busy, unchanged, empty, wrong };
}
