import { zodResolver } from "@hookform/resolvers/zod";
import { Button } from "@hris/ui/button";
import { CheckboxField } from "@hris/ui/checkbox-field";
import { SelectField } from "@hris/ui/select-field";
import { SubmitButton } from "@hris/ui/submit-button";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@hris/ui/table";
import { SUBMIT_TEXT } from "@hris/web-core/messages";
import { useSubmitState } from "@hris/web-core/submit-state";
import { ArrowLeft, ArrowRight } from "lucide-react";
import { type ReactNode, useId } from "react";
import { useForm, useWatch } from "react-hook-form";
import { COPY_TEXT } from "../copy.labels";
import { choiceForm, type CopyChoice } from "../copy.schema";
import type { CopyPreview } from "../copy.server";
import { REASON_OPTIONS } from "../rights.labels";
import type { Checked } from "./copy-wizard";
import { StepTitle } from "./step-title";

type Props = {
    checked: Checked;
    /** The person may give rights in the target (BR18). */
    mayGrant: boolean;
    onBack: () => void;
    onNext: (choice: CopyChoice) => void;
};

const LABELS = { include_keys: COPY_TEXT.withRights, reason: "Alasan" };
/** This step sends nothing: its choice goes to the summary. */
const NOTHING_SENT = { isPending: false, isSuccess: false, submittedAt: 0 };

/** Step 2: what the copy adds with which rights, and what it skips (AC14). */
export function CopyCheckStep({ checked: { preview }, mayGrant, onBack, onNext }: Props) {
    const { new_divisions, new_roles, skipped } = preview;
    const nothingNew = new_divisions.length + new_roles.length === 0;
    return (
        <div className="flex flex-col gap-5">
            <StepTitle>{COPY_TEXT.steps[1]}</StepTitle>
            <Section title={COPY_TEXT.fresh} empty={nothingNew ? COPY_TEXT.nothingNew : undefined}>
                <RowsTable label={COPY_TEXT.fresh} divisions={new_divisions} roles={new_roles} />
            </Section>
            <Section
                title={COPY_TEXT.skipped}
                empty={skipped.divisions.length + skipped.roles.length === 0 ? COPY_TEXT.nothingSkipped : undefined}
            >
                <RowsTable label={COPY_TEXT.skipped} divisions={skipped.divisions} roles={skipped.roles} />
            </Section>
            {nothingNew ? (
                <div className="flex justify-end">
                    <BackButton onBack={onBack} />
                </div>
            ) : (
                <ChoiceForm mayGrant={mayGrant && new_roles.length > 0} onBack={onBack} onNext={onNext} />
            )}
        </div>
    );
}

function BackButton({ onBack }: { onBack: () => void }) {
    return (
        <Button variant="outline" onClick={onBack}>
            <ArrowLeft aria-hidden />
            Kembali
        </Button>
    );
}

function ChoiceForm({ mayGrant, onBack, onNext }: Omit<Props, "checked">) {
    const form = useForm<CopyChoice>({
        resolver: zodResolver(choiceForm),
        mode: "onTouched",
        defaultValues: { include_keys: false, reason: "" },
    });
    const withRights = useWatch({ control: form.control, name: "include_keys" });
    const state = useSubmitState({ form, mutation: NOTHING_SENT, schema: choiceForm, labels: LABELS, edit: false });
    return (
        <form
            noValidate
            method="post"
            onSubmit={form.handleSubmit(onNext)}
            className="flex flex-col gap-4 rounded-md border border-border bg-card p-4"
        >
            {mayGrant && <CheckboxField control={form.control} name="include_keys" label={LABELS.include_keys} />}
            {withRights && (
                <div className="md:w-72">
                    <SelectField
                        control={form.control}
                        name="reason"
                        label={LABELS.reason}
                        placeholder="Pilih alasan"
                        options={REASON_OPTIONS}
                        required
                    />
                </div>
            )}
            <SubmitButton
                {...state}
                texts={SUBMIT_TEXT}
                icon={ArrowRight}
                iconAfter
                secondary={<BackButton onBack={onBack} />}
            >
                Lanjut
            </SubmitButton>
        </form>
    );
}

type SectionProps = { title: string; empty: string | undefined; children: ReactNode };

function Section({ title, empty, children }: SectionProps) {
    const id = useId();
    return (
        <section aria-labelledby={id} className="flex flex-col gap-2">
            <h3 id={id} className="text-body font-bold">
                {title}
            </h3>
            {empty ? <p className="text-body text-muted-foreground">{empty}</p> : children}
        </section>
    );
}

type RowsProps = { label: string; divisions: CopyPreview["new_divisions"]; roles: CopyPreview["new_roles"] };

function RowsTable({ label, divisions, roles }: RowsProps) {
    return (
        <Table label={label}>
            <TableHeader>
                <TableRow>
                    <TableHead>Divisi</TableHead>
                    <TableHead>Jabatan</TableHead>
                    <TableHead>Hak Akses</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {divisions.map(({ id, name, parent_name }) => (
                    <TableRow key={id}>
                        <TableCell className="wrap-anywhere">
                            <span className="text-sm font-bold">{name}</span>
                            {/* Two Divisions may have one name below different parents (BR2). */}
                            {parent_name && <span className="block text-muted-foreground">{parent_name}</span>}
                        </TableCell>
                        <TableCell>—</TableCell>
                        <TableCell>—</TableCell>
                    </TableRow>
                ))}
                {roles.map(({ id, division_name, position_name, rights }) => (
                    <TableRow key={id}>
                        <TableCell className="wrap-anywhere">{division_name}</TableCell>
                        <TableCell className="text-sm font-bold wrap-anywhere">{position_name}</TableCell>
                        <TableCell>
                            {rights.length === 0
                                ? "—"
                                : rights.map(({ module, labels }) => (
                                      <p key={module}>{`${module}: ${labels.join(", ")}`}</p>
                                  ))}
                        </TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </Table>
    );
}
