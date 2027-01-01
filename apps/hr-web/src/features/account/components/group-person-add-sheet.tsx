import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { SelectField } from "@hris/ui/select-field";
import { X, UserPlus } from "lucide-react";
import { useFieldArray, useForm, useWatch } from "react-hook-form";
import { EditSheet } from "#/features/organization/components/edit-sheet";
import { GROUP_ROLE_TEXT, REASON_OPTIONS } from "#/features/organization/rights.labels";
import { changeReason } from "#/features/organization/rights.schema";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { peopleCalls } from "../account.mode";
import { groupPersonFields, type NewGroupPersonForm, newGroupPersonForm } from "../account.schema";
// The link comes once. Loaded with this sheet, its dialog is there before the save.
import "./access-link-dialog";
import { CompanyChoice, GroupRoleField, RoleField } from "./choices";
import type { AddSheetProps } from "./person-add-sheet";
import { ProfileFields } from "./profile-fields";
import { useRefreshPeople } from "./use-refresh-people";

const LABELS = { name: "Nama", email: "Email", roles: "Jabatan", group_role_id: "Role Grup", reason: "Alasan" };
const TEXTS = { saved: PEOPLE_TEXT.saved, uncertain: PEOPLE_TEXT.uncertain, errors: PERSON_ERRORS.group };

/** A new person with a Jabatan in several Companies at once, or with a Group role (BR16). */
export function GroupPersonAddSheet({ context, onLink, onClose }: AddSheetProps) {
    const refresh = useRefreshPeople();
    const form = useForm<NewGroupPersonForm>({
        resolver: zodResolver(groupPersonFields),
        mode: "onTouched",
        defaultValues: { name: "", email: "", roles: [], group_role_id: "", reason: "first_setup" },
    });
    const { control } = form;
    const lines = useFieldArray({ control, name: "roles" });
    const groupRole = useWatch({ control, name: "group_role_id" });
    // DS-HR05: the sheet names what the save changes.
    const scope = [
        lines.fields.length > 0 && PEOPLE_TEXT.scope(lines.fields.map(({ company_name }) => company_name)),
        groupRole && GROUP_ROLE_TEXT.hint,
    ].filter(Boolean);
    /** The link goes to the page and not into the answer: the cache of mutations keeps an answer. */
    const send = async ({ name, email, roles, group_role_id, reason }: NewGroupPersonForm) => {
        const link = await peopleCalls(context).add({
            name,
            email,
            roles: roles.map(({ company_id, role_id }) => ({ company_id, role_id })),
            group_role_id: group_role_id || undefined,
            reason: changeReason.parse(reason),
        });
        onLink({ ...link, person: name });
    };
    const refused = form.formState.errors.roles;
    // Before a choice there is no field "Jabatan", so the line above the button names the two choices (DS-O04).
    const labels = lines.fields.length === 0 && !groupRole ? { ...LABELS, roles: "Perusahaan atau Role Grup" } : LABELS;
    return (
        <EditSheet
            title="Tambah Pengguna"
            icon={UserPlus}
            scope={scope.join(" ") || undefined}
            form={form}
            schema={newGroupPersonForm}
            labels={labels}
            edit={false}
            send={send}
            texts={TEXTS}
            refresh={refresh}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <ProfileFields control={control} readOnly={busy} />
                    <CompanyChoice
                        value=""
                        onChoose={({ id, name }) =>
                            lines.append({ company_id: id, company_name: name, role_id: "" }, { shouldFocus: false })
                        }
                        leaveOut={lines.fields.map(({ company_id }) => company_id)}
                        error={refused?.type === "server" ? refused.message : undefined}
                        disabled={busy}
                        placeholder={lines.fields.length > 0 ? PEOPLE_TEXT.anotherCompany : undefined}
                    />
                    {lines.fields.length === 0 && !groupRole && (
                        <p className="-mt-2 text-help text-muted-foreground">{PEOPLE_TEXT.needsRole}</p>
                    )}
                    {lines.fields.map(({ id, company_id, company_name }, index) => (
                        <div key={id} className="flex flex-col gap-2 rounded-md border border-border p-3">
                            <RoleField
                                key={company_id}
                                control={control}
                                name={`roles.${index}.role_id`}
                                label={`Jabatan di ${company_name}`}
                                context={context}
                                companyId={company_id}
                                disabled={busy}
                            />
                            <Button
                                variant="outline"
                                size="sm"
                                className="self-end"
                                aria-label={`Keluarkan ${company_name}`}
                                disabled={busy}
                                onClick={() => lines.remove(index)}
                            >
                                <X aria-hidden />
                                Keluarkan
                            </Button>
                        </div>
                    ))}
                    <GroupRoleField control={control} name="group_role_id" disabled={busy} optional />
                    <SelectField
                        control={control}
                        name="reason"
                        label={LABELS.reason}
                        placeholder="Pilih alasan"
                        options={REASON_OPTIONS}
                        disabled={busy}
                        required
                    />
                </>
            )}
        </EditSheet>
    );
}
