import { Button } from "@hris/ui/button";
import { FormAlert } from "@hris/ui/form-alert";
import { ArrowLeft, Copy, LoaderCircle, RotateCcw } from "lucide-react";
import { COPY_TEXT } from "../copy.labels";
import type { CopyChoice } from "../copy.schema";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { CHANGE_REASONS } from "../rights.labels";
import { changeReason } from "../rights.schema";
import type { Checked } from "./copy-wizard";
import { StepTitle } from "./step-title";

type Props = {
    checked: Checked;
    choice: CopyChoice;
    copying: boolean;
    checking: boolean;
    /** What stopped the copy, or the check after it. */
    message: string | undefined;
    /** The source changed since the check, so this one cannot run any more (409 `stale_version`). */
    outdated: boolean;
    onBack: () => void;
    onCopy: () => void;
    /** Reads the source again and shows step 2. */
    onCheckAgain: () => void;
};

/** Step 3: a summary to read. Only its button runs the copy (DS-F05). */
export function CopySummaryStep(props: Props) {
    const { checked, choice, copying, checking, message, outdated, onBack, onCopy, onCheckAgain } = props;
    const { preview, sourceName, targetName } = checked;
    const { divisions, roles } = preview.skipped;
    const busy = copying || checking;
    const facts: [string, string][] = [
        ["Dari", sourceName],
        ["Ke", targetName],
        ["Divisi baru", String(preview.new_divisions.length)],
        ["Jabatan baru", String(preview.new_roles.length)],
        ["Dilewati", String(divisions.length + roles.length)],
        ["Hak akses", choice.include_keys ? COPY_TEXT.rightsGo : COPY_TEXT.rightsStay],
        ...(choice.include_keys
            ? [["Alasan", CHANGE_REASONS[changeReason.parse(choice.reason)]] as [string, string]]
            : []),
    ];
    return (
        <div className="flex flex-col gap-4 rounded-md border border-border bg-card p-4">
            <StepTitle>{COPY_TEXT.steps[2]}</StepTitle>
            {/* DS-HR05: the target is the one Company that changes. */}
            <p className="text-body">{ORGANIZATION_TEXT.scope(targetName)}</p>
            <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                {facts.map(([label, value]) => (
                    <div key={label} className="flex flex-col gap-1">
                        <dt className="text-label font-medium text-muted-foreground">{label}</dt>
                        <dd className="text-body wrap-anywhere">{value}</dd>
                    </div>
                ))}
            </dl>
            <FormAlert>{message}</FormAlert>
            <div className="flex flex-wrap justify-end gap-2">
                <Button variant="outline" disabled={busy} onClick={onBack}>
                    <ArrowLeft aria-hidden />
                    Kembali
                </Button>
                {outdated ? (
                    <Button disabled={busy} onClick={onCheckAgain}>
                        <RotateCcw aria-hidden />
                        Periksa Kembali
                    </Button>
                ) : (
                    <Button variant="success" disabled={busy} onClick={onCopy}>
                        {copying ? (
                            <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                        ) : (
                            <Copy aria-hidden />
                        )}
                        {copying ? "Menyalin..." : "Salin"}
                    </Button>
                )}
            </div>
        </div>
    );
}
