import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { FormDialog } from "@hris/ui/form-dialog";
import { SubmitButton } from "@hris/ui/submit-button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { useMutation } from "@tanstack/react-query";
import { Trash2, X } from "lucide-react";
import { toast } from "@hris/ui/toaster";
import { COMPANY_TEXT } from "../company.labels";
import { removeLogo } from "../company.logo";
import type { CompanyRecord } from "../company.server";
import { useRefreshCompanies } from "./use-refresh-companies";

type Props = { context: ActiveContext; company: CompanyRecord; onClose: () => void; onRemoved: () => void };

const BUTTON = { busy: COMPANY_TEXT.logoRemoving, empty: "", wrong: "", unchanged: "" };

/** Asks before the removal (FF08, DS-O06). It stays open until the answer. A repeat removes nothing twice. */
export function CompanyLogoRemoval({ context, company, onClose, onRemoved }: Props) {
    const refresh = useRefreshCompanies(context);
    const removal = useMutation({
        mutationFn: () => removeLogo(context, company.id),
        onSuccess: () => {
            toast.success(COMPANY_TEXT.logoRemoved);
            onRemoved();
            onClose();
        },
        onSettled: refresh,
    });
    const busy = removal.isPending;
    return (
        <FormDialog
            title={COMPANY_TEXT.removeLogo(company.name)}
            icon={Trash2}
            description={COMPANY_TEXT.removeLogoEffect}
            busy={busy}
            onClose={onClose}
            onSubmit={(event) => {
                event.preventDefault();
                if (!busy) removal.mutate();
            }}
            footer={
                <>
                    <FormAlert>{removal.error && errorText(removal.error)}</FormAlert>
                    <SubmitButton
                        blocked={busy}
                        busy={busy}
                        unchanged={false}
                        empty={[]}
                        wrong={[]}
                        texts={BUTTON}
                        icon={Trash2}
                        variant="destructive"
                        secondary={
                            <Button variant="outline" disabled={busy} onClick={onClose}>
                                <X aria-hidden />
                                Batal
                            </Button>
                        }
                    >
                        Hapus
                    </SubmitButton>
                </>
            }
        >
            {null}
        </FormDialog>
    );
}
