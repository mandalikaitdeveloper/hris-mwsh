import { Button } from "@hris/ui/button";
import { FieldBox, fieldPadding } from "@hris/ui/field-box";
import { Input } from "@hris/ui/input";
import { Search } from "lucide-react";
import { type ReactNode, useState } from "react";
import type { RightsModule } from "../organization.server";
import { countOf, type Rights, searchModules } from "../rights";
import { RIGHTS_TEXT } from "../rights.labels";

type Props = {
    modules: RightsModule[];
    /** The draft, or the stored rights. The counts of the navigation follow it. */
    rights: Rights;
    /** "Salin dari …", beside the search. */
    copy?: ReactNode;
    /** One module. `actions` are the extra rights that the search leaves. */
    children: (module: RightsModule, actions: RightsModule["actions"]) => ReactNode;
};

/** The search, the navigation of the modules, and their sections: the same for a draft and for a reader (DS-F09). */
export function RightsBrowser({ modules, rights, copy, children }: Props) {
    const [text, setText] = useState("");
    const [chosen, setChosen] = useState<string>();
    const shown = searchModules(modules, text).filter(({ label }) => chosen === undefined || label === chosen);
    const entries = [
        { key: undefined, label: RIGHTS_TEXT.every, count: undefined },
        ...modules.map((module) => {
            const { held, all } = countOf(module, rights);
            return { key: module.label, label: module.label, count: `${held}/${all}` };
        }),
    ];
    return (
        <div className="flex flex-col gap-4 md:min-h-0 md:flex-1 md:[@media(max-height:40rem)]:flex-none">
            <div className="flex flex-col gap-2 md:flex-row">
                <div className="md:flex-1">
                    <FieldBox icon={Search}>
                        <Input
                            size="field"
                            type="text"
                            aria-label={RIGHTS_TEXT.search}
                            placeholder={RIGHTS_TEXT.search}
                            autoComplete="off"
                            value={text}
                            onChange={(event) => setText(event.target.value)}
                            // Enter in the search must not save the form.
                            onKeyDown={(event) => event.key === "Enter" && event.preventDefault()}
                            className={fieldPadding(true)}
                        />
                    </FieldBox>
                </div>
                {copy}
            </div>
            <div className="flex flex-col gap-4 md:min-h-0 md:flex-1 md:flex-row md:[@media(max-height:40rem)]:flex-none">
                <nav
                    aria-label={RIGHTS_TEXT.nav}
                    className="flex shrink-0 flex-col gap-1 rounded-md border border-border p-2 md:w-56 md:overflow-y-auto"
                >
                    {entries.map(({ key, label, count }) => (
                        <Button
                            key={label}
                            variant="ghost"
                            size="sm"
                            aria-pressed={chosen === key}
                            onClick={() => setChosen(key)}
                            className="justify-between text-left font-normal aria-pressed:bg-secondary aria-pressed:font-bold"
                        >
                            <span>{label}</span>
                            {count && <span className="text-help text-muted-foreground tabular-nums">{count}</span>}
                        </Button>
                    ))}
                </nav>
                {/* The padding keeps a focus ring inside the scroll box. */}
                <div className="-m-1 flex min-w-0 flex-1 flex-col gap-3 p-1 md:overflow-y-auto">
                    {shown.map(({ label, actions }) => {
                        // A choice works on the whole module, also on the rights that the search leaves out.
                        const module = modules.find((one) => one.label === label);
                        return module && children(module, actions);
                    })}
                    {shown.length === 0 && (
                        <div className="rounded-md border border-border p-6 text-center text-body">
                            <p className="font-bold">{RIGHTS_TEXT.noMatch}</p>
                            <p className="text-muted-foreground">{RIGHTS_TEXT.noMatchHint}</p>
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}

type SectionProps = { label: string; level: ReactNode; children?: ReactNode };

export function ModuleSection({ label, level, children }: SectionProps) {
    return (
        <section aria-label={label} className="shrink-0 rounded-md border border-border">
            <div className="flex flex-wrap items-center justify-between gap-2 p-3">
                <h3 className="text-sm font-bold wrap-anywhere">{label}</h3>
                {level}
            </div>
            {children && <div className="flex flex-col gap-2 border-t border-border p-3">{children}</div>}
        </section>
    );
}
