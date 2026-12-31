import { CheckboxField } from "@hris/ui/checkbox-field";
import { RadioGroup } from "@hris/ui/radio-group";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@hris/ui/table";
import { type ReactNode, useId } from "react";
import { type UseFormReturn, useWatch } from "react-hook-form";
import type { RightsModule } from "../organization.server";
import { chooseLevel, levelChoices, levelOf, toggleOpen } from "../rights";
import { RIGHTS_TEXT } from "../rights.labels";
import type { RightsForm } from "../rights.schema";

const LEVEL_COLUMN = "Tingkat Akses";

function ModuleTable({ children }: { children: ReactNode }) {
    return (
        <Table label="Hak Akses">
            <TableHeader>
                <TableRow>
                    <TableHead>Modul</TableHead>
                    <TableHead>{LEVEL_COLUMN}</TableHead>
                    <TableHead>Hak Khusus</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>{children}</TableBody>
        </Table>
    );
}

const moduleCell = "align-top text-sm font-bold wrap-anywhere";

/** The rights as text: the own role, the system role, and a reader (BR8, DS-O03). */
export function RightsText({ modules, keys }: { modules: RightsModule[]; keys: string[] }) {
    const rights = Object.fromEntries(keys.map((key) => [key, true]));
    return (
        <ModuleTable>
            {modules.map((module) => {
                const level = levelOf(module, rights);
                const actions = module.actions.filter(({ key }) => rights[key]);
                return (
                    <TableRow key={module.label}>
                        <TableCell className={moduleCell}>{module.label}</TableCell>
                        <TableCell>{module.levels.find(({ key }) => key === level)?.label ?? "Tidak Ada"}</TableCell>
                        <TableCell>{actions.map(({ label }) => label).join(", ") || "—"}</TableCell>
                    </TableRow>
                );
            })}
        </ModuleTable>
    );
}

type FieldsProps = { modules: RightsModule[]; form: UseFormReturn<RightsForm, unknown, RightsForm>; busy: boolean };

export function RightsFields({ modules, form, busy }: FieldsProps) {
    return (
        <ModuleTable>
            {modules.map((module) => (
                <ModuleRow key={module.label} module={module} form={form} busy={busy} />
            ))}
        </ModuleTable>
    );
}

function ModuleRow({ module, form, busy }: Omit<FieldsProps, "modules"> & { module: RightsModule }) {
    const id = useId();
    const rights = useWatch({ control: form.control, name: "rights" });
    const levels = levelChoices(module, rights);
    const locked = levels.some(({ disabled }) => disabled);
    const helps = module.levels.filter(({ help }) => help);
    const choose = (level: string) => {
        for (const [key, value] of Object.entries(chooseLevel(module, rights, level)))
            if (value !== rights[key]) form.setValue(`rights.${key}`, value, { shouldDirty: true });
    };
    return (
        <TableRow>
            <TableCell className={moduleCell}>{module.label}</TableCell>
            <TableCell className="align-top">
                <RadioGroup
                    label={`${LEVEL_COLUMN} ${module.label}`}
                    aria-describedby={helps.length > 0 || locked ? id : undefined}
                    value={levelOf(module, rights)}
                    onChange={choose}
                    options={levels}
                    disabled={busy}
                />
                <div id={id} className="flex flex-col text-help text-muted-foreground">
                    {helps.map(({ key, label, help }) => (
                        <p key={key}>{`${label}: ${help}`}</p>
                    ))}
                    {locked && <p>{RIGHTS_TEXT.notYours}</p>}
                </div>
            </TableCell>
            <TableCell className="align-top">
                <div className="flex flex-col gap-2">
                    {module.actions.map(({ key, label, help }) => {
                        const open = toggleOpen(module, rights, key);
                        return (
                            <CheckboxField
                                key={key}
                                control={form.control}
                                name={`rights.${key}`}
                                label={label}
                                help={[help, !open && RIGHTS_TEXT.notYours].filter(Boolean).join(" ") || undefined}
                                disabled={busy || !open}
                            />
                        );
                    })}
                    {module.actions.length === 0 && <span aria-hidden>—</span>}
                </div>
            </TableCell>
        </TableRow>
    );
}
