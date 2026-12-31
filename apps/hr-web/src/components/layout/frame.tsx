import { BrandFrame } from "@hris/ui/brand-frame";
import { createContext, type ReactNode, use } from "react";

/** The name of the app, from the root route. A context, so a page outside any route data reads it too. */
export const AppName = createContext("");

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per page, not per render

type Props = { title: string; text?: string; welcome?: boolean; children?: ReactNode };

/** A page outside the shell (DESIGN.md → Layout). Its title takes the focus after a navigation (DS-A07). */
export function Frame({ title, text, welcome, children }: Props) {
    const appName = use(AppName);
    return (
        // A new title is a new page, also inside one route: the key moves the focus to it.
        <BrandFrame
            key={title}
            logo="/bff/icon/192"
            title={title}
            text={text ?? appName}
            titleRef={focus}
            appName={appName}
            welcome={welcome}
            split
        >
            {children}
        </BrandFrame>
    );
}
