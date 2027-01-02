import { formatNumber } from "@hris/web-core/format";

/** The numbers of a check or of a run. A file of 500 rows needs no chart. */
export function Counts({ label, items }: { label: string; items: [name: string, value: number][] }) {
    return (
        <dl
            role="group"
            aria-label={label}
            className={`grid gap-3 sm:flex sm:flex-wrap ${items.length === 3 ? "grid-cols-3" : "grid-cols-2"}`}
        >
            {items.map(([name, value]) => (
                <div
                    key={name}
                    className="flex min-w-0 flex-col rounded-md border border-border bg-card px-4 py-3 sm:min-w-32"
                >
                    <dt className="text-help text-muted-foreground">{name}</dt>
                    <dd className="text-2xl font-bold tabular-nums">{formatNumber(value)}</dd>
                </div>
            ))}
        </dl>
    );
}
