import { zodResolver } from "@hookform/resolvers/zod";
import { ComboboxField } from "@hris/ui/combobox-field";
import { TextField } from "@hris/ui/text-field";
import { useQuery } from "@tanstack/react-query";
import { FolderTree } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { z } from "zod";
import { useRefresh } from "#/features/session/use-refresh";
import { PANEL_TEXT } from "../chart.labels";
import { DIVISION_ERRORS, ORGANIZATION_TEXT } from "../organization.labels";
import { structureCalls } from "../organization.mode";
import { organizationQueries, structureKeys } from "../organization.queries";
import { divisionForm } from "../organization.schema";
import { divisionOptions } from "./division-sheet";
import { EditSheet } from "./edit-sheet";

const form = divisionForm.extend({ company_id: z.uuid("Pilih perusahaan.") });
type Values = z.infer<typeof form>;

const LABELS = { company_id: PANEL_TEXT.company, name: "Nama", parent_id: "Divisi Induk" };
const TEXTS = {
    saved: ORGANIZATION_TEXT.divisionSaved,
    uncertain: ORGANIZATION_TEXT.uncertain,
    errors: DIVISION_ERRORS,
};

type Props = { companies: { id: string; name: string }[]; onClose: () => void };

/** A new Division from the chart of every Company: the form asks for the Company first (DS-HR05). */
export function GroupDivisionSheet({ companies, onClose }: Props) {
    const draft = useForm<Values>({
        resolver: zodResolver(form),
        mode: "onTouched",
        defaultValues: { company_id: "", name: "", parent_id: "" },
    });
    const companyId = useWatch({ control: draft.control, name: "company_id" });
    const refreshKeys = useRefresh();
    const structure = useQuery({
        ...organizationQueries.structure({ mode: "group", companyId }),
        enabled: companyId !== "",
    });
    const company = companies.find(({ id }) => id === companyId);
    return (
        <EditSheet
            title={PANEL_TEXT.addDivision}
            icon={FolderTree}
            scope={company && ORGANIZATION_TEXT.scope(company.name)}
            form={draft}
            schema={form}
            labels={LABELS}
            edit={false}
            send={({ company_id, name, parent_id }) =>
                structureCalls({ mode: "group", companyId: company_id }).addDivision({
                    name,
                    parent_id: parent_id || null,
                })
            }
            texts={TEXTS}
            refresh={() => companyId && refreshKeys(...structureKeys(companyId))}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <ComboboxField
                        control={draft.control}
                        name="company_id"
                        label={LABELS.company_id}
                        searchLabel="Cari perusahaan"
                        placeholder="Pilih perusahaan"
                        emptyText="Perusahaan tidak ditemukan"
                        options={companies.map(({ id, name }) => ({ value: id, label: name }))}
                        disabled={busy}
                        required
                    />
                    <TextField
                        control={draft.control}
                        name="name"
                        label={LABELS.name}
                        autoComplete="off"
                        readOnly={busy}
                        required
                    />
                    <ComboboxField
                        key={companyId} // the parents of another Company are other rows
                        control={draft.control}
                        name="parent_id"
                        label={LABELS.parent_id}
                        searchLabel="Cari divisi"
                        placeholder="Pilih divisi"
                        emptyText="Divisi tidak ditemukan"
                        options={[
                            { value: "", label: PANEL_TEXT.noParent },
                            ...divisionOptions(structure.data?.divisions ?? []),
                        ]}
                        disabled={busy || !company}
                    />
                </>
            )}
        </EditSheet>
    );
}
