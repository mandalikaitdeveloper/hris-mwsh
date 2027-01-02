import type { components } from "@hris/api-client";
import { type Api, unwrap } from "@hris/web-core/server";
import type { CompanyContext } from "#/features/organization/organization.schema";
import { env } from "#/server/env";
import { csvFile, toPrint } from "#/server/report";
import type {
    ChangePersonBody,
    GiveGroupRoleBody,
    GiveRoleBody,
    NewPerson,
    NewPersonForm,
    PeopleQuery,
    PeopleReport,
    Removal,
} from "./account.schema";

type Schemas = components["schemas"];

/** Only the fields that the screens use reach the browser (FD02). `role_name` is the Jabatan, or the Group role. */
type AnyRow = Omit<Schemas["AccountRowDTO"], "role_name">;
const toRow = ({ id, name, username, access_state }: AnyRow, role: string | null) => ({
    id,
    name,
    username,
    role_name: role,
    access_state,
});
const toProfile = (profile: Schemas["AccountProfile"]) => {
    const { id, name, username, email, access_state, name_from_employee, version } = profile;
    return { id, name, username, email, access_state, name_from_employee, version };
};
const toChangedRole = ({ id, name, version }: Schemas["ChangedRoleDTO"]) => ({ id, name, version });
const toOption = ({ id, label }: Schemas["RoleOption"]) => ({ id, label });

export type PersonRow = ReturnType<typeof toRow>;
export type Profile = ReturnType<typeof toProfile>;
export type ChangedRole = ReturnType<typeof toChangedRole>;
export type CompanyRole = {
    company_id: string;
    /** Null in the Company mode: the session knows the name of the active Company. */
    company_name: string | null;
    role_id: string;
    role_name: string;
};
/** One shape for both modes. The Company mode knows its own Company only, and never a Group role (BR17). */
export type Person = Profile & {
    group_role: { id: string; name: string; is_system: boolean } | null;
    roles: CompanyRole[];
};

/**
 * The page of the employee app that takes the token (`docs/modules/auth/flow.md` → Access link). The token sits in the
 * fragment, so no server log sees it. The address comes from the environment, never from a request.
 */
const toLink = ({ token, purpose }: Schemas["AccessLinkDTO"]) => ({
    url: `${new URL("/access", env.EMPLOYEE_APP_URL).href}#${token}`,
    purpose,
});
export type AccessLink = ReturnType<typeof toLink>;

/** The people of the active Company. */
export function ownPeople(api: Api, { companyId }: CompanyContext) {
    // The contract asks for the header by name. The API checks the Company on each call (S09).
    const header = { "X-Company-Id": companyId };
    const at = (id: string) => ({ header, path: { id } });
    return {
        search: async (body: Omit<PeopleQuery, "company_id">) => {
            const page = unwrap(await api.POST("/hr/accounts/search", { params: { header }, body }));
            return { items: page.items.map((row) => toRow(row, row.role_name)), total: page.total };
        },
        exportCsv: async (body: Omit<PeopleReport, "company_id">) => {
            const file = await api.POST("/hr/accounts/export", { params: { header }, body, parseAs: "arrayBuffer" });
            return csvFile(unwrap(file));
        },
        print: async (body: Omit<PeopleReport, "company_id">) =>
            toPrint(unwrap(await api.POST("/hr/accounts/print", { params: { header }, body }))),
        read: async (id: string): Promise<Person> => {
            const answer = unwrap(await api.GET("/hr/accounts/{id}", { params: at(id) }));
            // The contract does not say it in the type: an Employee without a Jabatan has none.
            const role = answer.role as Schemas["AccountRoleDTO"] | null;
            const roles = role
                ? [{ company_id: companyId, company_name: null, role_id: role.id, role_name: role.name }]
                : [];
            return { ...toProfile(answer), group_role: null, roles };
        },
        add: async (body: NewPersonForm) =>
            toLink(unwrap(await api.POST("/hr/accounts", { params: { header }, body })).link),
        change: async (id: string, body: ChangePersonBody) =>
            toProfile(unwrap(await api.PATCH("/hr/accounts/{id}", { params: at(id), body }))),
        giveRole: async (id: string, body: Omit<GiveRoleBody, "reason">) =>
            toChangedRole(unwrap(await api.PUT("/hr/accounts/{id}/role", { params: at(id), body }))),
        takeRole: async (id: string, version: number) => {
            unwrap(await api.DELETE("/hr/accounts/{id}/role", { params: { ...at(id), query: { version } } }));
        },
        issueLink: async (id: string) =>
            toLink(unwrap(await api.POST("/hr/accounts/{id}/access-link", { params: at(id) }))),
        endAccess: async (id: string) => {
            unwrap(await api.POST("/hr/accounts/{id}/sessions/end", { params: at(id) }));
        },
        roleOptions: async (q?: string) => {
            const params = { header, query: { q } };
            return unwrap(await api.GET("/hr/organization/roles/options", { params })).items.map(toOption);
        },
    };
}

