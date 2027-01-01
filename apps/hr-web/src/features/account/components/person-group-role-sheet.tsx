import { zodResolver } from "@hookform/resolvers/zod";
import { SelectField } from "@hris/ui/select-field";
import { ShieldCheck } from "lucide-react";
import { useForm } from "react-hook-form";
import { EditSheet } from "#/features/organization/components/edit-sheet";
import { GROUP_ROLE_TEXT, REASON_OPTIONS } from "#/features/organization/rights.labels";
import { changeReason } from "#/features/organization/rights.schema";
import { giveGroupRoleFn } from "../account.functions";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { type GroupRoleForm, groupRoleForm } from "../account.schema";
import type { ChangedRole, Person } from "../account.server";
import { GroupRoleField } from "./choices";
import { useRefreshPeople } from "./use-refresh-people";

type Props = {
    /** The newest answer: its version goes with the change. */
    person: Person;
    onGiven: (role: ChangedRole) => void;
    onClose: () => void;
};

const LABELS = { group_role_id: "Role Grup", reason: "Alasan" };
const TEXTS = {
    saved: PEOPLE_TEXT.groupRoleSaved,
    uncertain: PEOPLE_TEXT.uncertainPerson,
    errors: PERSON_ERRORS.group,
};

/** A person holds at most one Group role, so a new one replaces it (BR10). */
export function PersonGroupRoleSheet({ person, onGiven, onClose }: Props) {
    const refresh = useRefreshPeople();
    const form = useForm<GroupRoleForm>({
        resolver: zodResolver(groupRoleForm),
        mode: "onTouched",
        defaultValues: { group_role_id: "", reason: "" },
    });
    const send = async ({ group_role_id, reason }: GroupRoleForm) => {
        const body = { group_role_id, reason: changeReason.parse(reason), version: person.version };
        onGiven(await giveGroupRoleFn({ data: { context: { kind: "group" }, id: person.id, body } }));
    };
    return (
        <EditSheet
            title={person.group_role ? "Ubah Role Grup" : "Beri Role Grup"}
            icon={ShieldCheck}
            scope={GROUP_ROLE_TEXT.hint}
            form={form}
            schema={groupRoleForm}
            labels={LABELS}
            edit
            send={send}
            texts={TEXTS}
            refresh={refresh}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <GroupRoleField
                        control={form.control}
                        name="group_role_id"
                        current={person.group_role?.id}
                        disabled={busy}
                    />
                    <SelectField
                        control={form.control}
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
