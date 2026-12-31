import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { TreeItem, TreeList } from "@hris/ui/tree-list";
import { Link } from "@tanstack/react-router";
import { FolderTree, IdCard, MoveRight, Pencil, Trash2 } from "lucide-react";
import { useState } from "react";
import { count, ORGANIZATION_TEXT } from "../organization.labels";
import { type Place, roleLink } from "../organization.mode";
import type { CompanyRole, Division } from "../organization.server";
import { type DivisionNode, roleName } from "../organization.tree";
import { type RowAction, RowMenu } from "./row-menu";

/** An action that the person may not do is undefined, and hides (FS12). */
export type TreeActions = {
    onAddRole?: (divisionId: string) => void;
    onAddDivision?: (parentId: string) => void;
    onChange?: (division: Division, moving: boolean) => void;
    onRemoveDivision?: (division: Division) => void;
    onRemoveRole?: (role: CompanyRole, name: string) => void;
};
type Props = { place: Place; nodes: DivisionNode[]; actions: TreeActions };

/** Above this number of rows a Division starts closed, so a large Company opens fast. */
const OPEN_ROWS = 200;
const rowsOf = (nodes: DivisionNode[]): number =>
    nodes.reduce((sum, { roles, children }) => sum + 1 + roles.length + rowsOf(children), 0);

export function StructureTree({ place, nodes, actions }: Props) {
    const [toggled, setToggled] = useState<Record<string, boolean>>({});
    const [startsOpen] = useState(() => rowsOf(nodes) <= OPEN_ROWS);
    // A search leaves a few rows, and each of them must show.
    const open = startsOpen || rowsOf(nodes) <= OPEN_ROWS;

    const divisionRow = ({ division, roles, children }: DivisionNode) => (
        <TreeItem
            key={division.id}
            name={division.name}
            toggleTexts={ORGANIZATION_TEXT.toggle}
            expanded={toggled[division.id] ?? open}
            onExpandedChange={(expanded) => setToggled((before) => ({ ...before, [division.id]: expanded }))}
            row={
                <>
                    <span className="font-bold">{division.name}</span>
                    <span className="text-help text-muted-foreground">{count.roles(roles.length)}</span>
                    <span className="ml-auto">
                        <RowMenu name={division.name} actions={divisionActions(division, actions)} />
                    </span>
                </>
            }
        >
            {[
                ...roles.map((role) => (
                    <RoleRow
                        key={role.id}
                        place={place}
                        role={role}
                        division={division}
                        onRemove={actions.onRemoveRole}
                    />
                )),
                ...children.map(divisionRow),
            ]}
        </TreeItem>
    );
    return <TreeList label={ORGANIZATION_TEXT.title}>{nodes.map(divisionRow)}</TreeList>;
}

function divisionActions(division: Division, actions: TreeActions): RowAction[] {
    const { onAddRole, onAddDivision, onChange, onRemoveDivision } = actions;
    return [
        ...(onAddRole ? [{ label: "Tambah Jabatan", icon: IdCard, run: () => onAddRole(division.id) }] : []),
        ...(onAddDivision ? [{ label: "Tambah Divisi", icon: FolderTree, run: () => onAddDivision(division.id) }] : []),
        ...(onChange
            ? [
                  { label: "Ubah", icon: Pencil, run: () => onChange(division, false) },
                  { label: "Pindahkan", icon: MoveRight, run: () => onChange(division, true) },
              ]
            : []),
        ...(onRemoveDivision
            ? [{ label: "Hapus", icon: Trash2, run: () => onRemoveDivision(division), destructive: true }]
            : []),
    ];
}

type RoleRowProps = { place: Place; role: CompanyRole; division: Division; onRemove: TreeActions["onRemoveRole"] };

function RoleRow({ place, role, division, onRemove }: RoleRowProps) {
    const name = roleName(division.name, role.position_name);
    return (
        <TreeItem
            name={name}
            toggleTexts={ORGANIZATION_TEXT.toggle}
            row={
                <>
                    <Link
                        {...roleLink(place, role.id)}
                        className={cn(
                            "inline-flex min-h-6 items-center rounded-md border border-transparent underline-offset-4 hover:underline",
                            focusRing,
                        )}
                    >
                        {role.position_name}
                    </Link>
                    <span className="text-help text-muted-foreground">{count.people(role.people_count)}</span>
                    <span className="text-help text-muted-foreground">{count.modules(role.module_count)}</span>
                    {onRemove && (
                        <Button
                            variant="ghost"
                            size="sm"
                            className="ml-auto"
                            aria-label={`Hapus ${name}`}
                            onClick={() => onRemove(role, name)}
                        >
                            <Trash2 aria-hidden />
                            Hapus
                        </Button>
                    )}
                </>
            }
        />
    );
}
