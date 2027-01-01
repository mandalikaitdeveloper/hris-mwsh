import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { LargeDialog } from "@hris/ui/large-dialog";
import { type ActiveContext, group } from "@hris/web-core/active-context";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { can } from "@hris/web-core/rights";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { ShieldCheck, X } from "lucide-react";
import { type ReactNode, useState } from "react";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { replaceGroupRoleKeysFn } from "../group-roles.functions";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { contextOf, operationsOf, type Place, structureCalls } from "../organization.mode";
import { GROUP_ROLES, organizationQueries, structureKeys } from "../organization.queries";
import type { RoleRights } from "../organization.server";
import { GROUP_ROLE_TEXT, RIGHTS_TEXT } from "../rights.labels";
import type { ReplaceKeysBody } from "../rights.schema";
import { DataStates } from "./data-states";
import { HolderList } from "./holder-list";
import { type Copy, RightsEditor, type RightsSource } from "./rights-editor";
import { RightsText } from "./rights-modules";

export type { RightsSource };

type RoleQuery = ReturnType<typeof organizationQueries.role> | ReturnType<typeof organizationQueries.groupRole>;

type JabatanProps = {
    place: Place;
    roleId: string;
    /** Names the Company of a Group action (DS-HR05). */
    companyName?: string;
    /** The other Jabatan of the same Company. */
    sources: RightsSource[];
    /** Opens the choice of the source with the dialog. */
    copy?: boolean;
    onClose: () => void;
};

/** The rights of a Jabatan, the same in both modes. `place` decides the operations. */
export function RoleRightsDialog({ place, roleId, companyName, sources, copy, onClose }: JabatanProps) {
    const queryClient = useQueryClient();
    const role = useQuery(organizationQueries.role(place, roleId));
    const { rights } = useRights(contextOf(place));
    const refreshKeys = useRefresh();
    const inGroup = place.mode === "group";
    // A Group action names its Company before it runs, so without the name there is none (DS-HR05).
    const mayGrant =
        (!inGroup || companyName !== undefined) && rights !== undefined && can(rights, operationsOf(place).replaceKeys);
    if (!role.data) return <Unread read={role} onClose={onClose} />;
    return (
        <RightsView
            key={roleId}
            read={role.data}
            context={contextOf(place)}
            watch={organizationQueries.watchRole(place, roleId)}
            mayGrant={mayGrant}
            scope={inGroup && companyName ? ORGANIZATION_TEXT.scope(companyName) : undefined}
            peopleText={RIGHTS_TEXT.holdJabatan}
            copy={{
                kind: "jabatan",
                sources,
                open: copy,
                load: (id) => queryClient.query({ ...organizationQueries.role(place, id), staleTime: 0 }),
            }}
            replace={async (body) => {
                const saved = await structureCalls(place).replaceKeys(roleId, body);
                // The dialog closes, so the panel and the next opening take the answer of the save (FD10).
                queryClient.setQueryData(organizationQueries.role(place, roleId).queryKey, saved);
                return saved;
            }}
            refresh={() => refreshKeys(...structureKeys(place.companyId))}
            onClose={onClose}
        />
    );
}

/** The rights and the holders of a Group role. The other Group roles are the sources of a copy. */
export function GroupRoleRightsDialog({ roleId, onClose }: { roleId: string; onClose: () => void }) {
    const queryClient = useQueryClient();
    const role = useQuery(organizationQueries.groupRole(roleId));
    const roles = useQuery(organizationQueries.groupRoles());
    const { rights } = useRights(group);
    const refreshKeys = useRefresh();
    const context = { kind: "group" } as const;
    if (!role.data) return <Unread read={role} onClose={onClose} />;
    return (
        <RightsView
            key={roleId}
            read={role.data}
            context={context}
            watch={organizationQueries.watchGroupRole(roleId)}
            mayGrant={rights !== undefined && can(rights, "PUT /hr/group/roles/{id}/keys")}
            scope={GROUP_ROLE_TEXT.hint}
            peopleText={RIGHTS_TEXT.holdGroupRole}
            holders
            copy={{
                kind: "groupRole",
                sources: (roles.data ?? []).filter(({ id }) => id !== roleId).map(({ id, name }) => ({ id, name })),
                load: (id) => queryClient.query({ ...organizationQueries.groupRole(id), staleTime: 0 }),
            }}
            replace={async (body) => {
                const saved = await replaceGroupRoleKeysFn({ data: { context, id: roleId, body } });
                queryClient.setQueryData(organizationQueries.groupRole(roleId).queryKey, saved);
                return saved;
            }}
            refresh={() => refreshKeys(GROUP_ROLES)}
            onClose={onClose}
        />
    );
}

