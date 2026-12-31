import { Alert } from "@hris/ui/alert";
import { Skeleton } from "@hris/ui/skeleton";
import { type ActiveContext, group } from "@hris/web-core/active-context";
import { ERROR_TEXT, type FeatureErrors } from "@hris/web-core/messages";
import { can } from "@hris/web-core/rights";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { type ReactNode, useState } from "react";
import { RouteError } from "#/components/layout/route-states";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { removeGroupRoleFn, replaceGroupRoleKeysFn } from "../group-roles.functions";
import { ORGANIZATION_TEXT, roleInUse } from "../organization.labels";
import { contextOf, operationsOf, type Place, structureCalls, structureLink } from "../organization.mode";
import { GROUP_ROLES, organizationQueries, structureKeys } from "../organization.queries";
import type { RoleRights } from "../organization.server";
import { GROUP_ROLE_TEXT, groupRoleInUse, RIGHTS_TEXT } from "../rights.labels";
import type { ReplaceKeysBody } from "../rights.schema";
import { DeleteDialog } from "./delete-dialog";
import { RightsEditor } from "./rights-editor";
import { RightsFrame } from "./rights-frame";
import { RightsText } from "./rights-table";

type RoleQuery = ReturnType<typeof organizationQueries.role> | ReturnType<typeof organizationQueries.groupRole>;
type Shared = {
    context: ActiveContext;
    watch: RoleQuery;
    mayGrant: boolean;
    mayRemove: boolean;
    back: ReactNode;
    scope?: string;
    peopleText: (people: number) => string;
    replace: (body: ReplaceKeysBody) => Promise<RoleRights>;
    refresh: () => void;
    removal: {
        title: (name: string) => string;
        effect?: string;
        /** The Company that a Group action changes (DS-HR05). A Group role has none. */
        scope?: string;
        run: () => Promise<unknown>;
        texts: { removed: string; uncertain: string };
        inUse: (people: number) => FeatureErrors;
        /** Opens the list that the role stood in. */
        leave: () => void;
    };
};

const Back = () => (
    <>
        <ArrowLeft aria-hidden />
        Kembali
    </>
);

/** The rights and the holders of a Jabatan, the same in both modes. `place` decides the operations. */
export function RoleRightsPage({ place, roleId, companyName }: { place: Place; roleId: string; companyName?: string }) {
    const role = useQuery(organizationQueries.role(place, roleId));
    const { rights } = useRights(contextOf(place));
    const refreshKeys = useRefresh();
    const navigate = useNavigate();
    const operations = operationsOf(place);
    const calls = structureCalls(place);
    const scope = place.mode === "group" && companyName ? ORGANIZATION_TEXT.scope(companyName) : undefined;
    return (
        <RoleStates role={role}>
            {(read) => (
                <RightsView
                    key={roleId}
                    read={read}
                    context={contextOf(place)}
                    watch={organizationQueries.watchRole(place, roleId)}
                    mayGrant={rights !== undefined && can(rights, operations.replaceKeys)}
                    mayRemove={rights !== undefined && can(rights, operations.removeRole)}
                    back={
                        <Link {...structureLink(place)}>
                            <Back />
                        </Link>
                    }
                    scope={scope}
                    peopleText={RIGHTS_TEXT.holdJabatan}
                    replace={(body) => calls.replaceKeys(roleId, body)}
                    refresh={() => refreshKeys(...structureKeys(place.companyId))}
                    removal={{
                        title: ORGANIZATION_TEXT.removeRole,
                        effect: ORGANIZATION_TEXT.removeRoleEffect,
                        scope,
                        run: () => calls.removeRole(roleId),
                        texts: { removed: ORGANIZATION_TEXT.roleRemoved, uncertain: ORGANIZATION_TEXT.uncertain },
                        inUse: roleInUse,
                        leave: () => void navigate(structureLink(place)),
                    }}
                />
            )}
        </RoleStates>
    );
}

