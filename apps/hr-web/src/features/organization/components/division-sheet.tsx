import { zodResolver } from "@hookform/resolvers/zod";
import { ComboboxField } from "@hris/ui/combobox-field";
import { TextField } from "@hris/ui/text-field";
import { useQuery } from "@tanstack/react-query";
import { FolderTree } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { PANEL_TEXT } from "../chart.labels";
import { DIVISION_ERRORS, ORGANIZATION_TEXT } from "../organization.labels";
import { type Place, structureCalls } from "../organization.mode";
import { organizationQueries } from "../organization.queries";
import { type DivisionForm, divisionForm } from "../organization.schema";
import type { Division } from "../organization.server";
import { EditSheet } from "./edit-sheet";

type Props = {
    place: Place;
    scope?: string;
    divisions: Division[];
    /** The Division to change. Without it the sheet adds one. */
    division?: Division;
    /** The parent of a new one. */
    parentId?: string;
    /** The person chose "Pindahkan": the same form with its own title. */
    moving?: boolean;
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

/** Two Divisions may have one name below different parents (BR2), so a choice names its parent too. */
export const divisionOptions = (divisions: Division[]) => {
    const names = new Map(divisions.map(({ id, name }) => [id, name]));
    return divisions.map(({ id, name, parent_id }) => ({
        value: id,
        label: name,
        hint: parent_id === null ? undefined : names.get(parent_id),
    }));
};

/** The choice of a parent: "di bawah" keeps the two names apart. */
export const parentOptions = (divisions: Division[]) =>
    divisionOptions(divisions).map(({ hint, ...option }) => ({ ...option, hint: hint && PANEL_TEXT.below(hint) }));

export function DivisionSheet(props: Props) {
    const { place, scope, divisions, division, parentId = "", moving = false, refresh, onClose } = props;
    const [base, setBase] = useState(division);
    const form = useForm<DivisionForm>({
        resolver: zodResolver(divisionForm),
        mode: "onTouched",
        defaultValues: division ? toValues(division) : { name: "", parent_id: parentId },
    });
    const watched = useQuery({
        ...organizationQueries.watchStructure(place),
        enabled: base !== undefined,
        select: (structure) => structure.divisions.find(({ id }) => id === base?.id),
    });
    const newer = base && watched.data && watched.data.version > base.version ? watched.data : undefined;
    const send = ({ name, parent_id }: DivisionForm) => {
        const body = { name, parent_id: parent_id || null };
        const calls = structureCalls(place);
        return base ? calls.changeDivision(base.id, { ...body, version: base.version }) : calls.addDivision(body);
    };
    return (
        <EditSheet
            title={!division ? "Tambah Divisi" : moving ? "Pindahkan Divisi" : "Ubah Divisi"}
            icon={FolderTree}
            scope={scope}
            form={form}
            schema={divisionForm}
            labels={LABELS}
            edit={base !== undefined}
            send={send}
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
                            { value: "", label: "Tanpa divisi induk" },
                            ...parentOptions(divisions).filter(({ value }) => value !== base?.id),
                        ]}
                        disabled={busy}
                    />
                </>
            )}
        </EditSheet>
    );
}
