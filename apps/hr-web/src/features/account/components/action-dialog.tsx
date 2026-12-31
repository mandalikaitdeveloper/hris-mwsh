import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormDialog } from "@hris/ui/form-dialog";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SelectField } from "@hris/ui/select-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { type LucideIcon, X } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { z } from "zod";
import { REASON_OPTIONS } from "#/features/organization/rights.labels";
import { type ChangeReason, changeReason } from "#/features/organization/rights.schema";
import { applySaveError, type SaveTexts } from "#/features/organization/save-error";
import { type ReasonForm, reasonForm } from "../account.schema";

export type PersonAction = {
    /** The question. It names the person (DS-W04). */
    title: string;
    effect: string;
    icon: LucideIcon;
    verb: string;
    texts: SaveTexts & { busy: string; done: string };
    /** A change of rights in the Group mode (BR18). */
    needsReason?: boolean;
    run: (reason: ChangeReason | undefined) => Promise<unknown>;
    onDone?: () => void;
};
type Props = { action: PersonAction; refresh: () => void; onClose: () => void };

const NO_FIELD = z.object({ reason: z.string() });
const LABELS = { reason: "Alasan" };

/** Asks before a person loses access (FF08, DS-O06). It stays open until the answer, so a refusal shows here. */
export function ActionDialog({ action, refresh, onClose }: Props) {
    const { title, effect, icon, verb, texts, needsReason = false, run, onDone } = action;
    const schema = needsReason ? reasonForm : NO_FIELD;
    const form = useForm<ReasonForm>({
        resolver: zodResolver(schema),
        mode: "onTouched",
        defaultValues: { reason: "" },
    });
    const act = useMutation({
        mutationFn: async ({ reason }: ReasonForm) => {
            await run(needsReason ? changeReason.parse(reason) : undefined);
        },
        onSuccess: () => {
            toast.success(texts.done);
            onDone?.();
            onClose();
        },
        onError: (cause) => applySaveError(form, cause, texts),
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: act, schema, labels: LABELS, edit: false });
    const failed = form.formState.errors.root?.server;
    return (
        <FormDialog
            title={title}
            icon={icon}
            description={effect}
            busy={state.busy}
            onClose={onClose}
            onSubmit={form.handleSubmit((values) => act.mutateAsync(values).catch(() => {}))}
            footer={
                <>
                    <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                    <SubmitButton
                        {...state}
                        texts={{ ...SUBMIT_TEXT, busy: texts.busy }}
                        icon={icon}
                        variant="destructive"
                        secondary={
                            <Button variant="outline" disabled={state.busy} onClick={onClose}>
                                <X aria-hidden />
                                Batal
                            </Button>
                        }
                    >
                        {verb}
                    </SubmitButton>
                </>
            }
        >
            {needsReason && (
                <SelectField
                    control={form.control}
                    name="reason"
                    label={LABELS.reason}
                    placeholder="Pilih alasan"
                    options={REASON_OPTIONS}
                    disabled={state.busy}
                    required
                />
            )}
        </FormDialog>
    );
}
