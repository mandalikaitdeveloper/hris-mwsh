import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { FolderTree, IdCard, Search, SearchX } from "lucide-react";
import { type ReactNode, Suspense, useState } from "react";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { DIVISION_IN_USE, ORGANIZATION_TEXT, roleInUse } from "../organization.labels";
import { contextOf, operationsOf, type Place, structureCalls } from "../organization.mode";
import { organizationQueries, structureKeys } from "../organization.queries";
import type { CompanyRole, Division, Structure } from "../organization.server";
import { buildTree, filterTree } from "../organization.tree";
import { DataStates, EmptyState } from "./data-states";
import { DeleteDialog, DivisionSheet, RoleSheet } from "./lazy-overlays";
import { PageHeader } from "./page-header";
import { StructureTree } from "./structure-tree";
import { useDeletedFocus } from "./use-deleted-focus";

type Props = {
    place: Place;
    companyName: string | undefined;
    /** The choice of the Company, and the way to the copy: Group mode only. */
    choice?: ReactNode;
    copy?: ReactNode;
};
type Panel =
    | { kind: "division"; division?: Division; parentId?: string; moving?: boolean }
    | { kind: "role"; divisionId?: string }
    | { kind: "remove-division"; division: Division }
    | { kind: "remove-role"; role: CompanyRole; name: string };

/** The structure of one Company, the same in both modes. `place` decides the operations. */
export function StructurePage({ place, companyName, choice, copy }: Props) {
    const [panel, setPanel] = useState<Panel>();
    const [text, setText] = useState("");
    const { rights } = useRights(contextOf(place));
    const structure = useQuery(organizationQueries.structure(place));
    const { titleRef, onDeleted } = useDeletedFocus(idsOf(structure.data));
    const operations = operationsOf(place);
    const inGroup = place.mode === "group";
    // A Group action names its Company before it runs, so without the name there is none (DS-HR05).
    const named = !inGroup || companyName !== undefined;
    const may = (name: keyof typeof operations) => named && rights !== undefined && can(rights, operations[name]);

    const actions = {
        onAddRole: may("addRole") ? (divisionId: string) => setPanel({ kind: "role", divisionId }) : undefined,
        onAddDivision: may("addDivision") ? (parentId: string) => setPanel({ kind: "division", parentId }) : undefined,
        onChange: may("changeDivision")
            ? (division: Division, moving: boolean) => setPanel({ kind: "division", division, moving })
            : undefined,
        onRemoveDivision: may("removeDivision")
            ? (division: Division) => setPanel({ kind: "remove-division", division })
            : undefined,
        onRemoveRole: may("removeRole")
            ? (role: CompanyRole, name: string) => setPanel({ kind: "remove-role", role, name })
            : undefined,
    };
    const hasDivision = structure.data !== undefined && structure.data.divisions.length > 0;
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader
                title={ORGANIZATION_TEXT.title}
                hint={companyName && ORGANIZATION_TEXT.hint(companyName)}
                titleRef={titleRef}
            >
                {structure.data && copy}
                {hasDivision && may("addRole") && (
                    <Button variant="outline" onClick={() => setPanel({ kind: "role" })}>
                        <IdCard aria-hidden />
                        Tambah Jabatan
                    </Button>
                )}
                {structure.data && may("addDivision") && (
                    <Button onClick={() => setPanel({ kind: "division" })}>
                        <FolderTree aria-hidden />
                        Tambah Divisi
                    </Button>
                )}
            </PageHeader>
            {(choice || hasDivision) && (
                <div className="flex flex-col gap-4 rounded-md border border-border bg-muted/50 p-4 md:flex-row md:items-center">
                    {choice}
                    {hasDivision && (
                        <div className="md:w-72">
                            <FieldBox icon={Search}>
                                <Input
                                    size="field"
                                    aria-label={ORGANIZATION_TEXT.search}
                                    placeholder={ORGANIZATION_TEXT.search}
                                    autoComplete="off"
                                    className={fieldPadding(true)}
                                    value={text}
                                    onChange={(event) => setText(event.target.value)}
                                />
                            </FieldBox>
                        </div>
                    )}
                </div>
            )}
            <DataStates read={structure}>
                {(data) => {
                    const nodes = filterTree(buildTree(data), text);
                    if (nodes.length > 0) return <StructureTree place={place} nodes={nodes} actions={actions} />;
                    if (hasDivision)
                        return (
                            <EmptyState
                                icon={SearchX}
                                title={ORGANIZATION_TEXT.noMatch}
                                hint={ORGANIZATION_TEXT.noMatchHint}
                            />
                        );
                    const hint = inGroup ? ORGANIZATION_TEXT.emptyHintGroup : ORGANIZATION_TEXT.emptyHint;
                    return (
                        <EmptyState
                            icon={FolderTree}
                            title={ORGANIZATION_TEXT.empty}
                            hint={may("addDivision") ? hint : undefined}
                        />
                    );
                }}
            </DataStates>
            <Suspense>
                {panel && structure.data && (
                    <StructurePanel
                        panel={panel}
                        place={place}
                        scope={inGroup && companyName ? ORGANIZATION_TEXT.scope(companyName) : undefined}
                        structure={structure.data}
                        onClose={() => setPanel(undefined)}
                        onDeleted={onDeleted}
                    />
                )}
            </Suspense>
        </div>
    );
}

const idsOf = (data: Structure | undefined) =>
    new Set([...(data?.divisions ?? []), ...(data?.roles ?? [])].map((r) => r.id));

type PanelProps = {
    panel: Panel;
    place: Place;
    scope: string | undefined;
    structure: Structure;
    onClose: () => void;
    onDeleted: (id: string) => void;
};

function StructurePanel({ panel, place, scope, structure, onClose, onDeleted }: PanelProps) {
    const refreshKeys = useRefresh();
    const shared = { scope, onClose, refresh: () => refreshKeys(...structureKeys(place.companyId)) };
    const calls = structureCalls(place);
    const { uncertain } = ORGANIZATION_TEXT;
    switch (panel.kind) {
        case "division":
            return (
                <DivisionSheet
                    {...shared}
                    place={place}
                    divisions={structure.divisions}
                    division={panel.division}
                    parentId={panel.parentId}
                    moving={panel.moving}
                />
            );
        case "role":
            return <RoleSheet {...shared} place={place} structure={structure} divisionId={panel.divisionId} />;
        case "remove-division":
            return (
                <DeleteDialog
                    {...shared}
                    title={ORGANIZATION_TEXT.removeDivision(panel.division.name)}
                    remove={() => calls.removeDivision(panel.division.id)}
                    texts={{ removed: ORGANIZATION_TEXT.divisionRemoved, uncertain, errors: DIVISION_IN_USE }}
                    onDeleted={() => onDeleted(panel.division.id)}
                />
            );
        case "remove-role":
            return (
                <DeleteDialog
                    {...shared}
                    title={ORGANIZATION_TEXT.removeRole(panel.name)}
                    effect={ORGANIZATION_TEXT.removeRoleEffect}
                    remove={() => calls.removeRole(panel.role.id)}
                    texts={{
                        removed: ORGANIZATION_TEXT.roleRemoved,
                        uncertain,
                        errors: roleInUse(panel.role.people_count),
                    }}
                    onDeleted={() => onDeleted(panel.role.id)}
                />
            );
    }
}
