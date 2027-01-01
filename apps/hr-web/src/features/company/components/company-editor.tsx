import { zodResolver } from "@hookform/resolvers/zod";
import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { Skeleton } from "@hris/ui/skeleton";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SubmitButton } from "@hris/ui/submit-button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT, UI_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { RotateCcw } from "lucide-react";
import { lazy, Suspense } from "react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { changeCompanyFn, changeOwnCompanyFn } from "../company.functions";
import { COMPANY_ERRORS, COMPANY_TEXT } from "../company.labels";
import { type CompanyForm, companyForm } from "../company.schema";
import type { CompanyRecord } from "../company.server";
import { CompanyFacts } from "./company-facts";
import { CompanyFields, FIELD_LABELS } from "./company-fields";
import { CompanyFrame } from "./company-frame";
import { useRefreshCompanies } from "./use-refresh-companies";

// A part of its own, so the form shows first (FA16).
const CompanyLogoCard = lazy(() => import("./company-logo-card").then((part) => ({ default: part.CompanyLogoCard })));

type Props = {
    context: ActiveContext;
    /** The record that the form opened with. Its version goes with each save (FD11). */
    base: CompanyRecord;
    /** A newer version from elsewhere. The draft stays until the person takes it (DS-M09). */
    newer: CompanyRecord | undefined;
    /** The record that the form continues with: the answer of a save, or the newer one. */
    onBase: (company: CompanyRecord) => void;
    onStatus?: () => void;
};

const toValues = ({ code, name, address, phone, email }: CompanyRecord): CompanyForm => ({
    code,
    name,
    address: address ?? "",
    phone: phone ?? "",
    email: email ?? "",
});

const send = (context: ActiveContext, { id, version }: CompanyRecord, { code, ...profile }: CompanyForm) =>
    context.kind === "group"
        ? changeCompanyFn({ data: { context, id, body: { code, ...profile, version } } })
        : changeOwnCompanyFn({ data: { context, body: { ...profile, version } } });

export function CompanyEditor({ context, base, newer, onBase, onStatus }: Props) {
    const inGroup = context.kind === "group";
    const refresh = useRefreshCompanies(context);
    const form = useForm<CompanyForm>({
        resolver: zodResolver(companyForm),
        mode: "onTouched",
        defaultValues: toValues(base),
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    const take = (company: CompanyRecord) => {
        onBase(company);
        form.reset(toValues(company));
    };
    const save = useMutation({
        mutationFn: (values: CompanyForm) => send(context, base, values),
        onSuccess: (saved) => {
            toast.success(COMPANY_TEXT.saved);
            take(saved);
        },
        onError: (cause) => applyFormError(form, cause, COMPANY_ERRORS),
        // Also after a failure: an old version, another status, or a lost answer shows as the banner (FD11).
        onSettled: refresh,
    });
    const state = useSubmitState({ form, mutation: save, schema: companyForm, labels: FIELD_LABELS, edit: true });
    const failed = form.formState.errors.root?.server;
    return (
        <CompanyFrame
            company={base}
            inGroup={inGroup}
            // The status dialog leaves this form, so a draft asks first (DS-O05).
            onStatus={
                onStatus &&
                (() =>
                    unsaved.askFirst(() => {
                        form.reset();
                        onStatus();
                    }))
            }
        >
            <div className="mb-5">
                <Suspense fallback={<Skeleton className="h-24" />}>
                    <CompanyLogoCard context={context} company={base} />
                </Suspense>
            </div>
            <form
                noValidate
                method="post" // a submit before the hydration must not put the values into the URL
                onSubmit={form.handleSubmit((values) => save.mutateAsync(values).catch(() => {}))}
                className="flex flex-col gap-4 rounded-md border border-border bg-card p-4"
            >
                {newer && (
                    <Alert tone="info">
                        {UI_TEXT.changedElsewhere}
                        <Button variant="outline" onClick={() => unsaved.askFirst(() => take(newer))}>
                            <RotateCcw aria-hidden />
                            Muat Ulang
                        </Button>
                    </Alert>
                )}
                <div className="grid gap-4 lg:grid-cols-2">
                    {!inGroup && <CompanyFacts company={base} names={["code"]} />}
                    <CompanyFields control={form.control} withCode={inGroup} readOnly={state.busy} />
                </div>
                <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                <SubmitButton {...state} texts={SUBMIT_TEXT}>
                    Simpan
                </SubmitButton>
            </form>
            {unsaved.dialog}
        </CompanyFrame>
    );
}
