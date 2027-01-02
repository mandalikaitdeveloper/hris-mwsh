import { formatNumber } from "@hris/web-core/format";
import { ChevronFirst, ChevronLast, ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "./button";
import { Select } from "./select";
import { Tooltip } from "./tooltip";

/** The place in a numbered list, from the URL (ADR 0028). */
export type Pager = {
    page: number;
    limit: number;
    onPage: (page: number) => void;
    /** The list goes to page 1 with it. */
    onLimit: (limit: number) => void;
};

const LIMITS = [10, 20, 50, 100];
/** The API serves no later page (ADR 0028). */
const MAX_PAGE = 1000;

export function PagerBar({ label, total, pager }: { label: string; total: number; pager: Pager }) {
    const { page, limit, onPage, onLimit } = pager;
    const last = Math.min(Math.max(1, Math.ceil(total / limit)), MAX_PAGE);
    const first = (page - 1) * limit + 1;
    const limits = LIMITS.includes(limit) ? LIMITS : [limit, ...LIMITS];
    const steps = [
        { name: "Halaman pertama", icon: ChevronFirst, to: 1 },
        { name: "Halaman sebelumnya", icon: ChevronLeft, to: page - 1 },
        { name: "Halaman berikutnya", icon: ChevronRight, to: page + 1 },
        { name: "Halaman terakhir", icon: ChevronLast, to: last },
    ];
    return (
        <nav aria-label={`Halaman ${label}`} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
            <p className="text-help text-muted-foreground tabular-nums">
                Menampilkan{" "}
                <strong className="text-foreground">
                    {formatNumber(first)}-{formatNumber(Math.min(total, page * limit))}
                </strong>{" "}
                dari <strong className="text-foreground">{formatNumber(total)}</strong>
            </p>
            <div className="flex flex-wrap items-center gap-2">
                <span aria-hidden className="text-help text-muted-foreground">
                    Baris
                </span>
                <Select
                    label="Baris"
                    value={String(limit)}
                    onChange={(value) => onLimit(Number(value))}
                    options={limits.map((value) => ({ value: String(value), label: String(value) }))}
                    className="h-8 w-20"
                />
                <p className="flex h-8 items-center rounded-md bg-muted px-3 text-help font-bold tabular-nums">
                    {formatNumber(page)} / {formatNumber(last)}
                </p>
                {steps.map(({ name, icon: Icon, to }) => {
                    // `aria-disabled` and not `disabled`: the button keeps the focus at the end of the list (DS-A07).
                    const off = to < 1 || to > last || to === page;
                    return (
                        <Tooltip key={name} label={name}>
                            <Button
                                variant="outline"
                                size="icon"
                                aria-label={name}
                                aria-disabled={off}
                                className="aria-disabled:cursor-default aria-disabled:opacity-50 aria-disabled:hover:bg-card"
                                onClick={() => !off && onPage(to)}
                            >
                                <Icon aria-hidden />
                            </Button>
                        </Tooltip>
                    );
                })}
            </div>
        </nav>
    );
}
