const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per page, not per render

/** The `h1` of a sign-in page. It takes the focus after a navigation (DS-A07). */
export function PageTitle({ children }: { children: string }) {
    return (
        <h1 ref={focus} tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
            {children}
        </h1>
    );
}
