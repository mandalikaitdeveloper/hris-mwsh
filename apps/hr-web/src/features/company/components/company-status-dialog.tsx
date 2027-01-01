import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormDialog } from "@hris/ui/form-dialog";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SelectField } from "@hris/ui/select-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { group } from "@hris/web-core/active-context";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { X } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { type ReasonForm, reasonForm } from "../company.schema";
import type { CompanyRecord } from "../company.server";
import { statusAction } from "./status-action";
import { useRefreshCompanies } from "./use-refresh-companies";

type Props = { company: CompanyRecord; onClose: () => void; onChanged: (company: CompanyRecord) => void };

/** A repeat after a lost answer changes nothing twice: the API checks the status and the version (D12). */
export function CompanyStatusDialog({ company, onClose, onChanged }: Props) {
    const action = statusAction(company);
    const refresh = useRefreshCompanies(group);
    const form = useForm<ReasonForm>({
        resolver: zodResolver(reasonForm),
        mode: "onTouched",
        defaultValues: { reason: "" },
    });
    const change = useMutation({
        mutationFn: ({ reason }: ReasonForm) => action.send(company, reason),
        onSuccess: (saved) => {
            toast.success(action.done);
            onChanged(saved);
            onClose();
        },
        onError: (cause) => applyFormError(form, cause),
        // Also after a failure: the status may be another one than this page shows.
        onSettled: refresh,
    });
    const labels = { reason: "Alasan" };
    const state = useSubmitState({ form, mutation: change, schema: reasonForm, labels, edit: false });
    const failed = form.formState.errors.root?.server;
    return (
        <FormDialog
            title={action.title(company.name)}
            icon={action.icon}
            description={action.effect}
            busy={state.busy}
            onClose={onClose}
            onSubmit={form.handleSubmit((values) => change.mutateAsync(values).catch(() => {}))}
            footer={
                <>
                    <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                    <SubmitButton
                        {...state}
                        texts={SUBMIT_TEXT}
                        icon={action.icon}
                        variant={action.variant}
                        secondary={
                            <Button variant="outline" disabled={state.busy} onClick={onClose}>
                                <X aria-hidden />
                                Batal
                            </Button>
                        }
                    >
                        {action.verb}
                    </SubmitButton>
                </>
            }
        >
            <SelectField
                control={form.control}
                name="reason"
                label={labels.reason}
                placeholder="Pilih alasan"
                options={action.reasons}
                disabled={state.busy}
                required
            />
        </FormDialog>
    );
}
