import type { ReactNode, Ref } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { PageTitle } from "#/components/layout/page-title";

type Props = {
    title: string;
    hint?: string;
    titleRef?: Ref<HTMLHeadingElement>;
    /** The actions of the page, the primary one last (DS-B02). */
    children?: ReactNode;
};

/** The head of a page of this feature: the title of `hr-web`, the badge of the mode (DS-HR05), and the actions. */
export function PageHeader({ title, hint, titleRef, children }: Props) {
    return (
        <div className="flex flex-wrap items-center justify-between gap-4">
            <PageTitle title={title} titleRef={titleRef} badge={<ContextBadge />} hint={hint} />
            {children && <div className="flex flex-wrap items-center gap-2">{children}</div>}
        </div>
    );
}
