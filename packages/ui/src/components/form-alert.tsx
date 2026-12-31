import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Alert } from "./alert";

const focus = (node: HTMLElement | null) => node?.focus(); // module scope: a new function would focus on each render

/** The message of a failed save, directly above the submit button. It takes the focus (DS-M01). */
export function FormAlert({ icon, children }: { icon?: LucideIcon; children?: ReactNode }) {
    if (!children) return null;
    return (
        <Alert ref={focus} tabIndex={-1} icon={icon}>
            {children}
        </Alert>
    );
}
