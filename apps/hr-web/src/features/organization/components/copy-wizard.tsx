import { zodResolver } from "@hookform/resolvers/zod";
import { Stepper } from "@hris/ui/stepper";
import { group } from "@hris/web-core/active-context";
import { AppError, errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useRights } from "#/components/layout/use-rights";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { useRefresh } from "#/features/session/use-refresh";
import { copyStructureFn, previewCopyFn } from "../copy.functions";
import { COPY_ERRORS, COPY_TEXT } from "../copy.labels";
import { companiesForm, type CopyChoice, type CopyCompanies } from "../copy.schema";
import type { CopyPreview } from "../copy.server";
import { structureLink } from "../organization.mode";
import { organizationQueries, structureKeys } from "../organization.queries";
import type { CompanySearch } from "../organization.schema";
import { changeReason } from "../rights.schema";
import { saveErrorText } from "../save-error";
import { CopyCompaniesStep } from "./copy-companies-step";
import { PageHeader } from "./page-header";

/** The later steps. They load with the first check, so the page starts small and no step waits (FA16). */
const loadSteps = async () => {
    const [{ CopyCheckStep }, { CopySummaryStep }] = await Promise.all([
        import("./copy-check-step"),
        import("./copy-summary-step"),
    ]);
    return { CopyCheckStep, CopySummaryStep };
};
type Steps = Awaited<ReturnType<typeof loadSteps>>;

/** One answer of the check: what the person sees, and what the copy names by its fingerprint. */
export type Checked = { companies: CopyCompanies; sourceName: string; targetName: string; preview: CopyPreview };

const context = { kind: "group" } as const;

/** Three steps: choose, check, and a summary that runs the copy (DS-F05, BR14). `company` is the target. */
export function CopyWizard({ search }: { search: CompanySearch }) {
    const [checked, setChecked] = useState<Checked>();
    const [steps, setSteps] = useState<Steps>();
    const [choice, setChoice] = useState<CopyChoice>();
    const queryClient = useQueryClient();
    const navigate = useNavigate();
    const refreshKeys = useRefresh();
    const { rights } = useRights(group);
    const mayGrant =
        rights !== undefined && can(rights, "PUT /hr/group/companies/{company_id}/organization/roles/{id}/keys");
    const form = useForm<CopyCompanies>({
        resolver: zodResolver(companiesForm),
        mode: "onTouched",
        defaultValues: { source_company_id: "", target_company_id: search.company ?? "" },
    });
    const unsaved = useUnsaved(form.formState.isDirty || checked !== undefined);

    const check = useMutation({
        mutationFn: async (companies: CopyCompanies): Promise<{ answer: Checked; parts: Steps }> => {
            const nameOf = async (id: string) => {
                const [found] = await queryClient.query(organizationQueries.company(id));
                return found?.label ?? "";
            };
            const [preview, sourceName, targetName, parts] = await Promise.all([
                previewCopyFn({ data: { context, body: companies } }),
                nameOf(companies.source_company_id),
                nameOf(companies.target_company_id),
                loadSteps(),
            ]);
            return { answer: { companies, sourceName, targetName, preview }, parts };
        },
        onSuccess: ({ answer, parts }) => {
            setSteps(parts);
            setChecked(answer);
            copy.reset();
            // Another source has other rights, so the person confirms them again (BR14).
            setChoice(undefined);
        },
    });
    const copy = useMutation({
        mutationFn: ({ companies, preview, include_keys, reason }: Checked & CopyChoice) =>
            copyStructureFn({
                data: {
                    context,
                    body: {
                        ...companies,
                        fingerprint: preview.fingerprint,
                        include_keys,
                        ...(include_keys && { reason: changeReason.parse(reason) }),
                    },
                },
            }),
        onSuccess: (_, { companies }) => {
            unsaved.done();
            toast.success(COPY_TEXT.done);
            void navigate(structureLink({ mode: "group", companyId: companies.target_company_id }));
        },
        onSettled: (_, __, { companies }) => refreshKeys(...structureKeys(companies.target_company_id)),
    });
    const toCompanies = () => {
        check.reset(); // the same choice may be checked again
        setChecked(undefined);
    };
    const checkAgain = () => {
        if (checked) check.mutate(checked.companies);
    };
    const current = !checked ? 0 : !choice ? 1 : 2;
    return (
        <div className="flex w-full flex-col gap-5">
            <PageHeader title={COPY_TEXT.title} hint={COPY_TEXT.hint} />
            <Stepper label={COPY_TEXT.title} steps={[...COPY_TEXT.steps]} current={current} />
            {!checked && <CopyCompaniesStep form={form} check={check} />}
            {steps && checked && !choice && (
                <steps.CopyCheckStep
                    key={checked.preview.fingerprint}
                    checked={checked}
                    mayGrant={mayGrant}
                    onBack={toCompanies}
                    onNext={setChoice}
                />
            )}
            {steps && checked && choice && (
                <steps.CopySummaryStep
                    checked={checked}
                    choice={choice}
                    copying={copy.isPending || copy.isSuccess}
                    checking={check.isPending}
                    message={
                        check.error
                            ? errorText(check.error) // a check changes nothing, so it is never uncertain
                            : copy.error
                              ? saveErrorText(copy.error, { uncertain: COPY_TEXT.uncertain, errors: COPY_ERRORS })
                              : undefined
                    }
                    outdated={copy.error instanceof AppError && copy.error.code === "stale_version"}
                    onBack={() => {
                        copy.reset();
                        setChoice(undefined);
                    }}
                    onCopy={() => copy.mutate({ ...checked, ...choice })}
                    onCheckAgain={checkAgain}
                />
            )}
            {unsaved.dialog}
        </div>
    );
}
