import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { CopyCompanies, CopyRequest } from "./copy.schema";

type Schemas = components["schemas"];

/** The answer names its rows without an id, and never reorders them. The place in the answer is the key of a row. */
const toDivision = ({ name, parent_name }: Schemas["CopyDivisionDTO"], index: number) => ({
    id: `d${index}`,
    name,
    parent_name,
});
const toRole = ({ division_name, position_name, rights }: Schemas["CopyRoleDTO"], index: number) => ({
    id: `r${index}`,
    division_name,
    position_name,
    rights: rights.map(({ module, labels }) => ({ module, labels })),
});

/** What a copy adds and skips. It changes nothing. */
export async function previewCopy(api: Api, body: CopyCompanies) {
    const answer = unwrap(await api.POST("/hr/group/organization/copy/preview", { body }));
    return {
        new_divisions: answer.new_divisions.map(toDivision),
        new_roles: answer.new_roles.map(toRole),
        skipped: { divisions: answer.skipped.divisions.map(toDivision), roles: answer.skipped.roles.map(toRole) },
        fingerprint: answer.fingerprint,
    };
}
export type CopyPreview = Awaited<ReturnType<typeof previewCopy>>;

export async function copyStructure(api: Api, body: CopyRequest) {
    const { divisions_added, roles_added, divisions_skipped, roles_skipped } = unwrap(
        await api.POST("/hr/group/organization/copy", { body }),
    );
    return { divisions_added, roles_added, divisions_skipped, roles_skipped };
}
