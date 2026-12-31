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
    /** A split frame only: the title stays in the panel. Without it, the title stands above the content from `lg`. */
    welcome?: boolean;
    /** A split frame without `welcome`: the name at the bottom of the panel. */
    appName?: string;
    children: ReactNode;
};

// Text in `rem` grows with the root font; padding in `min()` does not push the page wider with it (WCAG 1.4.4).
const COLUMN = "mx-auto w-full max-w-105 min-w-0";

/** The frame of each page outside the shell (DESIGN.md → Layout): a band with the title, and a surface below it. */
export function BrandFrame(props: Props) {
    const { logo, title, text, titleRef, action, split = false, welcome = false, appName, children } = props;
    // From `lg` the title leaves the panel. It is one `h1` for every width, so CSS moves it, outside the `header`.
    const above = split && !welcome;
    const heading = (
        <div className="flex min-w-0 flex-col gap-1 wrap-anywhere">
            <h1 ref={titleRef} tabIndex={-1} className="text-[1.75rem] leading-tight font-bold outline-none">
                {title}
            </h1>
            <p className={cn("text-body text-band-muted", above && "lg:text-muted-foreground")}>{text}</p>
        </div>
    );
    return (
        <div
            className={cn(
                "flex min-h-dvh flex-col bg-band",
                split && !above && "lg:flex-row",
                above &&
                    "lg:grid lg:grid-cols-[2fr_3fr] lg:grid-rows-[minmax(2.5rem,1fr)_auto_auto_minmax(0,1fr)] lg:bg-card",
            )}
        >
            <header
                className={cn(
                    "px-[min(1.5rem,6vw)] pt-[calc(env(safe-area-inset-top)+min(3rem,10vw))] text-band-foreground",
                    !above && "pb-9",
                    split && "lg:sticky lg:top-0 lg:flex lg:h-dvh lg:overflow-y-auto lg:p-10",
                    split && !above && "lg:w-2/5 lg:shrink-0",
                    above && "lg:col-start-1 lg:row-span-4 lg:row-start-1 lg:self-start lg:bg-band",
                )}
            >
                <div className={cn(COLUMN, "flex flex-col gap-6", split && "lg:max-w-none lg:justify-between")}>
                    <div className="flex flex-wrap items-start justify-between gap-3">
                        <img src={logo} alt="" width={56} height={56} className="size-14 shrink-0 rounded-lg" />
                        {action}
                    </div>
                    {!above && heading}
                    {above && appName && (
                        <p aria-hidden={appName === text} className="hidden text-body wrap-anywhere lg:block">
                            {appName}
                        </p>
                    )}
                </div>
            </header>
            {above && (
                <div className="px-[min(1.5rem,6vw)] pt-6 pb-9 text-band-foreground lg:col-start-2 lg:row-start-2 lg:px-10 lg:py-0 lg:text-foreground">
                    <div className={COLUMN}>{heading}</div>
                </div>
            )}
            <main
                className={cn(
                    "flex flex-1 flex-col rounded-t-sheet bg-card px-[min(1.5rem,6vw)] pt-8 text-card-foreground",
                    "pb-[calc(env(safe-area-inset-bottom)+2rem)]",
                    split && "lg:rounded-none lg:px-10 lg:pb-10",
                    split && !above && "lg:justify-center lg:pt-10",
                    above && "lg:col-start-2 lg:row-start-3",
                )}
            >
                <div className={cn(COLUMN, "flex flex-col gap-5")}>{children}</div>
            </main>
        </div>
    );
}
