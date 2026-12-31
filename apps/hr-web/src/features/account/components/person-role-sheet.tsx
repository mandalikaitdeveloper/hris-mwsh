import { zodResolver } from "@hookform/resolvers/zod";
import { SelectField } from "@hris/ui/select-field";
import type { ActiveContext } from "@hris/web-core/active-context";
import { IdCard } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { EditSheet } from "#/features/organization/components/edit-sheet";
import { REASON_OPTIONS } from "#/features/organization/rights.labels";
import { changeReason } from "#/features/organization/rights.schema";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { peopleCalls } from "../account.mode";
import { type CompanyRoleForm, companyRoleForm, preparedRoleForm } from "../account.schema";
import type { ChangedRole, CompanyRole, Person } from "../account.server";
import { CompanyChoice, RoleField } from "./choices";
import { useRefreshPeople } from "./use-refresh-people";

type Props = {
    context: ActiveContext;
    /** The newest answer: its version goes with the change. */
    person: Person;
    /** The Jabatan to replace. Without it, the person gets one in another Company (BR10). */
    role?: CompanyRole;
    onGiven: (company: { id: string; name: string | null }, role: ChangedRole) => void;
    onClose: () => void;
};

const LABELS = { company_id: "Perusahaan", role_id: "Jabatan", reason: "Alasan" };

export function PersonRoleSheet({ context, person, role, onGiven, onClose }: Props) {
    const inGroup = context.kind === "group";
    const refresh = useRefreshPeople();
    const [chosen, setChosen] = useState<{ id: string; name: string | null } | undefined>(
        role
            ? { id: role.company_id, name: role.company_name }
            : inGroup
              ? undefined
              : { id: context.companyId, name: null },
    );
    const schema = inGroup ? preparedRoleForm : companyRoleForm;
    const form = useForm<CompanyRoleForm>({
        resolver: zodResolver(schema),
        mode: "onTouched",
        defaultValues: { company_id: chosen?.id ?? "", role_id: "", reason: "" },
    });
    const send = async ({ company_id, role_id, reason }: CompanyRoleForm) => {
        const body = { company_id, role_id, reason: changeReason.safeParse(reason).data, version: person.version };
        const given = await peopleCalls(context).giveRole(person.id, body);
        if (chosen) onGiven(chosen, given);
    };
    return (
        <EditSheet
            title={role ? "Ubah Jabatan" : "Beri Jabatan"}
            icon={IdCard}
            scope={chosen?.name ? PEOPLE_TEXT.scope([chosen.name]) : undefined}
            form={form}
            schema={schema}
            labels={LABELS}
            edit
            send={send}
            texts={{
                saved: PEOPLE_TEXT.roleSaved,
                uncertain: PEOPLE_TEXT.uncertainPerson,
                errors: PERSON_ERRORS[context.kind],
            }}
            refresh={refresh}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    {inGroup && !role && (
                        <CompanyChoice
                            value={chosen?.id ?? ""}
                            onChoose={(company) => {
                                setChosen(company);
                                form.setValue("company_id", company.id, { shouldDirty: true, shouldValidate: true });
                                form.setValue("role_id", ""); // a Jabatan belongs to one Company
                            }}
                            leaveOut={person.roles.map(({ company_id }) => company_id)}
                            error={form.formState.errors.company_id?.message}
                            required
                            disabled={busy}
                        />
                    )}
                    {chosen && (
                        <RoleField
                            key={chosen.id}
                            control={form.control}
                            name="role_id"
                            label={LABELS.role_id}
                            context={context}
                            companyId={chosen.id}
                            current={role?.role_id}
                            disabled={busy}
                        />
                    )}
                    {inGroup && (
                        <SelectField
                            control={form.control}
                            name="reason"
                            label={LABELS.reason}
                            placeholder="Pilih alasan"
                            options={REASON_OPTIONS}
                            disabled={busy}
                            required
                        />
                    )}
                </>
            )}
        </EditSheet>
    );
}
