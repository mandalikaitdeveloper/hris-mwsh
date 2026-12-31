import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@hris/ui/table";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, ListOrdered, LoaderCircle, Pencil, Plus, Save, Trash2, X } from "lucide-react";
import { type MouseEvent, Suspense, useState } from "react";
import { flushSync } from "react-dom";
import { toast } from "@hris/ui/toaster";
import { useRights } from "#/components/layout/use-rights";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { useRefresh } from "#/features/session/use-refresh";
import { POSITION_IN_USE, POSITION_TEXT } from "../organization.labels";
import { EVERY_STRUCTURE, organizationQueries } from "../organization.queries";
import type { Position } from "../organization.server";
import { addPositionFn, orderPositionsFn, removePositionFn, renamePositionFn } from "../positions.functions";
import { saveErrorText } from "../save-error";
import { DataStates, EmptyState } from "./data-states";
import { ChangedAlert } from "./changed-alert";
import { DeleteDialog, NameSheet } from "./lazy-overlays";
import { PageHeader } from "./page-header";
import { type RowAction, RowMenu } from "./row-menu";
import { useDeletedFocus } from "./use-deleted-focus";

type Panel = { kind: "add" } | { kind: "rename"; position: Position } | { kind: "remove"; position: Position };
/** `base` is the list that the person began to move. Its versions go with the save (FD11). */
type Draft = { base: Position[]; rows: Position[] };

const context = { kind: "group" } as const;
const sameOrder = (a: Position[], b: Position[]) => a.every(({ id }, index) => id === b[index]?.id);
const sameRecords = (a: Position[], b: Position[]) =>
    a.length === b.length && sameOrder(a, b) && a.every(({ version }, index) => version === b[index]?.version);

