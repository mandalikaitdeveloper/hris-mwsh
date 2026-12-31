const focus = (node: HTMLElement | null) => node?.focus(); // module scope: once per title, not per render

/** The `h1` of a page. It takes the focus after a navigation (DS-A07). Give it a `key` when its text changes. */
export function PageTitle({ children }: { children: string }) {
    return (
        <h1 ref={focus} tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
            {children}
        </h1>
    );
}
