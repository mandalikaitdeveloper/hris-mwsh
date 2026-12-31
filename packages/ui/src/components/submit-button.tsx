import { LoaderCircle, type LucideIcon, Save } from "lucide-react";
import { type ReactNode, useId } from "react";
import { Button } from "./button";

type Props = {
    /** `useSubmitState` of `@hris/web-core/submit-state` gives these four. */
    blocked: boolean;
    busy: boolean;
    unchanged: boolean;
    open: string[];
    texts: { busy: string; incomplete: string; unchanged: string };
    /** The text of the button. */
    children: ReactNode;
    icon?: LucideIcon;
    /** The arrow of "Lanjut" stands after the text (DS-N06). */
    iconAfter?: boolean;
    /** `destructive` for an action that ends access or destroys data (DS-B03). */
    variant?: "success" | "destructive";
    /** Buttons at the left of it, such as "Batal" (DS-B02). */
    secondary?: ReactNode;
};

/**
 * The footer of a form: the line that says why the button is disabled, then the buttons (DS-O04). The line is not a live
 * region, so a screen reader is not interrupted while the person types.
 */
export function SubmitButton(props: Props) {
    const {
        blocked,
        busy,
        unchanged,
        open,
        texts,
        children,
        icon: Icon = Save,
        iconAfter = false,
        variant = "success",
        secondary,
    } = props;
    const id = useId();
    const why = busy
        ? undefined
        : open.length > 0
          ? `${texts.incomplete}: ${open.join(", ")}.`
          : unchanged
            ? texts.unchanged
            : undefined;
    const mark = busy ? <LoaderCircle aria-hidden className="motion-safe:animate-spin" /> : <Icon aria-hidden />;
    return (
        <div className="flex flex-col items-end gap-2">
            {why && (
                <p id={id} className="text-help wrap-anywhere text-muted-foreground">
                    {why}
                </p>
            )}
            <div className="flex flex-wrap justify-end gap-2">
                {secondary}
                <Button type="submit" variant={variant} disabled={blocked} aria-describedby={why ? id : undefined}>
                    {!iconAfter && mark}
                    {busy ? texts.busy : children}
                    {iconAfter && mark}
                </Button>
            </div>
        </div>
    );
}
