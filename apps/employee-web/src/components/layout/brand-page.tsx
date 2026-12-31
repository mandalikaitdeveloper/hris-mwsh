import { BrandFrame } from "@hris/ui/brand-frame";
import type { ReactNode } from "react";
import { useAppName } from "#/lib/use-app-name";

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per title, not per render

type Props = {
    title: string;
    titleEnd?: string;
    /** The line below the title. The name of the app when the page has none of its own. */
    text?: string;
    action?: ReactNode;
    children: ReactNode;
};

/** A page of this app in the brand frame. A new title is a new page, so its `h1` takes the focus again (DS-A07). */
export function BrandPage({ title, titleEnd, text, action, children }: Props) {
    const appName = useAppName();
    return (
        <BrandFrame
            key={title}
            logo="/bff/icon/192"
            title={title}
            titleEnd={titleEnd}
            className="min-h-0 flex-1" // the strips stand above: the frame takes the rest of the column
            text={text ?? appName}
            titleRef={focus}
            action={action}
        >
            {children}
        </BrandFrame>
    );
}