export function GroupRoleRightsPage({ roleId }: { roleId: string }) {
    const role = useQuery(organizationQueries.groupRole(roleId));
    const { rights } = useRights(group);
    const refreshKeys = useRefresh();
    const navigate = useNavigate();
    const context = { kind: "group" } as const;
    return (
        <RoleStates role={role}>
            {(read) => (
                <RightsView
                    key={roleId}
                    read={read}
                    context={context}
                    watch={organizationQueries.watchGroupRole(roleId)}
                    mayGrant={rights !== undefined && can(rights, "PUT /hr/group/roles/{id}/keys")}
                    mayRemove={rights !== undefined && can(rights, "DELETE /hr/group/roles/{id}")}
                    back={
                        <Link to="/group/roles">
                            <Back />
                        </Link>
                    }
                    scope={GROUP_ROLE_TEXT.hint}
                    peopleText={RIGHTS_TEXT.holdGroupRole}
                    replace={(body) => replaceGroupRoleKeysFn({ data: { context, id: roleId, body } })}
                    refresh={() => refreshKeys(GROUP_ROLES)}
                    removal={{
                        title: GROUP_ROLE_TEXT.remove,
                        run: () => removeGroupRoleFn({ data: { context, id: roleId } }),
                        texts: GROUP_ROLE_TEXT,
                        inUse: groupRoleInUse,
                        leave: () => void navigate({ to: "/group/roles" }),
                    }}
                />
            )}
        </RoleStates>
    );
}

type StatesProps = {
    role: { data: RoleRights | undefined; error: unknown };
    children: (role: RoleRights) => ReactNode;
};

function RoleStates({ role: { data, error }, children }: StatesProps) {
    if (data) return children(data);
    return error ? <RouteError error={error} /> : <RightsSkeleton />;
}

function RightsView({ read, watch, ...props }: Shared & { read: RoleRights }) {
    const { context, mayGrant, mayRemove, back, scope, peopleText, replace, refresh, removal } = props;
    const { rights } = useRights(context);
    const readPerson = context.kind === "group" ? "GET /hr/group/accounts/{id}" : "GET /hr/accounts/{id}";
    const [base, setBase] = useState(read);
    const [removing, setRemoving] = useState(false);
    const queryClient = useQueryClient();
    // Nobody changes the own role or the system role (BR8, AB5). The API refuses both too.
    const fixed = base.is_own || base.is_system;
    const editing = mayGrant && !fixed;
    // The page read it just now, so the watch starts with that answer.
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

    const frame = (content: ReactNode, leave: (run: () => void) => void = (run) => run()) => (
        <RightsFrame
            role={{ ...base, people_count: latest.people_count, holders: latest.holders }}
            back={back}
            scope={scope}
            peopleText={peopleText}
            people={rights && can(rights, readPerson) ? context : undefined}
            onRemove={mayRemove && !fixed ? () => leave(() => setRemoving(true)) : undefined}
        >
            {content}
        </RightsFrame>
    );
    return (
        <>
            {editing ? (
                <RightsEditor
                    base={base}
                    newer={newer}
                    people={latest.people_count}
                    scope={scope}
                    onBase={setBase}
                    reread={reread}
                    replace={replace}
                    refresh={refresh}
                    frame={frame}
                />
            ) : (
                frame(
                    <>
                        {base.is_system && <Alert tone="info">{ERROR_TEXT.system_role}</Alert>}
                        {base.is_own && !base.is_system && <Alert tone="info">{RIGHTS_TEXT.own}</Alert>}
                        <RightsText modules={base.modules} keys={base.keys} />
                    </>,
                )
            )}
            {removing && (
                <DeleteDialog
                    title={removal.title(base.name)}
                    effect={removal.effect}
                    scope={removal.scope}
                    remove={removal.run}
                    texts={{ ...removal.texts, errors: removal.inUse(latest.people_count) }}
                    refresh={refresh}
                    onClose={() => setRemoving(false)}
                    onDeleted={removal.leave}
                />
            )}
        </>
    );
}

/** The shape of the page while its record loads (DS-M04). */
export function RightsSkeleton() {
    return (
        <div className="flex w-full flex-col gap-5">
            <Skeleton className="h-10 w-72 max-w-full" />
            <Skeleton className="h-96" />
        </div>
    );
}