/** One ranked list for the whole Group (BR3). */
export function PositionsPage() {
    const [panel, setPanel] = useState<Panel>();
    const [draft, setDraft] = useState<Draft>();
    const { rights } = useRights(group);
    const queryClient = useQueryClient();
    const refreshKeys = useRefresh();
    const refresh = () => refreshKeys(EVERY_STRUCTURE);
    const positions = useQuery(organizationQueries.positions());
    const watched = useQuery({
        ...organizationQueries.watchPositions(),
        enabled: draft !== undefined || panel?.kind === "rename",
    });
    const unsaved = useUnsaved(draft !== undefined);
    const { titleRef, onDeleted } = useDeletedFocus(new Set(positions.data?.map(({ id }) => id)));

    const mayWrite = rights !== undefined && can(rights, "POST /hr/group/positions");
    const mayOrder = rights !== undefined && can(rights, "PUT /hr/group/positions/order");
    const mayRemove = rights !== undefined && can(rights, "DELETE /hr/group/positions/{id}");
    const save = useMutation({
        mutationFn: ({ rows }: Draft) =>
            orderPositionsFn({
                data: { context, body: { positions: rows.map(({ id, version }) => ({ id, version })) } },
            }),
        onSuccess: (saved) => {
            toast.success(POSITION_TEXT.ordered);
            // The answer first, so the old order does not show again while the list reads.
            queryClient.setQueryData(organizationQueries.positions().queryKey, saved);
            setDraft(undefined);
        },
        onSettled: refresh,
    });
    const drop = () => {
        setDraft(undefined);
        save.reset();
    };
    const latest = [watched.data, positions.data].filter((rows) => rows !== undefined);
    const changed = draft !== undefined && latest.some((rows) => !sameRecords(draft.base, rows));

    /** A button at the end of the list turns off, so the focus goes to its neighbor (DS-A07). */
    const move = (rows: Position[], index: number, step: -1 | 1) => (event: MouseEvent<HTMLButtonElement>) => {
        const button = event.currentTarget;
        const neighbor = step === -1 ? button.nextElementSibling : button.previousElementSibling;
        const next = [...rows];
        next.splice(index + step, 0, ...next.splice(index, 1));
        const base = draft?.base ?? rows;
        flushSync(() => setDraft(sameOrder(next, base) ? undefined : { base, rows: next }));
        if (button.disabled && neighbor instanceof HTMLElement) neighbor.focus();
    };
    const actionsOf = (position: Position): RowAction[] =>
        draft
            ? []
            : [
                  ...(mayWrite
                      ? [{ label: "Ubah", icon: Pencil, run: () => setPanel({ kind: "rename", position }) }]
                      : []),
                  ...(mayRemove
                      ? [
                            {
                                label: "Hapus",
                                icon: Trash2,
                                run: () => setPanel({ kind: "remove", position }),
                                destructive: true,
                            },
                        ]
                      : []),
              ];
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader title={POSITION_TEXT.title} hint={POSITION_TEXT.hint} titleRef={titleRef}>
                {draft && (
                    <>
                        <Button variant="outline" disabled={save.isPending} onClick={() => unsaved.askFirst(drop)}>
                            <X aria-hidden />
                            Batal
                        </Button>
                        <Button variant="success" disabled={save.isPending} onClick={() => save.mutate(draft)}>
                            {save.isPending ? (
                                <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                            ) : (
                                <Save aria-hidden />
                            )}
                            Simpan Urutan
                        </Button>
                    </>
                )}
                {!draft && positions.data && mayWrite && (
                    <Button onClick={() => setPanel({ kind: "add" })}>
                        <Plus aria-hidden />
                        Tambah Posisi
                    </Button>
                )}
            </PageHeader>
            {changed && <ChangedAlert onReload={() => unsaved.askFirst(drop)} />}
            {draft && save.error && <Alert>{saveErrorText(save.error, POSITION_TEXT)}</Alert>}
            <DataStates read={positions}>
                {(data) => {
                    const rows = draft?.rows ?? data;
                    if (rows.length === 0)
                        return (
                            <EmptyState
                                icon={ListOrdered}
                                title={POSITION_TEXT.empty}
                                hint={mayWrite ? POSITION_TEXT.emptyHint : undefined}
                            />
                        );
                    return (
                        <Table label={POSITION_TEXT.title}>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="w-24 text-right">Urutan</TableHead>
                                    <TableHead>Posisi</TableHead>
                                    {(mayOrder || mayRemove) && <TableHead>Aksi</TableHead>}
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((position, index) => (
                                    <TableRow key={position.id}>
                                        <TableCell className="text-right font-mono tabular-nums">{index + 1}</TableCell>
                                        <TableCell className="text-sm font-bold wrap-anywhere">
                                            {position.name}
                                        </TableCell>
                                        {(mayOrder || mayRemove) && (
                                            <TableCell>
                                                <div className="flex flex-wrap items-center gap-1">
                                                    {mayOrder && (
                                                        <span className="flex gap-1">
                                                            <Button
                                                                variant="outline"
                                                                size="sm"
                                                                aria-label={`Naik: ${position.name}`}
                                                                disabled={index === 0 || save.isPending}
                                                                onClick={move(rows, index, -1)}
                                                            >
                                                                <ArrowUp aria-hidden />
                                                                Naik
                                                            </Button>
                                                            <Button
                                                                variant="outline"
                                                                size="sm"
                                                                aria-label={`Turun: ${position.name}`}
                                                                disabled={index === rows.length - 1 || save.isPending}
                                                                onClick={move(rows, index, 1)}
                                                            >
                                                                <ArrowDown aria-hidden />
                                                                Turun
                                                            </Button>
                                                        </span>
                                                    )}
                                                    <RowMenu name={position.name} actions={actionsOf(position)} />
                                                </div>
                                            </TableCell>
                                        )}
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    );
                }}
            </DataStates>
            <Suspense>
                {(panel?.kind === "add" || panel?.kind === "rename") && (
                    <NameSheet
                        title={panel.kind === "add" ? "Tambah Posisi" : "Ubah Posisi"}
                        icon={ListOrdered}
                        scope={POSITION_TEXT.scope}
                        record={panel.kind === "rename" ? panel.position : undefined}
                        latest={
                            panel.kind === "rename"
                                ? watched.data?.find(({ id }) => id === panel.position.id)
                                : undefined
                        }
                        add={(body) => addPositionFn({ data: { context, body } })}
                        rename={(id, body) => renamePositionFn({ data: { context, id, body } })}
                        texts={POSITION_TEXT}
                        refresh={refresh}
                        onClose={() => setPanel(undefined)}
                    />
                )}
                {panel?.kind === "remove" && (
                    <DeleteDialog
                        title={POSITION_TEXT.remove(panel.position.name)}
                        scope={POSITION_TEXT.scope}
                        remove={() => removePositionFn({ data: { context, id: panel.position.id } })}
                        texts={{ ...POSITION_TEXT, errors: POSITION_IN_USE }}
                        refresh={refresh}
                        onClose={() => setPanel(undefined)}
                        onDeleted={() => onDeleted(panel.position.id)}
                    />
                )}
            </Suspense>
            {unsaved.dialog}
        </div>
    );
}
