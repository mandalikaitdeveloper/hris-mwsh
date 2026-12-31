import { zodResolver } from "@hookform/resolvers/zod";
import type { ActiveContext } from "@hris/web-core/active-context";
import { UserPlus } from "lucide-react";
import { useForm } from "react-hook-form";
import { EditSheet } from "#/features/organization/components/edit-sheet";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { peopleCalls } from "../account.mode";
import { type NewPersonForm, newPersonForm } from "../account.schema";
// The link comes once. Loaded with this sheet, its dialog is there before the save.
import "./access-link-dialog";
import type { ShownLink } from "./access-link-dialog";
import { RoleField } from "./choices";
import { ProfileFields } from "./profile-fields";
import { useRefreshPeople } from "./use-refresh-people";

export type AddSheetProps = {
    context: ActiveContext;
    /** Hears the link of the new person. It is in this one answer only. */
    onLink: (link: ShownLink) => void;
    onClose: () => void;
};

const LABELS = { name: "Nama", email: "Email", role_id: "Jabatan" };
const TEXTS = { saved: PEOPLE_TEXT.saved, uncertain: PEOPLE_TEXT.uncertain, errors: PERSON_ERRORS.company };

/** A new person of the active Company, with one Jabatan (BR16). */
export function PersonAddSheet({ context, onLink, onClose }: AddSheetProps) {
    const companyId = context.kind === "company" ? context.companyId : "";
    const refresh = useRefreshPeople();
    const form = useForm<NewPersonForm>({
        resolver: zodResolver(newPersonForm),
        mode: "onTouched",
        defaultValues: { name: "", email: "", role_id: "" },
    });
    /** The link goes to the page and not into the answer: the cache of mutations keeps an answer. */
    const send = async ({ name, email, role_id }: NewPersonForm) => {
        const roles = [{ company_id: companyId, role_id }];
        onLink({ ...(await peopleCalls(context).add({ name, email, roles })), person: name });
    };
    return (
        <EditSheet
            title="Tambah Pengguna"
            icon={UserPlus}
            form={form}
            schema={newPersonForm}
            labels={LABELS}
            edit={false}
            send={send}
            texts={TEXTS}
            refresh={refresh}
            onClose={onClose}
        >
            {(busy) => (
                <>
                    <ProfileFields control={form.control} readOnly={busy} />
                    <RoleField
                        control={form.control}
                        name="role_id"
                        label={LABELS.role_id}
                        context={context}
                        companyId={companyId}
                        disabled={busy}
                    />
                </>
            )}
        </EditSheet>
    );
}
