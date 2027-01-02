/**
 * The one place that knows the two modes of the people. The active context decides the operations and the addresses;
 * every component stays the same.
 */
import type { ActiveContext } from "@hris/web-core/active-context";
import type { can } from "@hris/web-core/rights";
import { linkOptions } from "@tanstack/react-router";
import {
    addGroupPersonFn,
    addPersonFn,
    changeGroupPersonFn,
    changePersonFn,
    companyRoleOptionsFn,
    endAccessFn,
    endGroupAccessFn,
    exportGroupPeopleFn,
    exportPeopleFn,
    getGroupPersonFn,
    getPersonFn,
    giveCompanyRoleFn,
    giveRoleFn,
    issueGroupLinkFn,
    issueLinkFn,
    printGroupPeopleFn,
    printPeopleFn,
    roleOptionsFn,
    searchGroupPeopleFn,
    searchPeopleFn,
    takeCompanyRoleFn,
    takeRoleFn,
} from "./account.functions";
import type { ChangePersonBody, GiveRoleBody, NewPerson, PeopleQuery, PeopleReport, Removal } from "./account.schema";

type Operation = Parameters<typeof can>[1];
type ReadOptions = { signal?: AbortSignal; background?: boolean };
type OptionsRead = { q?: string; signal?: AbortSignal };
type InCompany = { company_id: string };

const OPERATIONS = {
    company: {
        list: "POST /hr/accounts/search",
        export: "POST /hr/accounts/export",
        read: "GET /hr/accounts/{id}",
        add: "POST /hr/accounts",
        change: "PATCH /hr/accounts/{id}",
        giveRole: "PUT /hr/accounts/{id}/role",
        takeRole: "DELETE /hr/accounts/{id}/role",
        link: "POST /hr/accounts/{id}/access-link",
        endAccess: "POST /hr/accounts/{id}/sessions/end",
    },
    group: {
        list: "POST /hr/group/accounts/search",
        export: "POST /hr/group/accounts/export",
        read: "GET /hr/group/accounts/{id}",
        add: "POST /hr/group/accounts",
        change: "PATCH /hr/group/accounts/{id}",
        giveRole: "PUT /hr/group/accounts/{id}/companies/{company_id}/role",
        takeRole: "DELETE /hr/group/accounts/{id}/companies/{company_id}/role",
        link: "POST /hr/group/accounts/{id}/access-link",
        endAccess: "POST /hr/group/accounts/{id}/sessions/end",
    },
} as const satisfies Record<ActiveContext["kind"], Record<string, Operation>>;

export const operationsOf = ({ kind }: ActiveContext) => OPERATIONS[kind];

export const peopleLink = (context: ActiveContext) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/accounts" })
        : linkOptions({ to: "/c/$companyId/accounts", params: { companyId: context.companyId } });
/** A plain address: the click adds the name of the channel (`useReports`). */
export const peoplePrintPath = (context: ActiveContext) =>
    context.kind === "group" ? "/group/print/accounts" : `/c/${context.companyId}/print/accounts`;
export const personLink = (context: ActiveContext, accountId: string) =>
    context.kind === "group"
        ? linkOptions({ to: "/group/accounts/$accountId", params: { accountId } })
        : linkOptions({
              to: "/c/$companyId/accounts/$accountId",
              params: { companyId: context.companyId, accountId },
          });

function everyCalls() {
    const context = { kind: "group" } as const;
    return {
        search: (search: PeopleQuery, signal?: AbortSignal) =>
            searchGroupPeopleFn({ data: { context, search }, signal }),
        exportCsv: (report: PeopleReport): Promise<Response> => exportGroupPeopleFn({ data: { context, report } }),
        print: (report: PeopleReport) => printGroupPeopleFn({ data: { context, report } }),
        read: (id: string, { signal, background }: ReadOptions = {}) =>
            getGroupPersonFn({ data: { context, id, background }, signal }),
        add: (body: NewPerson) => addGroupPersonFn({ data: { context, body } }),
        change: (id: string, body: ChangePersonBody) => changeGroupPersonFn({ data: { context, id, body } }),
        giveRole: (id: string, { company_id, ...body }: GiveRoleBody & InCompany) =>
            giveCompanyRoleFn({ data: { context, id, company_id, body } }),
        takeRole: (id: string, removal: Removal & InCompany) =>
            takeCompanyRoleFn({ data: { context, id, ...removal } }),
        issueLink: (id: string) => issueGroupLinkFn({ data: { context, id } }),
        endAccess: (id: string) => endGroupAccessFn({ data: { context, id } }),
        roleOptions: (company_id: string, { q, signal }: OptionsRead) =>
            companyRoleOptionsFn({ data: { context, company_id, q }, signal }),
    };
}

/** The context names the Company, and no reason is needed: the person gives only the own rights (BR9). */
function ownCalls(companyId: string): ReturnType<typeof everyCalls> {
    const context = { kind: "company", companyId } as const;
    return {
        search: ({ company_id: _, ...search }, signal) => searchPeopleFn({ data: { context, search }, signal }),
        exportCsv: ({ company_id: _, ...report }) => exportPeopleFn({ data: { context, report } }),
        print: ({ company_id: _, ...report }) => printPeopleFn({ data: { context, report } }),
        read: (id, { signal, background } = {}) => getPersonFn({ data: { context, id, background }, signal }),
        add: ({ name, email, roles }) =>
            addPersonFn({ data: { context, body: { name, email, role_id: roles[0]?.role_id ?? "" } } }),
        change: (id, body) => changePersonFn({ data: { context, id, body } }),
        giveRole: (id, { role_id, version }) => giveRoleFn({ data: { context, id, body: { role_id, version } } }),
        takeRole: (id, { version }) => takeRoleFn({ data: { context, id, version } }),
        issueLink: (id) => issueLinkFn({ data: { context, id } }),
        endAccess: (id) => endAccessFn({ data: { context, id } }),
        roleOptions: (_companyId, { q, signal }) => roleOptionsFn({ data: { context, q }, signal }),
    };
}

export const peopleCalls = (context: ActiveContext) =>
    context.kind === "group" ? everyCalls() : ownCalls(context.companyId);
