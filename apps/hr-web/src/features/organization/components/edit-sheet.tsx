import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormSheet } from "@hris/ui/form-sheet";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SubmitButton } from "@hris/ui/submit-button";
import { SUBMIT_TEXT, UI_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { type LucideIcon, Plus, RotateCcw, Save, X } from "lucide-react";
import type { ReactNode } from "react";
import type { FieldValues, UseFormReturn } from "react-hook-form";
import { toast } from "sonner";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { applySaveError, type SaveTexts } from "../save-error";

type Props<T extends FieldValues> = {
    title: string;
    icon: LucideIcon;
    /** What a Group action changes (DS-HR05). */
    scope?: string;
    form: UseFormReturn<T, unknown, T>;
    schema: Parameters<typeof useSubmitState>[0]["schema"];
    labels: Record<keyof T & string, string>;
    /** An edit of a stored record, not a new one. */
    edit: boolean;
    send: (values: T) => Promise<unknown>;
    texts: SaveTexts & { saved: string };
    refresh: () => void;
    /** The record changed elsewhere: takes the new one in place of the draft (DS-M09). */
    onReload?: () => void;
    onClose: () => void;
    children: (busy: boolean) => ReactNode;
};

/** One sheet for each short form of this feature: the question, the banner, the error, and the button. */
export function EditSheet<T extends FieldValues>(props: Props<T>) {
    const { title, icon, scope, form, schema, labels, edit, send, texts, refresh, onReload, onClose, children } = props;
    const unsaved = useUnsaved(form.formState.isDirty);
    const save = useMutation({
        mutationFn: send,
        onSuccess: () => {
            toast.success(texts.saved);
            onClose();
        },
        onError: (cause) => applySaveError(form, cause, texts),
        // Also after a failure: an old version or a lost answer shows in the new data (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema, labels, edit });
    const close = () => unsaved.askFirst(onClose);
    const failed = form.formState.errors.root?.server;
    return (
        <>
            <FormSheet
                title={title}
                icon={icon}
                description={scope}
                busy={state.busy}
                onClose={close}
                onSubmit={form.handleSubmit((values) => save.mutateAsync(values).catch(() => {}))}
                footer={
                    <>
                        <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                        <SubmitButton
                            {...state}
                            texts={SUBMIT_TEXT}
                            icon={edit ? Save : Plus}
                            secondary={
                                <Button variant="outline" disabled={state.busy} onClick={close}>
                                    <X aria-hidden />
                                    Batal
                                </Button>
                            }
                        >
                            {edit ? "Simpan" : "Tambah"}
                        </SubmitButton>
                    </>
                }
            >
                {onReload && <ChangedAlert onReload={() => unsaved.askFirst(onReload)} />}
                {children(state.busy)}
            </FormSheet>
            {unsaved.dialog}
        </>
    );
}

export function ChangedAlert({ onReload }: { onReload: () => void }) {
    return (
        <Alert tone="info">
            {UI_TEXT.changedElsewhere}
            <Button variant="outline" onClick={onReload}>
                <RotateCcw aria-hidden />
                Muat Ulang
            </Button>
        </Alert>
    );
}
