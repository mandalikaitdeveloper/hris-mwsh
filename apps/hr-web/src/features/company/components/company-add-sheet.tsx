import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormSheet } from "@hris/ui/form-sheet";
import { offlineIcon } from "@hris/ui/offline-icon";
import { SubmitButton } from "@hris/ui/submit-button";
import { group } from "@hris/web-core/active-context";
import { isUncertain } from "@hris/web-core/app-error";
import { applyFormError } from "@hris/web-core/form-error";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Building2, Plus, X } from "lucide-react";
import { useForm } from "react-hook-form";
import { toast } from "@hris/ui/toaster";
import { useUnsaved } from "#/components/layout/use-unsaved";
import { addCompanyFn } from "../company.functions";
import { COMPANY_ERRORS, COMPANY_TEXT } from "../company.labels";
import { type CompanyForm, companyForm } from "../company.schema";
import { CompanyFields, FIELD_LABELS } from "./company-fields";
import { useRefreshCompanies } from "./use-refresh-companies";

/** The logo is a second step on the detail page, so a failed upload loses nothing (BR9). */
export function CompanyAddSheet({ onClose }: { onClose: () => void }) {
    const navigate = useNavigate();
    const refresh = useRefreshCompanies(group);
    const form = useForm<CompanyForm>({
        resolver: zodResolver(companyForm),
        mode: "onTouched",
        defaultValues: { code: "", name: "", address: "", phone: "", email: "" },
    });
    const unsaved = useUnsaved(form.formState.isDirty);
    const add = useMutation({
        mutationFn: (body: CompanyForm) => addCompanyFn({ data: { context: group, body } }),
        onSuccess: ({ id }) => {
            unsaved.done();
            toast.success(COMPANY_TEXT.saved);
            refresh();
            void navigate({ to: "/group/companies/$companyId", params: { companyId: id } });
        },
        onError: (cause) => {
            if (!isUncertain(cause)) return applyFormError(form, cause, COMPANY_ERRORS);
            refresh(); // the list may hold the new Company already
            form.setError("root.server", { type: "no_connection", message: COMPANY_TEXT.uncertain });
        },
    });
    const state = useSubmitState({ form, mutation: add, schema: companyForm, labels: FIELD_LABELS, edit: false });
    const close = () => unsaved.askFirst(onClose);
    const failed = form.formState.errors.root?.server;
    return (
        <>
            <FormSheet
                title="Tambah Perusahaan"
                icon={Building2}
                busy={state.busy}
                onClose={close}
                onSubmit={form.handleSubmit((body) => add.mutateAsync(body).catch(() => {}))}
                footer={
                    <>
                        <FormAlert icon={offlineIcon(failed)}>{failed?.message}</FormAlert>
                        <SubmitButton
                            {...state}
                            texts={SUBMIT_TEXT}
                            icon={Plus}
                            secondary={
                                <Button variant="outline" disabled={state.busy} onClick={close}>
                                    <X aria-hidden />
                                    Batal
                                </Button>
                            }
                        >
                            Tambah
                        </SubmitButton>
                    </>
                }
            >
                <CompanyFields control={form.control} withCode readOnly={state.busy} />
            </FormSheet>
            {unsaved.dialog}
        </>
    );
}
