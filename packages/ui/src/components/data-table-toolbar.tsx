import { formatNumber } from "@hris/web-core/format";
import { RotateCw, X } from "lucide-react";
import { type ReactNode, useRef } from "react";
import { cn } from "../cn";
import { Button } from "./button";
import type { Selection } from "./data-table-grid";
import { Tooltip } from "./tooltip";

type Props = {
    label: string;
    total: number | undefined;
    selection: Selection | undefined;
    onReload: () => void;
    /** "Kolom", "CSV", and "Cetak", in this order (DS-B02). */
    children: ReactNode;
};

export function Toolbar({ label, total, selection, onReload, children }: Props) {
    const title = useRef<HTMLHeadingElement>(null);
    const count = selection?.ids.length ?? 0;
    return (
        <div
            className={cn(
                "flex flex-wrap items-center justify-between gap-x-4 gap-y-2 rounded-md px-3 py-2",
                count > 0 && "bg-muted",
            )}
        >
            <div className="flex min-h-8 flex-wrap items-center gap-2">
                <h2 ref={title} tabIndex={-1} className="text-body font-bold outline-hidden">
                    {label}
                    {total !== undefined && (
                        <span className="font-semibold text-muted-foreground"> ({formatNumber(total)})</span>
                    )}
                </h2>
                <p aria-live="polite" className="text-help font-bold text-primary">
                    {count > 0 && `${formatNumber(count)} terpilih`}
                </p>
                {count > 0 && (
                    <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                            // The button goes away with the selection, so the focus moves first (DS-A07).
                            title.current?.focus();
                            selection?.onChange([]);
                        }}
                    >
                        <X aria-hidden />
                        Batalkan Pilihan
                    </Button>
                )}
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <Tooltip label="Muat Ulang">
                    <Button variant="ghost" size="icon" aria-label="Muat Ulang" onClick={onReload}>
                        <RotateCw aria-hidden />
                    </Button>
                </Tooltip>
                {children}
            </div>
        </div>
    );
}
