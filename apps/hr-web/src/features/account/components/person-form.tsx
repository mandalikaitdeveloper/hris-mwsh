import { zodResolver } from "@hookform/resolvers/zod";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SubmitButton } from "@hris/ui/submit-button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { ChangedAlert } from "#/features/organization/components/changed-alert";
import { applySaveError } from "#/features/organization/save-error";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { peopleCalls } from "../account.mode";
import { changedFields, type PersonForm as Values, personForm } from "../account.schema";
import type { Person, Profile } from "../account.server";
import { ProfileFields } from "./profile-fields";
import { useRefreshPeople } from "./use-refresh-people";

type Props = {
    context: ActiveContext;
    /** The person that the form opened with, with the version of the last answer (FD11). */
    base: Person;
    /** Another name or email from elsewhere. The draft stays until the person takes it (DS-M09). */
    newer: Person | undefined;
    onNewer: (person: Person) => void;
    onSaved: (profile: Profile) => void;
};

const LABELS = { name: "Nama", email: "Email" };
const toValues = ({ name, email }: Pick<Profile, "name" | "email">): Values => ({ name, email: email ?? "" });

export function PersonForm({ context, base, newer, onNewer, onSaved }: Props) {
    const refresh = useRefreshPeople();
    const form = useForm<Values>({
        resolver: zodResolver(personForm),
        mode: "onTouched",
        defaultValues: toValues(base),
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    const texts = { uncertain: PEOPLE_TEXT.uncertainPerson, errors: PERSON_ERRORS[context.kind] };
    const save = useMutation({
        mutationFn: (values: Values) => peopleCalls(context).change(base.id, changedFields(base, values)),
        onSuccess: (profile) => {
            toast.success(PEOPLE_TEXT.saved);
            onSaved(profile);
            form.reset(toValues(profile));
        },
        onError: (cause) => applySaveError(form, cause, texts),
        // Also after a failure: an old version or a lost answer shows as the banner (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema: personForm, labels: LABELS, edit: true });
    const failed = form.formState.errors.root?.server;
    return (
        <form
            noValidate
            method="post" // a submit before the hydration must not put the values into the URL
            onSubmit={form.handleSubmit((values) => save.mutateAsync(values).catch(() => {}))}
            className="flex flex-col gap-4 rounded-md border border-border bg-card p-4"
        >
            {newer && (
                <ChangedAlert
                    onReload={() =>
                        unsaved.askFirst(() => {
                            onNewer(newer);
                            form.reset(toValues(newer));
                        })
                    }
                />
            )}
            <div className="grid gap-4 lg:grid-cols-2">
                {base.name_from_employee && (
                    <div className="flex flex-col gap-1">
                        <p className="field-label">{LABELS.name}</p>
                        <p className="text-body wrap-anywhere">{base.name}</p>
                        <p className="text-help text-muted-foreground">{PEOPLE_TEXT.fromEmployee}</p>
                    </div>
                )}
                <ProfileFields control={form.control} readOnly={state.busy} withName={!base.name_from_employee} />
            </div>
            <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
            <SubmitButton {...state} texts={SUBMIT_TEXT}>
                Simpan
            </SubmitButton>
            {unsaved.dialog}
        </form>
    );
}
