import { AlertDialog } from "@hris/ui/alert-dialog";
import { Button } from "@hris/ui/button";
import { RadioGroup } from "@hris/ui/radio-group";
import type { ActiveContext } from "@hris/web-core/active-context";
import { formatNumber } from "@hris/web-core/format";
import { LoaderCircle, Upload } from "lucide-react";
import { useState } from "react";
import { IMPORT_TEXT } from "../import.labels";
import { existingChoice, type Existing } from "../import.schema";
import type { ImportCompany } from "../import.server";

export type Choice = { existing: Existing; onExisting: (existing: Existing) => void };

/** "Lewati" or "Perbarui". It hides without a stored Location of the same code. */
export function ExistingChoice({ existing, onExisting }: Choice) {
    return (
        <div className="flex flex-col gap-1">
            <RadioGroup
                label={IMPORT_TEXT.choiceName}
                value={existing}
                onChange={(value) => onExisting(existingChoice.parse(value))}
                options={[
                    { value: "skip", label: IMPORT_TEXT.skip },
                    { value: "update", label: IMPORT_TEXT.update },
                ]}
                className="flex-col"
            />
            <p className="text-help text-muted-foreground">{IMPORT_TEXT.updateHelp}</p>
        </div>
    );
}

type Props = {
    context: ActiveContext;
    /** The Companies that the start reaches. The Group mode names them first (DS-HR05). */
    companies: ImportCompany[];
    rows: number;
    locked: boolean;
    busy: boolean;
    onStart: () => void;
};

export function StartButton({ context, companies, rows, locked, busy, onStart }: Props) {
    const [asking, setAsking] = useState(false);
    const inGroup = context.kind === "group";
    return (
        <>
            <Button disabled={locked || busy} onClick={() => (inGroup ? setAsking(true) : onStart())}>
                {busy ? <LoaderCircle aria-hidden className="motion-safe:animate-spin" /> : <Upload aria-hidden />}
                {/* No row to import: a locked file can have none, and "Impor 0 Baris" says nothing. */}
                {rows === 0 ? IMPORT_TEXT.confirm : IMPORT_TEXT.submit(formatNumber(rows))}
            </Button>
            {inGroup && (
                <AlertDialog
                    open={asking}
                    onOpenChange={setAsking}
                    icon={Upload}
                    title={IMPORT_TEXT.confirmTitle(formatNumber(companies.length))}
                    description={companies.map(({ name }) => name).join(", ")}
                    secondary={<Button variant="outline">{IMPORT_TEXT.cancel}</Button>}
                    primary={<Button onClick={onStart}>{IMPORT_TEXT.confirm}</Button>}
                />
            )}
        </>
    );
}
