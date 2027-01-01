import { cn } from "@hris/ui/cn";
import type { ReactNode } from "react";

export type ChartNode = { key: string; box: ReactNode; children: ChartNode[] };

/** A nested `ul` of boxes with lines from the parent (DS-F08). It is no ARIA tree: each button keeps its Tab stop (L7). */
export function OrgChart({ label, nodes }: { label: string; nodes: ChartNode[] }) {
    return (
        <ul aria-label={label} className="flex items-start justify-center">
            {nodes.map((node) => (
                <li key={node.key} className="flex flex-col items-center px-2">
                    <Below node={node} />
                </li>
            ))}
        </ul>
    );
}

function Below({ node: { box, children } }: { node: ChartNode }) {
    return (
        <>
            {box}
            {children.length > 0 && (
                <>
                    <span aria-hidden className="h-6 border-l border-input" />
                    <ul className="flex items-start justify-center">
                        {children.map((child, at) => (
                            <li key={child.key} className="relative flex flex-col items-center px-2 pt-6">
                                <span aria-hidden className="absolute top-0 left-1/2 h-6 border-l border-input" />
                                {children.length > 1 && (
                                    <span
                                        aria-hidden
                                        className={cn(
                                            "absolute top-0 border-t border-input",
                                            at === 0 ? "left-1/2" : "left-0",
                                            at === children.length - 1 ? "right-1/2" : "right-0",
                                        )}
                                    />
                                )}
                                <Below node={child} />
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </>
    );
}
