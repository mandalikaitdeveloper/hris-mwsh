import type { ReactNode, Ref } from "react";

type Props = {
    /** In title case. CSS makes it uppercase, so a screen reader reads words. */
    title: string;
    /** For the focus after a navigation or a delete (DS-A07). */
    titleRef?: Ref<HTMLHeadingElement>;
    /** Stands beside the title, for example the badge of the mode (DS-HR05). */
    badge?: ReactNode;
    /** One line of help below the title. */
    hint?: ReactNode;
};

/** The title of a page of `hr-web` with its gradient (DS-T09). Print and forced colors get a plain color. */
export function PageTitle({ title, titleRef, badge, hint }: Props) {
    return (
        <div className="flex min-w-0 flex-col gap-1">
            <div className="flex min-w-0 flex-wrap items-center gap-2">
                <h1
                    ref={titleRef}
                    tabIndex={-1}
                    className="min-w-0 bg-linear-to-r from-primary to-primary/80 bg-clip-text text-2xl font-bold tracking-tight wrap-anywhere text-transparent uppercase outline-none print:text-foreground forced-colors:text-foreground"
                >
                    {title}
                </h1>
                {badge}
            </div>
            {hint && <p className="text-body wrap-anywhere text-muted-foreground">{hint}</p>}
        </div>
    );
}