type ShellProps = { title: string; description?: string; onClose: () => void; children: ReactNode };

/** The dialog without a form: a read that is not there yet, and the rights as text. */
function TextDialog({ title, description, onClose, children }: ShellProps) {
    return (
        <LargeDialog
            title={title}
            icon={ShieldCheck}
            description={description}
            busy={false}
            onClose={onClose}
            onSubmit={(event) => event.preventDefault()}
            footer={
                <Button variant="outline" className="self-end" onClick={onClose}>
                    <X aria-hidden />
                    Tutup
                </Button>
            }
        >
            {children}
        </LargeDialog>
    );
}

function Unread({
    read,
    onClose,
}: {
    read: Parameters<typeof DataStates<RoleRights>>[0]["read"];
    onClose: () => void;
}) {
    if (!read.error) return null;
    return (
        <TextDialog title={RIGHTS_TEXT.open} onClose={onClose}>
            <DataStates read={read}>{() => null}</DataStates>
        </TextDialog>
    );
}

type ViewProps = {
    read: RoleRights;
    context: ActiveContext;
    watch: RoleQuery;
    mayGrant: boolean;
    scope: string | undefined;
    peopleText: (people: number) => string;
    /** Whether the dialog lists the holders. The panel of a Jabatan lists them beside it. */
    holders?: boolean;
    copy: Copy;
    replace: (body: ReplaceKeysBody) => Promise<RoleRights>;
    refresh: () => void;
    onClose: () => void;
};

function RightsView({ read, watch, ...props }: ViewProps) {
    const { context, mayGrant, scope, peopleText, holders, copy, replace, refresh, onClose } = props;
    const { rights } = useRights(context);
    const readPerson = context.kind === "group" ? "GET /hr/group/accounts/{id}" : "GET /hr/accounts/{id}";
    const [base, setBase] = useState(read);
    const queryClient = useQueryClient();
    // Nobody changes the own role or the system role (BR8, AB5). The API refuses both too.
    const fixed = base.is_own || base.is_system;
    const editing = mayGrant && !fixed;
    // The dialog read it just now, so the watch starts with that answer.
    const watched = useQuery({ ...watch, enabled: editing, initialData: read });
    // An assignment changes the people, not the version: with one version, the watch of the open form is the newer read.
    const latest = editing && watched.data.version >= read.version ? watched.data : read;
    const newer = latest.version > base.version ? latest : undefined;
    const reread = async () => {
        // An answer that is on its way can be older than the click.
        await queryClient.cancelQueries({ queryKey: watch.queryKey });
        // `always`: without a network the read fails and does not wait for one.
        return queryClient.query({ ...watch, staleTime: 0, networkMode: "always" });
    };
    // Only a form can hold a draft. A text takes the newest record by itself (FD11).
    if (newer && !editing) setBase(newer);

    const people = latest.people_count;
    const extra = holders && (
        <section className="flex shrink-0 flex-col gap-2 rounded-md border border-border p-3">
            <h3 className="text-sm font-bold">{RIGHTS_TEXT.holders}</h3>
            <HolderList
                holders={latest.holders}
                count={people}
                people={rights && can(rights, readPerson) ? context : undefined}
            />
        </section>
    );
    if (editing)
        return (
            <RightsEditor
                base={base}
                newer={newer}
                people={people}
                scope={scope}
                copy={copy}
                extra={extra}
                onBase={setBase}
                reread={reread}
                replace={replace}
                refresh={refresh}
                onClose={onClose}
            />
        );
    return (
        <TextDialog
            title={RIGHTS_TEXT.title(base.name)}
            description={[scope, people > 0 && peopleText(people)].filter(Boolean).join(" ") || undefined}
            onClose={onClose}
        >
            {base.is_system && <Alert tone="info">{ERROR_TEXT.system_role}</Alert>}
            {base.is_own && !base.is_system && <Alert tone="info">{RIGHTS_TEXT.own}</Alert>}
            <RightsText modules={base.modules} keys={base.keys} />
            {extra}
        </TextDialog>
    );
}