/** The people of every Company, from the Group mode. */
export function everyPerson(api: Api) {
    const at = (id: string) => ({ path: { id } });
    const inCompany = (id: string, company_id: string) => ({ path: { id, company_id } });
    return {
        search: async (body: PeopleQuery) => {
            const page = unwrap(await api.POST("/hr/group/accounts/search", { body }));
            return { items: page.items.map((row) => toRow(row, row.group_role_name)), total: page.total };
        },
        exportCsv: async (body: PeopleReport) =>
            csvFile(unwrap(await api.POST("/hr/group/accounts/export", { body, parseAs: "arrayBuffer" }))),
        print: async (body: PeopleReport) => toPrint(unwrap(await api.POST("/hr/group/accounts/print", { body }))),
        read: async (id: string): Promise<Person> => {
            const answer = unwrap(await api.GET("/hr/group/accounts/{id}", { params: at(id) }));
            // The contract does not say it in the type: most people have no Group role.
            const role = answer.group_role as Schemas["AccountGroupRoleDTO"] | null;
            return {
                ...toProfile(answer),
                group_role: role && { id: role.id, name: role.name, is_system: role.is_system },
                roles: answer.roles.map(({ company_id, company_name, role_id, role_name }) => ({
                    company_id,
                    company_name,
                    role_id,
                    role_name,
                })),
            };
        },
        add: async (body: NewPerson) => toLink(unwrap(await api.POST("/hr/group/accounts", { body })).link),
        change: async (id: string, body: ChangePersonBody) =>
            toProfile(unwrap(await api.PATCH("/hr/group/accounts/{id}", { params: at(id), body }))),
        giveRole: async (id: string, companyId: string, body: GiveRoleBody) => {
            const request = { params: inCompany(id, companyId), body };
            return toChangedRole(unwrap(await api.PUT("/hr/group/accounts/{id}/companies/{company_id}/role", request)));
        },
        takeRole: async (id: string, companyId: string, query: Removal) => {
            const params = { ...inCompany(id, companyId), query };
            unwrap(await api.DELETE("/hr/group/accounts/{id}/companies/{company_id}/role", { params }));
        },
        giveGroupRole: async (id: string, body: GiveGroupRoleBody) =>
            toChangedRole(unwrap(await api.PUT("/hr/group/accounts/{id}/group-role", { params: at(id), body }))),
        takeGroupRole: async (id: string, query: Removal) => {
            unwrap(await api.DELETE("/hr/group/accounts/{id}/group-role", { params: { ...at(id), query } }));
        },
        issueLink: async (id: string) =>
            toLink(unwrap(await api.POST("/hr/group/accounts/{id}/access-link", { params: at(id) }))),
        endAccess: async (id: string) => {
            unwrap(await api.POST("/hr/group/accounts/{id}/sessions/end", { params: at(id) }));
        },
        resetFactor: async (id: string) => {
            unwrap(await api.POST("/hr/group/accounts/{id}/second-factor/reset", { params: at(id) }));
        },
        roleOptions: async (company_id: string, q?: string) => {
            const params = { path: { company_id }, query: { q } };
            const path = "/hr/group/companies/{company_id}/organization/roles/options";
            return unwrap(await api.GET(path, { params })).items.map(toOption);
        },
        groupRoleOptions: async (q?: string) =>
            unwrap(await api.GET("/hr/group/roles/options", { params: { query: { q } } })).items.map(toOption),
    };
}
