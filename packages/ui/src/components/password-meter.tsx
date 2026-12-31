import { Check, Circle } from "lucide-react";
import { cn } from "../cn";

/** The color of the filled segments, by level. The text says the level too: never color alone. */
const FILL = ["", "bg-destructive", "bg-warning", "bg-primary", "bg-success"] as const;

type Props = {
    /** 0 for an empty field. */
    level: 0 | 1 | 2 | 3 | 4;
    /** The name of the level. */
    label: string;
    rules: { text: string; met: boolean }[];
    /** The id of the list of rules, so a field can name it with `describedBy`. */
    id?: string;
};

/** How strong a new password is, and which rules it meets. It knows none of the rules itself. */
export function PasswordMeter({ level, label, rules, id }: Props) {
    return (
        <div className="flex flex-col gap-2 wrap-anywhere">
            {/* The text has a fixed place beside the segments, so nothing moves while the person types. */}
            <div className="flex items-center gap-2">
                <div aria-hidden className="flex flex-1 gap-1">
                    {[1, 2, 3, 4].map((segment) => (
                        <span
                            key={segment}
                            data-segment={segment <= level ? "on" : "off"}
                            className={cn(
                                "h-1.5 flex-1 rounded-full motion-safe:transition-colors",
                                segment <= level ? FILL[level] : "bg-muted",
                            )}
                        />
                    ))}
                </div>
                {/* A live region speaks only when its text changes: at a new level, not at each key. */}
                <p role="status" aria-atomic className="min-h-4.5 w-36 shrink-0 text-help">
                    {level > 0 && (
                        <>
                            Kekuatan: <span className="font-medium">{label}</span>
                        </>
                    )}
                </p>
            </div>
            <ul id={id} className="flex flex-col gap-1">
                {rules.map(({ text, met }) => {
                    const Icon = met ? Check : Circle;
                    return (
                        <li key={text} className="flex items-start gap-2 text-help">
                            <Icon
                                aria-hidden
                                className={cn("mt-px size-4 shrink-0", met ? "text-success" : "text-muted-foreground")}
                            />
                            <span>
                                {text}
                                <span className="sr-only">: {met ? "terpenuhi" : "belum"}</span>
                            </span>
                        </li>
                    );
                })}
            </ul>
        </div>
    );
}
