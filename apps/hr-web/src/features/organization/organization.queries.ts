import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { queryOptions } from "@tanstack/react-query";
import { companyOptionsFn } from "./organization.functions";
import { contextOf, type Place, structureCalls } from "./organization.mode";
import { listPositionsFn } from "./positions.functions";

const WATCH_MS = 60_000;
const all = (context: ActiveContext) => ["organization", context] as const;
const structureKey = (place: Place) => [...all(contextOf(place)), "structure", place.companyId] as const;

/** Both modes show the same structure, so a change in one reaches the other in the next tab too (FD10). */
export const structureKeys = (companyId: string) => [
    structureKey({ mode: "group", companyId }),
    [...all(company(companyId)), "structure", companyId] as const,
];
/** The name of a Position is a part of each Jabatan of every Company. */
export const EVERY_STRUCTURE = ["organization"] as const;

/**
 * Every key starts with the feature and the active context (FA06). A `watch…` read serves an open form. Nobody asked for
 * it, so it must not extend the session (S31).
 */
export const organizationQueries = {
    structure: (place: Place) =>
        queryOptions({
            queryKey: structureKey(place),
            queryFn: ({ signal }) => structureCalls(place).read({ signal }),
        }),
    watchStructure: (place: Place) =>
        queryOptions({
            queryKey: [...structureKey(place), "watch"],
            queryFn: ({ signal }) => structureCalls(place).read({ signal, background: true }),
            refetchInterval: WATCH_MS,
        }),
    positions: () =>
        queryOptions({
            queryKey: [...all(group), "positions"],
            queryFn: ({ signal }) => listPositionsFn({ data: { context: { kind: "group" } }, signal }),
        }),
    watchPositions: () =>
        queryOptions({
            queryKey: [...all(group), "positions", "watch"],
            queryFn: ({ signal }) =>
                listPositionsFn({ data: { context: { kind: "group" }, background: true }, signal }),
            refetchInterval: WATCH_MS,
        }),
    /** At most 20 active Companies whose name or code starts with `q`. */
    companies: (q: string) =>
        queryOptions({
            queryKey: [...all(group), "options", "company", { q }],
            queryFn: ({ signal }) =>
                companyOptionsFn({ data: { context: { kind: "group" }, q: q || undefined }, signal }),
        }),
    /** The Company that the address names, for its label. */
    company: (id: string) =>
        queryOptions({
            queryKey: [...all(group), "options", "company", { id }],
            queryFn: ({ signal }) => companyOptionsFn({ data: { context: { kind: "group" }, ids: [id] }, signal }),
        }),
};
