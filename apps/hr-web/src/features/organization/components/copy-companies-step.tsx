import { Button } from "@hris/ui/button";
import { ComboboxField } from "@hris/ui/combobox-field";
import { FormAlert } from "@hris/ui/form-alert";
import { SubmitButton } from "@hris/ui/submit-button";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { type UseMutationResult, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ArrowRight, X } from "lucide-react";
import type { UseFormReturn } from "react-hook-form";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { COPY_ERRORS } from "../copy.labels";
import { companiesForm, type CopyCompanies } from "../copy.schema";
import { organizationQueries } from "../organization.queries";
import type { Checked } from "./copy-wizard";
import { useCompanySearch } from "./use-company-search";

type Props = {
    form: UseFormReturn<CopyCompanies, unknown, CopyCompanies>;
    check: UseMutationResult<Checked, Error, CopyCompanies>;
};

const LABELS = { source_company_id: "Dari", target_company_id: "Ke" };

/** Step 1: from which Company to which. */
export function CopyCompaniesStep({ form, check }: Props) {
    const state = useSubmitState({ form, mutation: check, schema: companiesForm, labels: LABELS, edit: false });
    const failed = form.formState.errors.root?.server;
    return (
        <form
            noValidate
            method="post" // a submit before the hydration must not put the values into the URL
            onSubmit={form.handleSubmit((companies) =>
                check.mutateAsync(companies).catch((cause: unknown) => applyFormError(form, cause, COPY_ERRORS)),
            )}
            className="flex flex-col gap-4 rounded-md border border-border bg-card p-4"
        >
            <div className="grid gap-4 md:grid-cols-2">
                <CompanyField form={form} name="source_company_id" busy={state.busy} />
                <CompanyField form={form} name="target_company_id" busy={state.busy} />
            </div>
            <FormAlert>{failed?.message}</FormAlert>
            <SubmitButton
                {...state}
                texts={{ ...SUBMIT_TEXT, busy: "Memeriksa..." }}
                icon={ArrowRight}
                iconAfter
                secondary={
                    <Button asChild variant="outline">
                        <Link
                            to="/group/organization"
                            search={{ company: form.getValues("target_company_id") || undefined }}
                        >
                            <X aria-hidden />
                            Batal
                        </Link>
                    </Button>
                }
            >
                Lanjut
            </SubmitButton>
        </form>
    );
}

type FieldProps = Pick<Props, "form"> & { name: keyof CopyCompanies; busy: boolean };

function CompanyField({ form, name, busy }: FieldProps) {
    const chosen = form.getValues(name);
    const named = useQuery({ ...organizationQueries.company(chosen), enabled: chosen !== "" });
    const choice = useCompanySearch(named.data?.[0]);
    return (
        <ComboboxField
            control={form.control}
            name={name}
            label={LABELS[name]}
            searchLabel="Cari perusahaan"
            placeholder="Pilih perusahaan"
            emptyText={COMPANY_TEXT.noMatch}
            options={choice.options}
            onSearch={choice.onSearch}
            busy={choice.busy}
            disabled={busy}
            required
        />
    );
}
