import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Pencil, Plus, ShieldCheck, Trash2 } from "lucide-react";
import { Suspense, useState } from "react";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { useRefresh } from "#/features/session/use-refresh";
import { CHART_TEXT } from "../chart.labels";
import { addGroupRoleFn, removeGroupRoleFn, renameGroupRoleFn } from "../group-roles.functions";
import type { GroupRole } from "../group-roles.server";
import { count } from "../organization.labels";
import { GROUP_ROLES, organizationQueries } from "../organization.queries";
import { GROUP_ROLE_TEXT, groupRoleHeld, groupRoleInUse } from "../rights.labels";
import { DataStates, EmptyState } from "./data-states";
import { DeleteDialog, NameSheet } from "./lazy-overlays";
import { PanelSheet } from "./panel-sheet";
import { type RowAction, RowMenu } from "./row-menu";
import { useDeletedFocus } from "./use-deleted-focus";

type Action = { kind: "add" } | { kind: "rename"; role: GroupRole } | { kind: "remove"; role: GroupRole };
const context = { kind: "group" } as const;

type Props = {
    /** The number of Companies. Undefined when it is not known. */
    companies: number | undefined;
    /** Opens the rights dialog of a role. */
    onRole: (id: string) => void;
    onClose: () => void;
};

/** The panel of the Group: the roles of the setup work. They hold Group rights only (BR11). */
export function GroupPanel({ companies, onRole, onClose }: Props) {
    const [action, setAction] = useState<Action>();
    const { group_name } = useSession();
    const { rights } = useRights(group);
    const refreshKeys = useRefresh();
    const refresh = () => refreshKeys(GROUP_ROLES);
    const roles = useQuery(organizationQueries.groupRoles());
    const watched = useQuery({ ...organizationQueries.watchGroupRoles(), enabled: action?.kind === "rename" });
    const { titleRef, onDeleted } = useDeletedFocus(new Set(roles.data?.map(({ id }) => id)));
    const mayAdd = rights !== undefined && can(rights, "POST /hr/group/roles");
    const mayRename = rights !== undefined && can(rights, "PATCH /hr/group/roles/{id}");
    const mayRemove = rights !== undefined && can(rights, "DELETE /hr/group/roles/{id}");
    const description = [
        companies !== undefined && CHART_TEXT.companies(companies),
        roles.data && CHART_TEXT.groupRoles(roles.data.length),
    ]
        .filter(Boolean)
        .join(", ");
    const reasonOf = ({ id }: GroupRole) => `group-role-held-${id}`;

    /** The system role has no action (AB5). */
    const actionsOf = (role: GroupRole): RowAction[] =>
        role.is_system
            ? []
            : [
                  ...(mayRename
                      ? [{ label: "Ubah Nama", icon: Pencil, run: () => setAction({ kind: "rename", role }) }]
                      : []),
                  ...(mayRemove
                      ? [
                            {
                                label: "Hapus",
                                icon: Trash2,
                                run: () => setAction({ kind: "remove", role }),
                                destructive: true,
                                blockedBy: role.people_count > 0 ? reasonOf(role) : undefined,
                            },
                        ]
                      : []),
              ];
    return (
        <PanelSheet
            title={group_name ?? SHELL_TEXT.group}
            description={description || undefined}
            onClose={onClose}
        >
            <section className="flex flex-col gap-2">
                <h3 ref={titleRef} tabIndex={-1} className={cn("text-sm font-bold", focusRing)}>
                    {GROUP_ROLE_TEXT.title}
                </h3>
                <p className="text-help text-muted-foreground">{GROUP_ROLE_TEXT.hint}</p>
                <DataStates read={roles}>
                    {(data) => (
                        <>
                            <ul aria-label={GROUP_ROLE_TEXT.title} className="flex flex-col divide-y divide-border">
                                {data.map((role) => (
                                    <li key={role.id} className="flex flex-col py-1">
                                        <div className="flex items-center justify-between gap-2">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                className="min-w-0 flex-1 justify-start text-left font-bold wrap-anywhere"
                                                onClick={() => onRole(role.id)}
                                            >
                                                {role.name}
                                            </Button>
                                            <span className="text-help tabular-nums">
                                                {count.people(role.people_count)}
                                            </span>
                                            <span className="text-help text-muted-foreground">
                                                {role.is_system
                                                    ? GROUP_ROLE_TEXT.everyRight
                                                    : count.modules(role.module_count)}
                                            </span>
                                            <RowMenu name={role.name} actions={actionsOf(role)} />
                                        </div>
                                        {mayRemove && !role.is_system && role.people_count > 0 && (
                                            <p id={reasonOf(role)} className="text-help text-muted-foreground">
                                                {groupRoleHeld(role.people_count)}
                                            </p>
                                        )}
                                    </li>
                                ))}
                            </ul>
                            {data.every(({ is_system }) => is_system) && (
                                <EmptyState
                                    icon={ShieldCheck}
                                    title={GROUP_ROLE_TEXT.empty}
                                    hint={mayAdd ? GROUP_ROLE_TEXT.emptyHint : undefined}
                                />
                            )}
                            {mayAdd && (
                                <Button className="self-start" onClick={() => setAction({ kind: "add" })}>
                                    <Plus aria-hidden />
                                    Tambah Role Grup
                                </Button>
                            )}
                        </>
                    )}
                </DataStates>
            </section>
            <Suspense>
                {(action?.kind === "add" || action?.kind === "rename") && (
                    <NameSheet
                        title={action.kind === "add" ? "Tambah Role Grup" : "Ubah Nama Role Grup"}
                        icon={ShieldCheck}
                        scope={GROUP_ROLE_TEXT.hint}
                        record={action.kind === "rename" ? action.role : undefined}
                        latest={
                            action.kind === "rename"
                                ? watched.data?.find(({ id }) => id === action.role.id)
                                : undefined
                        }
                        add={(body) => addGroupRoleFn({ data: { context, body } })}
                        rename={(id, body) => renameGroupRoleFn({ data: { context, id, body } })}
                        texts={GROUP_ROLE_TEXT}
                        refresh={refresh}
                        onClose={() => setAction(undefined)}
                    />
                )}
                {action?.kind === "remove" && (
                    <DeleteDialog
                        title={GROUP_ROLE_TEXT.remove(action.role.name)}
                        remove={() => removeGroupRoleFn({ data: { context, id: action.role.id } })}
                        // The refused delete reads the list again, so the number of holders is the one of now.
                        texts={{
                            ...GROUP_ROLE_TEXT,
                            errors: groupRoleInUse(
                                roles.data?.find(({ id }) => id === action.role.id)?.people_count ?? 0,
                            ),
                        }}
                        refresh={refresh}
                        onClose={() => setAction(undefined)}
                        onDeleted={() => onDeleted(action.role.id)}
                    />
                )}
            </Suspense>
        </PanelSheet>
    );
}
