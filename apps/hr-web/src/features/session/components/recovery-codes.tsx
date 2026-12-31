import { ArrowRight, Download, KeyRound } from "lucide-react";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { CheckboxField } from "@hris/ui/checkbox-field";
import { useEffect } from "react";
import { useForm, useWatch } from "react-hook-form";
import { z } from "zod";
import { FACTOR_TEXT } from "../second-factor.labels";
import { CopyButton } from "./copy-button";
import { PageTitle } from "./page-title";

const form = z.object({ saved: z.boolean().refine(Boolean, FACTOR_TEXT.savedMissing) });

/** The name of the person stays out of the file: it may land in a shared folder. */
function download(appName: string, codes: string[]) {
    const text = [appName, ...codes, FACTOR_TEXT.codesUse, ""].join("\n");
    const url = URL.createObjectURL(new Blob([text], { type: "text/plain;charset=utf-8" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = FACTOR_TEXT.fileName;
    link.click();
    URL.revokeObjectURL(url);
}

type Props = { appName: string; codes: string[]; onDone: () => void };

/** The codes show once (BR39). They live in the state of the page that renders this, and nowhere else. */
export function RecoveryCodes({ appName, codes, onDone }: Props) {
    const { control, handleSubmit } = useForm({ resolver: zodResolver(form), defaultValues: { saved: false } });
    const saved = useWatch({ control, name: "saved" });
    useEffect(() => {
        if (saved) return;
        const ask = (event: BeforeUnloadEvent) => event.preventDefault();
        window.addEventListener("beforeunload", ask);
        return () => window.removeEventListener("beforeunload", ask);
    }, [saved]);
    return (
        <>
            <PageTitle key="codes" icon={KeyRound}>
                {FACTOR_TEXT.codesTitle}
            </PageTitle>
            <p className="text-body">
                {FACTOR_TEXT.codesUse} {FACTOR_TEXT.codesOnce}
            </p>
            <ul className="grid gap-1 rounded-md bg-muted p-3 font-mono text-body tabular-nums sm:grid-cols-2">
                {codes.map((code) => (
                    <li key={code}>{code}</li>
                ))}
            </ul>
            <div className="flex flex-wrap items-center gap-2">
                <CopyButton text={codes.join("\n")} done={FACTOR_TEXT.codesCopied} />
                <Button variant="outline" size="sm" onClick={() => download(appName, codes)}>
                    <Download aria-hidden />
                    Unduh
                </Button>
            </div>
            <form noValidate method="post" className="flex flex-col gap-4" onSubmit={handleSubmit(onDone)}>
                <CheckboxField control={control} name="saved" label={FACTOR_TEXT.saved} />
                <Button type="submit">
                    Lanjut
                    <ArrowRight aria-hidden />
                </Button>
            </form>
        </>
    );
}
