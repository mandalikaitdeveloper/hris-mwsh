import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Suspense, useState } from "react";
import { useRights } from "#/components/layout/use-rights";
import { useRefresh } from "#/features/session/use-refresh";
import { pathOf } from "../organization.chart";
import { DIVISION_IN_USE, ORGANIZATION_TEXT, roleInUse } from "../organization.labels";
import { contextOf, operationsOf, type Place, structureCalls } from "../organization.mode";
import { organizationQueries, structureKeys } from "../organization.queries";
import type { CompanyRole, Division, Structure } from "../organization.server";
import type { PanelSearch } from "../organization.schema";
import { roleName } from "../organization.tree";
import {
    CompanyPanel,
    DeleteDialog,
    DivisionPanel,
    DivisionSheet,
    RolePanel,
    RoleRightsDialog,
    RoleSheet,
} from "./lazy-overlays";

type Action =
    | { kind: "division"; parentId?: string }
    | { kind: "role"; divisionId: string }
    | { kind: "rights"; roleId: string; copy: boolean }
    | { kind: "remove-division"; division: Division }
    | { kind: "remove-role"; role: CompanyRole; name: string };

type Props = {
    place: Place;
    companyName: string | undefined;
    /** The open panel. Without a Division and a Jabatan it is the panel of the Company (Group mode). */
    panel: PanelSearch;
    onOpen: (panel: PanelSearch) => void;
    onClose: () => void;
    onDeleted: (id: string) => void;
};

/** The panel that the address names, and the sheets and dialogs that it opens. */
export function StructureOverlays({ place, companyName, panel, onOpen, onClose, onDeleted }: Props) {
    const [action, setAction] = useState<Action>();
    const { rights } = useRights(contextOf(place));
    const structure = useQuery(organizationQueries.structure(place));
    const refreshKeys = useRefresh();
    const refresh = () => refreshKeys(...structureKeys(place.companyId));
    const inGroup = place.mode === "group";
    const operations = operationsOf(place);
    // A Group action names its Company before it runs, so without the name there is none (DS-HR05).
    const named = !inGroup || companyName !== undefined;
    const may = (name: keyof typeof operations) => named && rights !== undefined && can(rights, operations[name]);
    const scope = inGroup && companyName ? ORGANIZATION_TEXT.scope(companyName) : undefined;
    const data = structure.data;
    const addAtTop = may("addDivision") ? () => setAction({ kind: "division" }) : undefined;

    return (
        <Suspense>
            {!panel.division && !panel.role && inGroup && companyName && (
                <CompanyPanel companyId={place.companyId} name={companyName} onAdd={addAtTop} onClose={onClose} />
            )}
            {data && (
                <Panel
                    place={place}
                    data={data}
                    panel={panel}
                    companyName={companyName}
                    scope={scope}
                    may={may}
                    setAction={setAction}
                    onOpen={onOpen}
                    onClose={onClose}
                    refresh={refresh}
                />
            )}
            {/* Its own boundary: the panel stays while the part of the action loads. */}
            <Suspense>
                {data && action && (
                    <Opened
                        action={action}
                        place={place}
                        data={data}
                        companyName={companyName}
                        scope={scope}
                        refresh={refresh}
                        onClose={() => setAction(undefined)}
                        onAdded={(id) => onOpen({ division: id })}
                        onDeleted={(id) => {
                            onDeleted(id);
                            onClose();
                        }}
                    />
                )}
            </Suspense>
        </Suspense>
    );
}

type PanelProps = {
    place: Place;
    data: Structure;
    panel: PanelSearch;
    companyName: string | undefined;
    scope: string | undefined;
    may: (name: keyof ReturnType<typeof operationsOf>) => boolean;
    setAction: (action: Action) => void;
    onOpen: (panel: PanelSearch) => void;
    onClose: () => void;
    refresh: () => void;
};

