const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per step, not per render

/** The title of a later step of the wizard. It takes the focus when the step opens (DS-A07). */
export function StepTitle({ children }: { children: string }) {
    return (
        <h2 ref={focus} tabIndex={-1} className="text-title font-bold outline-none">
            {children}
        </h2>
    );
}
