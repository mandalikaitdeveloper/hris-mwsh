import { zodResolver } from "@hookform/resolvers/zod";
import { ComboboxField } from "@hris/ui/combobox-field";
import { IdCard } from "lucide-react";
import { useForm } from "react-hook-form";
import { ORGANIZATION_TEXT, ROLE_ERRORS } from "../organization.labels";
import { type Place, structureCalls } from "../organization.mode";
import { type RoleForm, roleForm } from "../organization.schema";
import type { Structure } from "../organization.server";
import { divisionOptions } from "./division-sheet";
import { EditSheet } from "./edit-sheet";

type Props = {
    place: Place;
    scope?: string;
    structure: Structure;
    divisionId?: string;
    refresh: () => void;
    onClose: () => void;
};

const LABELS = { division_id: "Divisi", position_id: "Posisi" };
const TEXTS = { saved: ORGANIZATION_TEXT.roleSaved, uncertain: ORGANIZATION_TEXT.uncertain, errors: ROLE_ERRORS };

/** A Jabatan is one Division with one Position (BR4). It starts without rights. */
export function RoleSheet({ place, scope, structure, divisionId = "", refresh, onClose }: Props) {
    const form = useForm<RoleForm>({
        resolver: zodResolver(roleForm),
        mode: "onTouched",
        defaultValues: { division_id: divisionId, position_id: "" },
    });
    const { divisions, positions } = structure;
    return (
        <EditSheet
            title="Tambah Jabatan"
            icon={IdCard}
            scope={scope}
            form={form}
            schema={roleForm}
            labels={LABELS}
            edit={false}
            send={(body) => structureCalls(place).addRole(body)}
            texts={TEXTS}
            refresh={refresh}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <ComboboxField
                        control={form.control}
                        name="division_id"
                        label={LABELS.division_id}
                        searchLabel="Cari divisi"
                        placeholder="Pilih divisi"
                        emptyText="Divisi tidak ditemukan"
                        options={divisionOptions(divisions)}
                        disabled={busy}
                        required
                    />
                    <ComboboxField
                        control={form.control}
                        name="position_id"
                        label={LABELS.position_id}
                        searchLabel="Cari posisi"
                        placeholder="Pilih posisi"
                        emptyText="Posisi tidak ditemukan"
                        help={positions.length === 0 ? ORGANIZATION_TEXT.noPosition : undefined}
                        options={positions.map(({ id, name }) => ({ value: id, label: name }))}
                        disabled={busy}
                        required
                    />
                </>
            )}
        </EditSheet>
    );
}
