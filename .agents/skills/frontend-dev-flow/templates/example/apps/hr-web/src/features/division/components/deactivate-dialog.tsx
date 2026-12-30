import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-parts";
import { AlertDialog } from "@hris/ui/overlay";
import { TextField } from "@hris/ui/text-field";
import type { ActiveContext } from "@hris/web-core/active-context";
import { isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { useRefresh } from "#/features/session/use-refresh";
import { deactivateDivisionFn } from "../division.functions";
import { DIVISION_TEXT } from "../division.labels";
import { divisionQueries } from "../division.queries";
import { deactivateForm } from "../division.schema";
import type { DivisionRow } from "../division.server";

type Props = { context: ActiveContext; division: DivisionRow; onClose: () => void };

/** A status change (S11): one key per opened dialog, and an uncertain outcome when the answer is lost. */
export function DeactivateDialog({ context, division, onClose }: Props) {
    const refresh = useRefresh();
    const [idempotencyKey] = useState(() => crypto.randomUUID());
    const form = useForm({ resolver: zodResolver(deactivateForm), defaultValues: { reason: "" } });
    const close = () => {
        refresh(divisionQueries.all(context));
        onClose();
    };
    const deactivate = useMutation({
        mutationFn: ({ reason }: { reason: string }) =>
            deactivateDivisionFn({
                data: { context, id: division.id, body: { reason, version: division.version }, idempotencyKey },
            }),
        onSuccess: () => {
            toast.success(DIVISION_TEXT.deactivated);
            close();
        },
        onError: (cause) => {
            if (!isUncertain(cause)) applyFormError(form, cause);
        },
    });
    const uncertain = deactivate.isError && isUncertain(deactivate.error);
    const message = form.formState.errors.root?.server?.message;
    return (
        <AlertDialog open title={DIVISION_TEXT.deactivate(division.name)} onOpenChange={(open) => !open && close()}>
            <form
                noValidate
                method="post"
                onSubmit={form.handleSubmit((body) => deactivate.mutateAsync(body).catch(() => {}))}
                className="flex flex-col gap-4"
            >
                <p className="text-sm">{DIVISION_TEXT.deactivateEffect}</p>
                {/* A retry sends the same key, so its body must not change (DS-M07). */}
                <TextField control={form.control} name="reason" label="Alasan" required readOnly={uncertain} />
                <FormAlert>
                    {uncertain ? UI_TEXT.uncertain : message}
                </FormAlert>
                <div className="flex justify-end gap-2">
                    <Button variant="outline" onClick={close} disabled={deactivate.isPending}>
                        {uncertain ? "Periksa Data" : "Batal"}
                    </Button>
                    <Button type="submit" variant="destructive" disabled={deactivate.isPending}>
                        {uncertain ? "Kirim Ulang" : "Nonaktifkan"}
                    </Button>
                </div>
            </form>
        </AlertDialog>
    );
}
