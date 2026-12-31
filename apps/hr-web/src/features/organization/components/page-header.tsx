import type { ReactNode, Ref } from "react";
import { ContextBadge } from "#/components/layout/context-badge";

type Props = {
    title: string;
    hint?: string;
    titleRef?: Ref<HTMLHeadingElement>;
    /** The actions of the page, the primary one last (DS-B02). */
    children?: ReactNode;
};

/** The head of a list of this feature. The badge says the mode in words (DS-HR05). */
export function PageHeader({ title, hint, titleRef, children }: Props) {
    return (
        <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex min-w-0 flex-col gap-1">
                <div className="flex flex-wrap items-center gap-2">
                    <h1 ref={titleRef} tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                        {title}
                    </h1>
                    <ContextBadge />
                </div>
                {hint && <p className="text-body wrap-anywhere text-muted-foreground">{hint}</p>}
            </div>
            {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
        </div>
    );
}
