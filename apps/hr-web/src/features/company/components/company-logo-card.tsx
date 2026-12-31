import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import type { ActiveContext } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useMutation } from "@tanstack/react-query";
import { ImageUp, LoaderCircle, RotateCcw, Trash2 } from "lucide-react";
import { lazy, Suspense, useEffect, useId, useRef, useState } from "react";
import { toast } from "@hris/ui/toaster";
import { useRights } from "#/components/layout/use-rights";
import { COMPANY_TEXT, LOGO_KINDS } from "../company.labels";
import { logoProblem, uploadLogo } from "../company.logo";
import type { CompanyRecord } from "../company.server";
import { CompanyLogo } from "./company-logo";
import { useRefreshCompanies } from "./use-refresh-companies";

const CompanyLogoRemoval = lazy(() =>
    import("./company-logo-removal").then((part) => ({ default: part.CompanyLogoRemoval })),
);

const START = "POST /hr/group/companies/{company_id}/logo/uploads";
const START_OWN = "POST /hr/company/logo/uploads";

type Props = { context: ActiveContext; company: CompanyRecord };

/** A step of its own beside the form: it keeps the version, so a draft stays (BR9). */
export function CompanyLogoCard({ context, company }: Props) {
    const inGroup = context.kind === "group";
    const { rights } = useRights(context);
    const refresh = useRefreshCompanies(context);
    const help = useId();
    const section = useRef<HTMLElement>(null);
    const input = useRef<HTMLInputElement>(null);
    const [removing, setRemoving] = useState(false);
    const [removed, setRemoved] = useState(false);
    const upload = useMutation({
        mutationFn: (file: File) => uploadLogo(context, company.id, file),
        onSuccess: () => {
            toast.success(COMPANY_TEXT.logoSaved);
        },
        // Also after a failure: a completion without an answer may have saved the logo.
        onSettled: refresh,
    });

    // The button that opened the dialog goes away with the logo, so the focus gets another place (DS-A07).
    const gone = removed && company.logo_url === null;
    useEffect(() => {
        if (gone) section.current?.focus();
    }, [gone]);

    if (!rights || !can(rights, inGroup ? START : START_OWN)) return null;
    const send = (file: File) => {
        setRemoved(false);
        section.current?.focus(); // the pressed button goes away or is disabled while the file is on its way
        upload.mutate(file);
    };
    const busy = upload.isPending;
    const file = upload.variables;
    const problem = upload.error && logoProblem(upload.error);
    return (
        <section
            ref={section}
            tabIndex={-1}
            aria-label="Logo"
            className="flex flex-col gap-4 rounded-md border border-border bg-card p-4 outline-none"
        >
            <div className="flex flex-wrap items-center gap-4">
                <CompanyLogo name={company.name} url={company.logo_url} className="size-16 text-title" />
                <div className="flex min-w-0 flex-col gap-2">
                    <div className="flex flex-wrap gap-2">
                        <Button
                            variant="outline"
                            disabled={busy}
                            aria-describedby={help}
                            onClick={() => input.current?.click()}
                        >
                            {busy ? (
                                <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                            ) : (
                                <ImageUp aria-hidden />
                            )}
                            {busy ? COMPANY_TEXT.logoSending : "Unggah Logo"}
                        </Button>
                        {company.logo_url !== null && (
                            <Button variant="outline" disabled={busy} onClick={() => setRemoving(true)}>
                                <Trash2 aria-hidden />
                                Hapus Logo
                            </Button>
                        )}
                    </div>
                    <p id={help} className="text-help text-muted-foreground">
                        {COMPANY_TEXT.logoHelp}
                    </p>
                </div>
            </div>
            <input
                ref={input}
                type="file"
                accept={LOGO_KINDS}
                className="hidden"
                aria-label="Unggah Logo"
                onChange={({ target }) => {
                    const chosen = target.files?.[0];
                    target.value = ""; // the same file can be chosen again
                    if (chosen) send(chosen);
                }}
            />
            {problem && (
                <FormAlert>
                    {problem.text}
                    {problem.again && file && (
                        <Button variant="outline" size="sm" onClick={() => send(file)}>
                            <RotateCcw aria-hidden />
                            Coba Lagi
                        </Button>
                    )}
                </FormAlert>
            )}
            <Suspense>
                {removing && (
                    <CompanyLogoRemoval
                        context={context}
                        company={company}
                        onClose={() => setRemoving(false)}
                        onRemoved={() => {
                            upload.reset(); // a message about an earlier file is over
                            setRemoved(true);
                        }}
                    />
                )}
            </Suspense>
        </section>
    );
}
