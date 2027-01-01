import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@hris/ui/table";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Pencil, Plus, ShieldCheck, Trash2 } from "lucide-react";
import { Suspense, useState } from "react";
import { ListCard } from "#/components/layout/list-card";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { addGroupRoleFn, removeGroupRoleFn, renameGroupRoleFn } from "../group-roles.functions";
import type { GroupRole } from "../group-roles.server";
import { count } from "../organization.labels";
import { GROUP_ROLES, organizationQueries } from "../organization.queries";
import type { RoleSearch } from "../organization.schema";
import { GROUP_ROLE_TEXT, groupRoleInUse } from "../rights.labels";
import { DataStates, EmptyState } from "./data-states";
import { DeleteDialog, GroupRoleRightsDialog, NameSheet } from "./lazy-overlays";
import { PageHeader } from "./page-header";
import { type RowAction, RowMenu } from "./row-menu";
import { useDeletedFocus } from "./use-deleted-focus";

type Panel = { kind: "add" } | { kind: "rename"; role: GroupRole } | { kind: "remove"; role: GroupRole };
const context = { kind: "group" } as const;

type Props = {
    /** The role whose rights are open, from the address (L10). */
    search: RoleSearch;
    onSearch: (next: RoleSearch, replace?: boolean) => void;
};

/** The roles of the setup work. They hold Group rights only (BR11). */
export function GroupRolesPage({ search, onSearch }: Props) {
    const [panel, setPanel] = useState<Panel>();
    const { rights } = useRights(group);
    const refreshKeys = useRefresh();
    const refresh = () => refreshKeys(GROUP_ROLES);
    const roles = useQuery(organizationQueries.groupRoles());
    const watched = useQuery({ ...organizationQueries.watchGroupRoles(), enabled: panel?.kind === "rename" });
    const { titleRef, onDeleted } = useDeletedFocus(new Set(roles.data?.map(({ id }) => id)));
    const mayAdd = rights !== undefined && can(rights, "POST /hr/group/roles");
    const mayRename = rights !== undefined && can(rights, "PATCH /hr/group/roles/{id}");
    const mayRemove = rights !== undefined && can(rights, "DELETE /hr/group/roles/{id}");

    /** The system role has no action (AB5). */
    const actionsOf = (role: GroupRole): RowAction[] =>
        role.is_system
            ? []
            : [
                  ...(mayRename
                      ? [{ label: "Ubah Nama", icon: Pencil, run: () => setPanel({ kind: "rename", role }) }]
                      : []),
                  ...(mayRemove
                      ? [
                            {
                                label: "Hapus",
                                icon: Trash2,
                                run: () => setPanel({ kind: "remove", role }),
                                destructive: true,
                            },
                        ]
                      : []),
              ];
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader title={GROUP_ROLE_TEXT.title} hint={GROUP_ROLE_TEXT.hint} titleRef={titleRef}>
                {roles.data && mayAdd && (
                    <Button onClick={() => setPanel({ kind: "add" })}>
                        <Plus aria-hidden />
                        Tambah Role Grup
                    </Button>
                )}
            </PageHeader>
            <ListCard>
                <DataStates read={roles}>
                    {(data) => (
                        <>
                            {data.length > 0 && (
                                <Table label={GROUP_ROLE_TEXT.title}>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Nama</TableHead>
                                            <TableHead className="text-right">Orang</TableHead>
                                            <TableHead>Hak Akses</TableHead>
                                            {(mayRename || mayRemove) && <TableHead>Aksi</TableHead>}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {data.map((role) => (
                                            <TableRow key={role.id}>
                                                <TableCell>
                                                    <Link
                                                        to="/group/roles"
                                                        search={{ role: role.id }}
                                                        className={cn(
                                                            "inline-flex min-h-6 items-center rounded-md border border-transparent text-sm font-bold wrap-anywhere underline-offset-4 hover:underline",
                                                            focusRing,
                                                        )}
                                                    >
                                                        {role.name}
                                                    </Link>
                                                </TableCell>
                                                <TableCell className="text-right font-mono tabular-nums">
                                                    {role.people_count}
                                                </TableCell>
                                                <TableCell>
                                                    {role.is_system
                                                        ? GROUP_ROLE_TEXT.everyRight
                                                        : count.modules(role.module_count)}
                                                </TableCell>
                                                {(mayRename || mayRemove) && (
                                                    <TableCell>
                                                        <RowMenu name={role.name} actions={actionsOf(role)} />
                                                    </TableCell>
                                                )}
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                            {data.every(({ is_system }) => is_system) && (
                                <EmptyState
                                    icon={ShieldCheck}
                                    title={GROUP_ROLE_TEXT.empty}
                                    hint={mayAdd ? GROUP_ROLE_TEXT.emptyHint : undefined}
                                />
                            )}
                        </>
                    )}
                </DataStates>
            </ListCard>
            <Suspense>
                {/* An id that the list does not hold opens nothing. */}
                {roles.data?.some(({ id }) => id === search.role) && search.role && (
                    <GroupRoleRightsDialog key={search.role} roleId={search.role} onClose={() => onSearch({}, true)} />
                )}
            </Suspense>
            <Suspense>
                {(panel?.kind === "add" || panel?.kind === "rename") && (
                    <NameSheet
                        title={panel.kind === "add" ? "Tambah Role Grup" : "Ubah Nama Role Grup"}
                        icon={ShieldCheck}
                        scope={GROUP_ROLE_TEXT.hint}
                        record={panel.kind === "rename" ? panel.role : undefined}
                        latest={
                            panel.kind === "rename" ? watched.data?.find(({ id }) => id === panel.role.id) : undefined
                        }
                        add={(body) => addGroupRoleFn({ data: { context, body } })}
                        rename={(id, body) => renameGroupRoleFn({ data: { context, id, body } })}
                        texts={GROUP_ROLE_TEXT}
                        refresh={refresh}
                        onClose={() => setPanel(undefined)}
                    />
                )}
                {panel?.kind === "remove" && (
                    <DeleteDialog
                        title={GROUP_ROLE_TEXT.remove(panel.role.name)}
                        remove={() => removeGroupRoleFn({ data: { context, id: panel.role.id } })}
                        texts={{ ...GROUP_ROLE_TEXT, errors: groupRoleInUse(panel.role.people_count) }}
                        refresh={refresh}
                        onClose={() => setPanel(undefined)}
                        onDeleted={() => onDeleted(panel.role.id)}
                    />
                )}
            </Suspense>
        </div>
    );
}
