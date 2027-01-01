import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { ComboboxField } from "@hris/ui/combobox-field";
import { TextField } from "@hris/ui/text-field";
import { useQuery } from "@tanstack/react-query";
import { FolderTree, IdCard, Trash2 } from "lucide-react";
import { type ReactNode, useId, useState } from "react";
import { useForm } from "react-hook-form";
import { CHART_TEXT, PANEL_TEXT } from "../chart.labels";
import { count, DIVISION_ERRORS, ORGANIZATION_TEXT } from "../organization.labels";
import { type Place, structureCalls } from "../organization.mode";
import { organizationQueries } from "../organization.queries";
import { type DivisionForm, divisionForm } from "../organization.schema";
import type { CompanyRole, Division } from "../organization.server";
import { roleName } from "../organization.tree";
import { parentOptions } from "./division-sheet";
import { EditSheet } from "./edit-sheet";
import { PanelSection, PanelSheet } from "./panel-sheet";
import { PeopleCount } from "./people-count";

type Props = {
    place: Place;
    /** The path and, in the Group mode, what the change reaches. */
    description: string;
    divisions: Division[];
    division: Division;
    roles: CompanyRole[];
    /** An action that the person may not do is undefined, and hides (FS12). */
    mayChange: boolean;
    onRole: (id: string) => void;
    onAddRole: (() => void) | undefined;
    onAddChild: (() => void) | undefined;
    onRemove: (() => void) | undefined;
    refresh: () => void;
    onClose: () => void;
};

const LABELS = { name: "Nama", parent_id: "Divisi Induk" };
const TEXTS = {
    saved: ORGANIZATION_TEXT.divisionSaved,
    uncertain: ORGANIZATION_TEXT.uncertain,
    errors: DIVISION_ERRORS,
};
const toValues = ({ name, parent_id }: Division): DivisionForm => ({ name, parent_id: parent_id ?? "" });

/** The panel of a Division (L8). With the right to change it is the form of name and parent, else text. */
export function DivisionPanel(props: Props) {
    if (props.mayChange) return <DivisionFormPanel {...props} />;
    const { division, divisions, description, onClose } = props;
    const parent = divisions.find(({ id }) => id === division.parent_id);
    return (
        <PanelSheet title={division.name} description={description} onClose={onClose}>
            <PanelSection title={PANEL_TEXT.profile}>
                <p className="text-body">{parent?.name ?? PANEL_TEXT.noParent}</p>
            </PanelSection>
            <Members {...props} />
        </PanelSheet>
    );
}

function DivisionFormPanel(props: Props) {
    const { place, description, divisions, division, refresh, onClose } = props;
    const [base, setBase] = useState(division);
    const form = useForm<DivisionForm>({
        resolver: zodResolver(divisionForm),
        mode: "onTouched",
        defaultValues: toValues(division),
    });
    const watched = useQuery({
        ...organizationQueries.watchStructure(place),
        select: (structure) => structure.divisions.find(({ id }) => id === base.id),
    });
    const newer = watched.data && watched.data.version > base.version ? watched.data : undefined;
    return (
        <EditSheet
            title={division.name}
            icon={FolderTree}
            scope={description}
            form={form}
            schema={divisionForm}
            labels={LABELS}
            edit
            submitLabel={PANEL_TEXT.save}
            send={({ name, parent_id }) =>
                structureCalls(place).changeDivision(base.id, {
                    name,
                    parent_id: parent_id || null,
                    version: base.version,
                })
            }
            texts={TEXTS}
            refresh={refresh}
            onReload={
                newer &&
                (() => {
                    setBase(newer);
                    form.reset(toValues(newer));
                })
            }
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <PanelSection title={PANEL_TEXT.profile}>
                        <TextField
                            control={form.control}
                            name="name"
                            label={LABELS.name}
                            autoComplete="off"
                            readOnly={busy}
                            required
                        />
                        {/* The API decides whether a parent fits: only it knows the whole tree at the save (BR1, FA12). */}
                        <ComboboxField
                            control={form.control}
                            name="parent_id"
                            label={LABELS.parent_id}
                            searchLabel="Cari divisi"
                            placeholder="Pilih divisi"
                            emptyText="Divisi tidak ditemukan"
                            options={[
                                { value: "", label: PANEL_TEXT.noParent },
                                ...parentOptions(divisions).filter(({ value }) => value !== base.id),
                            ]}
                            disabled={busy}
                        />
                    </PanelSection>
                    <Members {...props} />
                </>
            )}
        </EditSheet>
    );
}

/** The Jabatan of the Division and what can be added or deleted below the form. */
function Members({ divisions, division, roles, onRole, onAddRole, onAddChild, onRemove }: Props) {
    const reason = useId();
    const used = roles.length > 0 || divisions.some(({ parent_id }) => parent_id === division.id);
    const action = (label: string, icon: ReactNode, run: (() => void) | undefined) =>
        run && (
            <Button variant="outline" size="sm" onClick={run}>
                {icon}
                {label}
            </Button>
        );
    return (
        <>
            <PanelSection title={PANEL_TEXT.roles}>
                {roles.length === 0 ? (
                    <p className="text-body text-muted-foreground">{CHART_TEXT.noRole}</p>
                ) : (
                    <ul aria-label={PANEL_TEXT.roles} className="flex flex-col">
                        {roles.map((role) => (
                            <li key={role.id}>
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    className="w-full justify-between"
                                    aria-label={`${roleName(division.name, role.position_name)}, ${count.people(role.people_count)}`}
                                    onClick={() => onRole(role.id)}
                                >
                                    <span className="min-w-0">{role.position_name}</span>
                                    <PeopleCount
                                        people={role.people_count}
                                        className="font-normal text-muted-foreground"
                                    />
                                </Button>
                            </li>
                        ))}
                    </ul>
                )}
            </PanelSection>
            {(onAddRole || onAddChild) && (
                <PanelSection title={PANEL_TEXT.actions}>
                    <div className="flex flex-wrap gap-2">
                        {action(PANEL_TEXT.addRole, <IdCard aria-hidden />, onAddRole)}
                        {action(PANEL_TEXT.addChild, <FolderTree aria-hidden />, onAddChild)}
                    </div>
                </PanelSection>
            )}
            {onRemove && (
                <div className="flex flex-col items-start gap-2 border-t border-border pt-4">
                    <Button
                        variant="outline"
                        className="text-destructive"
                        disabled={used}
                        aria-describedby={used ? reason : undefined}
                        onClick={onRemove}
                    >
                        <Trash2 aria-hidden />
                        {PANEL_TEXT.removeDivision}
                    </Button>
                    {used && (
                        <p id={reason} className="text-help text-muted-foreground">
                            {PANEL_TEXT.divisionBlocked}
                        </p>
                    )}
                </div>
            )}
        </>
    );
}
