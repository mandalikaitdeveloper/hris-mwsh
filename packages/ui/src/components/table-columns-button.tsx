import { ChevronDown, Columns3 } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { Button } from "./button";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";
import { Skeleton } from "./skeleton";
import type { PanelProps } from "./table-columns-panel";

// Loaded when it opens: the drag library is heavy (FA16).
const ColumnPanel = lazy(() => import("./table-columns-panel").then((part) => ({ default: part.ColumnPanel })));

export function ColumnsButton(props: PanelProps) {
    const [open, setOpen] = useState(false);
    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger asChild>
                <Button variant="outline" size="sm">
                    <Columns3 aria-hidden />
                    Kolom
                    <ChevronDown aria-hidden />
                </Button>
            </PopoverTrigger>
            <PopoverContent aria-label="Urutan & Visibilitas" className="w-64 p-2">
                <Suspense fallback={<Skeleton className="h-40" />}>
                    <ColumnPanel {...props} />
                </Suspense>
            </PopoverContent>
        </Popover>
    );
}
