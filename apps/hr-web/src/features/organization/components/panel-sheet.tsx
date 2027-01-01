import { Sheet } from "@hris/ui/sheet";
import type { ReactNode } from "react";

type Props = { title: string; description?: string; onClose: () => void; children: ReactNode };

/** The panel of a record from the right (L7). Mount it to open it; it takes the focus and gives it back. */
export function PanelSheet({ title, description, onClose, children }: Props) {
    return (
        <Sheet open side="right" title={title} description={description} onOpenChange={(open) => !open && onClose()}>
            <div className="flex flex-col gap-5 px-4 pb-4">{children}</div>
        </Sheet>
    );
}

export function PanelSection({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-2">
            <h3 className="text-[0.6875rem] font-black tracking-widest text-muted-foreground uppercase">{title}</h3>
            {children}
        </section>
    );
}
