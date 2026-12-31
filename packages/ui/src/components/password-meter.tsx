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
            {/* The word has a fixed place beside the segments, so nothing moves while the person types. In a column
                that is too narrow for both, as with large text, the word goes below them. */}
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <div aria-hidden className="flex min-w-[min(8rem,100%)] flex-1 gap-1">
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
                <p
                    role="status"
                    aria-atomic
                    className="ml-auto h-5 w-22 max-w-full shrink-0 text-right text-xs leading-5 whitespace-nowrap"
                >
                    {level > 0 && (
                        <>
                            <span className="sr-only">Kekuatan: </span>
                            <span className="font-medium">{label}</span>
                        </>
                    )}
                </p>
            </div>
            {/* A quiet note under the field: 12px in both apps, and only the icon of a met rule has a color. */}
            <ul id={id} className="flex flex-col gap-0.5 text-xs text-muted-foreground">
                {rules.map(({ text, met }) => {
                    const Icon = met ? Check : Circle;
                    return (
                        <li key={text} className="flex items-start gap-2">
                            <Icon aria-hidden className={cn("mt-px size-3.5 shrink-0", met && "text-success")} />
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
