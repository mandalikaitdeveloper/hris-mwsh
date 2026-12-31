import { ChevronRight } from "lucide-react";
import { Children, type ReactNode } from "react";
import { cn, focusRing } from "../cn";
import { Button } from "./button";
import { Tooltip } from "./tooltip";

export function TreeList({ label, children }: { label: string; children: ReactNode }) {
    return (
        <ul aria-label={label} className="rounded-md border border-border bg-card px-2">
            {children}
        </ul>
    );
}

type Props = {
    /** The name of the row, and of its expand button. */
    name: string;
    /** What the row shows: name, counts, and actions. */
    row: ReactNode;
    /** The tooltip of the expand button: the action it does next (DS-B05). */
    toggleTexts: { open: string; close: string };
    /** Only a row with children has a button. Its caller holds the state, so a search can open a branch. */
    expanded?: boolean;
    onExpandedChange?: (expanded: boolean) => void;
    /** The `TreeItem`s below this row. */
    children?: ReactNode;
};

/**
 * One row of a tree: a disclosure in a nested list, so each control in the row keeps its own place in the Tab order.
 * Enter and Space toggle; the right arrow opens and the left arrow closes.
 */
export function TreeItem({ name, row, toggleTexts, expanded = false, onExpandedChange, children }: Props) {
    const parent = Children.toArray(children).length > 0;
    return (
        <li className="border-b border-border last:border-0">
            <div className="flex min-h-10 items-center gap-2 py-1">
                {parent ? (
                    <Tooltip label={expanded ? toggleTexts.close : toggleTexts.open}>
                        <Button
                            variant="ghost"
                            size="icon"
                            aria-label={name}
                            aria-expanded={expanded}
                            onClick={() => onExpandedChange?.(!expanded)}
                            onKeyDown={(event) => {
                                if (event.key !== "ArrowRight" && event.key !== "ArrowLeft") return;
                                event.preventDefault();
                                const next = event.key === "ArrowRight";
                                if (next !== expanded) onExpandedChange?.(next);
                            }}
                            className={focusRing}
                        >
                            <ChevronRight
                                aria-hidden
                                className={cn("motion-safe:transition-transform", expanded && "rotate-90")}
                            />
                        </Button>
                    </Tooltip>
                ) : (
                    <span aria-hidden className="size-8 shrink-0" />
                )}
                <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1 text-body wrap-anywhere">
                    {row}
                </div>
            </div>
            {parent && expanded && <ul className="border-t border-border pl-6">{children}</ul>}
        </li>
    );
}
