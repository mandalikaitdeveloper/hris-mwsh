import type { ReactNode, Ref } from "react";
import { cn } from "../cn";

type Props = {
    /** The image of the deployment's icon. */
    logo: string;
    /** The `h1` of the page. */
    title: string;
    text: ReactNode;
    /** For the focus of a page after a navigation (DS-A07). */
    titleRef?: Ref<HTMLHeadingElement>;
    /** At the top right of the band. It stands on `bg-band`, so it brings its own surface. */
    action?: ReactNode;
    /** Two panels from `lg`: the band at the left stays in place, the content scrolls at the right. */
    split?: boolean;
    children: ReactNode;
};

// Text in `rem` grows with the root font; padding in `min()` does not push the page wider with it (WCAG 1.4.4).
const COLUMN = "mx-auto w-full max-w-105 min-w-0";

/** The frame of each page outside the shell (DESIGN.md → Layout): a band with the title, and a surface below it. */
export function BrandFrame({ logo, title, text, titleRef, action, split = false, children }: Props) {
    return (
        <div className={cn("flex min-h-dvh flex-col bg-band", split && "lg:flex-row")}>
            <header
                className={cn(
                    "px-[min(1.5rem,6vw)] pt-[calc(env(safe-area-inset-top)+min(3rem,10vw))] pb-9 text-band-foreground",
                    split && "lg:sticky lg:top-0 lg:flex lg:h-dvh lg:w-2/5 lg:shrink-0 lg:overflow-y-auto lg:p-10",
                )}
            >
                <div className={cn(COLUMN, "flex flex-col gap-6", split && "lg:max-w-none lg:justify-between")}>
                    <div className="flex flex-wrap items-start justify-between gap-3">
                        <span className="grid size-14 shrink-0 place-items-center rounded-lg bg-card p-1">
                            <img src={logo} alt="" width={48} height={48} className="size-12 rounded-md" />
                        </span>
                        {action}
                    </div>
                    <div className="flex min-w-0 flex-col gap-1 wrap-anywhere">
                        <h1
                            ref={titleRef}
                            tabIndex={-1}
                            className="text-[1.75rem] leading-tight font-bold outline-none"
                        >
                            {title}
                        </h1>
                        <p className="text-body text-band-muted">{text}</p>
                    </div>
                </div>
            </header>
            <main
                className={cn(
                    "flex flex-1 flex-col rounded-t-sheet bg-card px-[min(1.5rem,6vw)] pt-8 text-card-foreground",
                    "pb-[calc(env(safe-area-inset-bottom)+2rem)]",
                    split && "lg:justify-center lg:rounded-none lg:px-10 lg:py-10",
                )}
            >
                <div className={cn(COLUMN, "flex flex-col gap-5")}>{children}</div>
            </main>
        </div>
    );
}
