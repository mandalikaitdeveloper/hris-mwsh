import { CheckboxField } from "@hris/ui/checkbox-field";
import { LevelButtons } from "@hris/ui/level-buttons";
import { type ReactNode, useId } from "react";
import { type UseFormReturn, useWatch } from "react-hook-form";
import type { RightsModule } from "../organization.server";
import { chooseLevel, levelChoices, levelOf, toggleOpen, toRights } from "../rights";
import { RIGHTS_TEXT } from "../rights.labels";
import type { RightsForm } from "../rights.schema";
import { ModuleSection, RightsBrowser } from "./rights-browser";

const CARDS = "grid gap-2 md:grid-cols-2";

type Props = {
    modules: RightsModule[];
    form: UseFormReturn<RightsForm, unknown, RightsForm>;
    busy: boolean;
    copy: ReactNode;
};

/** The rights to change (L10). */
export function RightsFields({ modules, form, busy, copy }: Props) {
    const rights = useWatch({ control: form.control, name: "rights" });
    return (
        <RightsBrowser modules={modules} rights={rights} copy={copy}>
            {(module, actions) => (
                <ModuleChoice key={module.label} module={module} actions={actions} form={form} busy={busy} />
            )}
        </RightsBrowser>
    );
}

type ChoiceProps = Omit<Props, "modules" | "copy"> & { module: RightsModule; actions: RightsModule["actions"] };

function ModuleChoice({ module, actions, form, busy }: ChoiceProps) {
    const id = useId();
    const rights = useWatch({ control: form.control, name: "rights" });
    const levels = levelChoices(module, rights);
    const locked = levels.some(({ disabled }) => disabled);
    const helps = module.levels.filter(({ help }) => help);
    const explained = helps.length > 0 || locked;
    const choose = (level: string) => {
        for (const [key, value] of Object.entries(chooseLevel(module, rights, level)))
            if (value !== rights[key]) form.setValue(`rights.${key}`, value, { shouldDirty: true });
    };
    return (
        <ModuleSection
            label={module.label}
            level={
                <LevelButtons
                    label={RIGHTS_TEXT.level(module.label)}
                    aria-describedby={explained ? id : undefined}
                    value={levelOf(module, rights)}
                    onChange={choose}
                    options={levels}
                    disabled={busy}
                />
            }
        >
            {(explained || actions.length > 0) && (
                <>
                    {explained && (
                        <div id={id} className="flex flex-col text-help text-muted-foreground">
                            {helps.map(({ key, label, help }) => (
                                <p key={key}>{`${label}: ${help}`}</p>
                            ))}
                            {locked && <p>{RIGHTS_TEXT.notYours}</p>}
                        </div>
                    )}
                    <div className={CARDS}>
                        {actions.map(({ key, label, help }) => {
                            const open = toggleOpen(module, rights, key);
                            return (
                                <div
                                    key={key}
                                    className="rounded-md border border-border p-3 has-data-[state=checked]:border-primary has-data-[state=checked]:bg-primary/10"
                                >
                                    <CheckboxField
                                        control={form.control}
                                        name={`rights.${key}`}
                                        label={label}
                                        help={
                                            [help, !open && RIGHTS_TEXT.notYours].filter(Boolean).join(" ") || undefined
                                        }
                                        disabled={busy || !open}
                                    />
                                </div>
                            );
                        })}
                    </div>
                </>
            )}
        </ModuleSection>
    );
}

/** The rights as text, in the same layout: the own role, the system role, and a reader (BR8, DS-O03). */
export function RightsText({ modules, keys }: { modules: RightsModule[]; keys: string[] }) {
    const rights = toRights(modules, keys);
    return (
        <RightsBrowser modules={modules} rights={rights}>
            {(module, actions) => {
                const level = levelOf(module, rights);
                const held = actions.filter(({ key }) => rights[key]);
                return (
                    <ModuleSection
                        key={module.label}
                        label={module.label}
                        level={
                            <span className="text-body font-bold">
                                {module.levels.find(({ key }) => key === level)?.label ?? "Tidak Ada"}
                            </span>
                        }
                    >
                        {held.length > 0 && (
                            <ul className={CARDS}>
                                {held.map(({ key, label, help }) => (
                                    <li key={key} className="rounded-md border border-border p-3 text-body">
                                        <p className="font-bold">{label}</p>
                                        {help && <p className="text-help text-muted-foreground">{help}</p>}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </ModuleSection>
                );
            }}
        </RightsBrowser>
    );
}