/** A panel of an id that the structure does not hold stays closed. */
function Panel(props: PanelProps) {
    const { place, data, panel, companyName, scope, may, setAction, onOpen, onClose, refresh } = props;
    const role = data.roles.find(({ id }) => id === panel.role);
    const division = data.divisions.find(({ id }) => id === (role ? role.division_id : panel.division));
    if (!division) return null;
    const path = [companyName, ...pathOf(data.divisions, division.id)].filter(Boolean).join(" / ");
    if (role) {
        const name = roleName(division.name, role.position_name);
        return (
            <RolePanel
                key={role.id}
                place={place}
                role={role}
                name={name}
                path={path}
                structure={data}
                mayGrant={may("replaceKeys")}
                onRights={(copy) => setAction({ kind: "rights", roleId: role.id, copy })}
                onRemove={may("removeRole") ? () => setAction({ kind: "remove-role", role, name }) : undefined}
                onClose={onClose}
            />
        );
    }
    if (panel.role) return null;
    return (
        <DivisionPanel
            key={division.id}
            place={place}
            description={scope ? `${path}. ${scope}` : path}
            divisions={data.divisions}
            division={division}
            roles={data.roles.filter(({ division_id }) => division_id === division.id)}
            mayChange={may("changeDivision")}
            onRole={(id) => onOpen({ role: id })}
            onAddRole={may("addRole") ? () => setAction({ kind: "role", divisionId: division.id }) : undefined}
            onAddChild={may("addDivision") ? () => setAction({ kind: "division", parentId: division.id }) : undefined}
            onRemove={may("removeDivision") ? () => setAction({ kind: "remove-division", division }) : undefined}
            refresh={refresh}
            onClose={onClose}
        />
    );
}

type OpenedProps = {
    action: Action;
    place: Place;
    data: Structure;
    companyName: string | undefined;
    scope: string | undefined;
    refresh: () => void;
    onClose: () => void;
    onDeleted: (id: string) => void;
    /** A new Sub-divisi. */
    onAdded: (id: string) => void;
};

/** The other Jabatan of the Company, as sources of a copy (L11). */
const sourcesOf = ({ divisions, roles }: Structure, roleId: string) =>
    roles.flatMap((role) => {
        const division = divisions.find(({ id }) => id === role.division_id);
        return role.id !== roleId && division
            ? [{ id: role.id, name: roleName(division.name, role.position_name) }]
            : [];
    });

function Opened(props: OpenedProps) {
    const { action, place, data, companyName, scope, refresh, onClose, onDeleted, onAdded } = props;
    const shared = { scope, onClose, refresh };
    const calls = structureCalls(place);
    const { uncertain } = ORGANIZATION_TEXT;
    switch (action.kind) {
        case "division":
            return (
                <DivisionSheet
                    {...shared}
                    place={place}
                    divisions={data.divisions}
                    parentId={action.parentId}
                    onAdded={action.parentId ? onAdded : undefined}
                />
            );
        case "role":
            return <RoleSheet {...shared} place={place} structure={data} divisionId={action.divisionId} />;
        case "rights":
            return (
                <RoleRightsDialog
                    place={place}
                    roleId={action.roleId}
                    companyName={companyName}
                    sources={sourcesOf(data, action.roleId)}
                    copy={action.copy}
                    onClose={onClose}
                />
            );
        case "remove-division":
            return (
                <DeleteDialog
                    {...shared}
                    title={ORGANIZATION_TEXT.removeDivision(action.division.name)}
                    remove={() => calls.removeDivision(action.division.id)}
                    texts={{ removed: ORGANIZATION_TEXT.divisionRemoved, uncertain, errors: DIVISION_IN_USE }}
                    onDeleted={() => onDeleted(action.division.id)}
                />
            );
        case "remove-role":
            return (
                <DeleteDialog
                    {...shared}
                    title={ORGANIZATION_TEXT.removeRole(action.name)}
                    effect={ORGANIZATION_TEXT.removeRoleEffect}
                    remove={() => calls.removeRole(action.role.id)}
                    texts={{
                        removed: ORGANIZATION_TEXT.roleRemoved,
                        uncertain,
                        errors: roleInUse(action.role.people_count),
                    }}
                    onDeleted={() => onDeleted(action.role.id)}
                />
            );
    }
}
