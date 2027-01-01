import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

type Props = { icon: LucideIcon; children: ReactNode };

/** The tile of a card or dialog header beside its title. The caller gives the heading, so it keeps its level. */
export function IconTitle({ icon: Icon, children }: Props) {
    return (
        <div className="flex min-w-0 items-center gap-3 wrap-anywhere">
            <span className="shrink-0 rounded-md bg-primary/10 p-2.5 text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <div className="min-w-0">{children}</div>
        </div>
    );
}
