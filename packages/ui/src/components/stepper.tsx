import { Check } from "lucide-react";
import { cn } from "../cn";

type Props = {
    label: string;
    steps: string[];
    /** The index of the step that shows. */
    current: number;
};

/** The steps of a wizard (DS-F05). It only shows the place: the buttons of the page move between steps. */
export function Stepper({ label, steps, current }: Props) {
    return (
        <ol aria-label={label} className="flex flex-wrap gap-x-6 gap-y-2">
            {steps.map((step, index) => {
                const done = index < current;
                return (
                    <li
                        key={step}
                        aria-current={index === current ? "step" : undefined}
                        className={cn(
                            "flex items-center gap-2 text-body",
                            index === current ? "font-semibold text-foreground" : "text-muted-foreground",
                        )}
                    >
                        <span
                            className={cn(
                                "flex size-6 shrink-0 items-center justify-center rounded-full border border-input font-mono text-xs",
                                index === current && "border-primary bg-primary text-primary-foreground",
                                done && "border-primary text-primary",
                            )}
                        >
                            {done ? <Check aria-hidden className="size-4" /> : index + 1}
                        </span>
                        {step}
                        {done && <span className="sr-only">, Selesai</span>}
                    </li>
                );
            })}
        </ol>
    );
}
