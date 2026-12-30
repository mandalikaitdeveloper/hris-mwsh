import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { DiscardDialog, FormAlert } from "@hris/ui/form-parts";
import { Sheet } from "@hris/ui/overlay";
import { TextField } from "@hris/ui/text-field";
import type { ActiveContext } from "@hris/web-core/active-context";
import { applyFormError } from "@hris/web-core/form-error";
import { UI_TEXT } from "@hris/web-core/messages";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { useRefresh } from "#/features/session/use-refresh";
import { createDivisionFn, updateDivisionFn } from "../division.functions";
import { DIVISION_ERRORS, DIVISION_TEXT } from "../division.labels";
import { divisionQueries } from "../division.queries";
import { type DivisionForm as Values, divisionForm } from "../division.schema";
import type { DivisionRow } from "../division.server";

type Props = { context: ActiveContext; division?: DivisionRow; onClose: () => void };

/** The parent mounts it to open it, so `division` is the row that the user saw at that moment. */
export function DivisionForm({ context, division, onClose }: Props) {
    const refresh = useRefresh();
    const [base, setBase] = useState(division);
    const [afterDiscard, setAfterDiscard] = useState<{ run: () => void }>();
    const form = useForm({ resolver: zodResolver(divisionForm), defaultValues: { name: division?.name ?? "" } });
    const { errors, isDirty } = form.formState;

    const save = useMutation({
        mutationFn: (body: Values) =>
            base
                ? updateDivisionFn({ data: { context, id: base.id, body: { ...body, version: base.version } } })
                : createDivisionFn({ data: { context, body } }),
        onSuccess: () => {
            toast.success(DIVISION_TEXT.saved);
            refresh(divisionQueries.all(context));
            onClose();
        },
        onError: (cause) => applyFormError(form, cause, DIVISION_ERRORS),
    });

    // An open form watches its record. The draft stays until the user presses "Muat Ulang" (FD11, DS-M09).
    const watched = useQuery({
        ...divisionQueries.detail(context, base?.id ?? ""),
        enabled: base !== undefined,
        refetchInterval: 60_000,
    });
    const newer = base && watched.data && watched.data.version > base.version ? watched.data : undefined;

    const askFirst = (run: () => void) => (isDirty ? setAfterDiscard({ run }) : run());
    const close = () => {
        if (!save.isPending) askFirst(onClose);
    };
    const reload = (row: DivisionRow) => {
        setBase(row);
        form.reset({ name: row.name });
    };

    return (
        <Sheet open onOpenChange={close} title={base ? "Ubah Divisi" : "Tambah Divisi"}>
            <form
                noValidate
                method="post" // a submit before hydration must not put the values into the URL
                onSubmit={form.handleSubmit((body) => save.mutateAsync(body).catch(() => {}))}
                className="flex flex-col gap-4"
            >
                {newer && (
                    <Alert tone="info">
                        {UI_TEXT.changedElsewhere}
                        <Button variant="outline" onClick={() => askFirst(() => reload(newer))}>
                            Muat Ulang
                        </Button>
                    </Alert>
                )}
                <TextField control={form.control} name="name" label="Nama Divisi" required />
                <FormAlert>{errors.root?.server?.message}</FormAlert>
                <div className="flex justify-end gap-2">
                    <Button variant="outline" onClick={close} disabled={save.isPending}>
                        Batal
                    </Button>
                    <Button type="submit" variant="success" disabled={save.isPending}>
                        {save.isPending ? "Menyimpan..." : "Simpan"}
                    </Button>
                </div>
            </form>
            <DiscardDialog
                open={afterDiscard !== undefined}
                onCancel={() => setAfterDiscard(undefined)}
                onDiscard={() => {
                    setAfterDiscard(undefined);
                    afterDiscard?.run();
                }}
            />
        </Sheet>
    );
}
