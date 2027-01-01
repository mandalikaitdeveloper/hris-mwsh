import { KeyRound, ShieldCheck, X } from "lucide-react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { CodeField } from "@hris/ui/code-field";
import { FormAlert } from "@hris/ui/form-alert";
import { offlineIcon } from "@hris/ui/offline-icon";
import { applyFormError } from "@hris/web-core/form-error";
import { useMutation } from "@tanstack/react-query";
import { useHydrated } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { PageTitle } from "#/components/layout/page-title";
import { newRecoveryCodesFn } from "../second-factor.functions";
import { FACTOR_TEXT, NEW_CODES_ERRORS } from "../second-factor.labels";
import { newCodesRequest, type NewCodesRequest } from "../second-factor.schema";
import { RecoveryCodes } from "./recovery-codes";

type Props = { appName: string; onDone: () => void; onCancel: () => void };

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per page, not per render (DS-A07)

export function NewCodes({ appName, onDone, onCancel }: Props) {
    const hydrated = useHydrated();
    // The codes live here only: not in the mutation cache.
    const [codes, setCodes] = useState<string[]>();
    const form = useForm<NewCodesRequest>({
        resolver: zodResolver(newCodesRequest),
        defaultValues: { code: "" },
    });
    const send = useMutation({
        mutationFn: async (data: NewCodesRequest) => {
            setCodes((await newRecoveryCodesFn({ data })).recovery_codes);
        },
        onError: (cause) => applyFormError(form, cause, NEW_CODES_ERRORS),
    });
    if (codes)
        return (
            <>
                <PageTitle key="codes" title={FACTOR_TEXT.codesTitle} titleRef={focus} />
                <RecoveryCodes appName={appName} codes={codes} onDone={onDone} />
            </>
        );
    const busy = send.isPending || send.isSuccess;
    return (
        <>
            <PageTitle title={FACTOR_TEXT.newTitle} titleRef={focus} />
            <p className="text-body">{FACTOR_TEXT.newText}</p>
            <form
                noValidate
                method="post"
                className="flex flex-col gap-4"
                onSubmit={form.handleSubmit((values) => send.mutateAsync(values).catch(() => {}))}
            >
                <CodeField control={form.control} name="code" label="Kode Verifikasi" icon={ShieldCheck} />
                <FormAlert icon={offlineIcon(form.formState.errors.root?.server)}>
                    {form.formState.errors.root?.server?.message}
                </FormAlert>
                <div className="flex justify-end gap-2">
                    <Button variant="outline" disabled={!hydrated || busy} onClick={onCancel}>
                        <X aria-hidden />
                        Batal
                    </Button>
                    <Button type="submit" disabled={!hydrated || busy}>
                        <KeyRound aria-hidden />
                        {busy ? "Memproses..." : "Buat Kode Baru"}
                    </Button>
                </div>
            </form>
        </>
    );
}
