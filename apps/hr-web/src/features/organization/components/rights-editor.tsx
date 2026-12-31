import { zodResolver } from "@hookform/resolvers/zod";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SelectField } from "@hris/ui/select-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useUnsaved } from "#/components/layout/use-unsaved";
import type { RoleRights } from "../organization.server";
import { heldRights, toRights } from "../rights";
import { REASON_OPTIONS, RIGHTS_TEXT } from "../rights.labels";
import { changeReason, type ReplaceKeysBody, type RightsForm, rightsForm } from "../rights.schema";
import { applySaveError } from "../save-error";
import { ChangedAlert } from "./changed-alert";
import { RevokeDialog } from "./revoke-dialog";
import { RightsFields } from "./rights-table";

type Props = {
    /** The record that the form opened with. Its version goes with each save (FD11). */
    base: RoleRights;
    newer: RoleRights | undefined;
    /** How many people hold the role now. It can change without a new version. */
    people: number;
    /** What a Group action changes (DS-HR05). */
    scope: string | undefined;
    onBase: (role: RoleRights) => void;
    /** Reads the role now, past every cache. A newer version also arrives as `newer`. */
    reread: () => Promise<RoleRights>;
    replace: (body: ReplaceKeysBody) => Promise<RoleRights>;
    refresh: () => void;
    /** The page around the form. `leave` asks first when the form has changes (DS-O05). */
    frame: (form: ReactNode, leave: (run: () => void) => void) => ReactNode;
};

const LABELS = { rights: "Hak Akses", reason: "Alasan" };
const toValues = ({ modules, keys }: RoleRights): RightsForm => ({ rights: toRights(modules, keys), reason: "" });

export function RightsEditor({ base, newer, people, scope, onBase, reread, replace, refresh, frame }: Props) {
    const form = useForm<RightsForm>({
        resolver: zodResolver(rightsForm),
        mode: "onTouched",
        defaultValues: toValues(base),
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    const take = (role: RoleRights) => {
        onBase(role);
        form.reset(toValues(role));
    };
    const save = useMutation({
        mutationFn: ({ rights, reason }: RightsForm) =>
            replace({
                keys: heldRights(base.modules, rights),
                reason: changeReason.parse(reason),
                version: base.version,
            }),
        onSuccess: (saved) => {
            toast.success(RIGHTS_TEXT.saved);
            take(saved);
        },
        onError: (cause) => applySaveError(form, cause, RIGHTS_TEXT),
        // Also after a failure: an old version or a lost answer shows as the banner (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema: rightsForm, labels: LABELS, edit: true });
    // A reason alone is no change, and without a change nothing is missing (DS-O04).
    const chosen = heldRights(base.modules, form.getValues("rights"));
    const changed = chosen.length !== base.keys.length || chosen.some((key) => !base.keys.includes(key));
    const removes = base.keys.some((key) => !chosen.includes(key));
    /** The number of holders that the open question names. */
    const [asked, setAsked] = useState<number>();
    const asking = asked !== undefined && !state.busy;
    // A browser drops the focus from a disabled button. It comes back before the dialog remembers its opener (DS-A07).
    const opener = useRef<Element | null>(null);
    useLayoutEffect(() => {
        if (asking && opener.current instanceof HTMLElement) opener.current.focus();
    }, [asking]);
    const send = (values: RightsForm) => save.mutateAsync(values).catch(() => {});
    /** The page can be a minute old, so somebody may hold the role by now (FF08). */
    const sendOrAsk = async (values: RightsForm) => {
        let now: RoleRights;
        try {
            now = await reread();
        } catch (cause) {
            return applyFormError(form, cause); // nothing was sent, so no answer is lost
        }
        if (now.version > base.version) return; // the banner shows (DS-M09)
        if (now.people_count === 0) return send(values);
        setAsked(now.people_count);
    };
    const failed = form.formState.errors.root?.server;
    const fields = (
        <form
            noValidate
            method="post" // a submit before the hydration must not put the values into the URL
            onSubmit={(event) => {
                opener.current = document.activeElement;
                void form.handleSubmit(removes ? sendOrAsk : send)(event);
            }}
            className="flex flex-col gap-4 rounded-md border border-border bg-card p-4"
        >
            {newer && <ChangedAlert onReload={() => unsaved.askFirst(() => take(newer))} />}
            <RightsFields modules={base.modules} form={form} busy={state.busy} />
            <div className="md:w-72">
                <SelectField
                    control={form.control}
                    name="reason"
                    label={LABELS.reason}
                    placeholder="Pilih alasan"
                    options={REASON_OPTIONS}
                    disabled={state.busy}
                    required
                />
            </div>
            {people > 0 && <p className="text-body text-muted-foreground">{RIGHTS_TEXT.atOnce(people)}</p>}
            <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
            <SubmitButton
                {...state}
                blocked={state.blocked || !changed}
                empty={changed ? state.empty : []}
                wrong={changed ? state.wrong : []}
                texts={SUBMIT_TEXT}
            >
                Simpan Hak Akses
            </SubmitButton>
        </form>
    );
    const leave = (run: () => void) =>
        unsaved.askFirst(() => {
            form.reset();
            run();
        });
    return (
        <>
            {frame(fields, leave)}
            {unsaved.dialog}
            <RevokeDialog
                open={asking}
                name={base.name}
                people={asked ?? 0}
                scope={scope}
                onClose={() => setAsked(undefined)}
                onConfirm={() => void form.handleSubmit(send)()}
            />
        </>
    );
}
