import { cn } from "@hris/ui/cn";
import { type ReactNode, useId } from "react";
import { LOCATION_TEXT } from "../location.labels";

type CardProps = { title: string; className?: string; children: ReactNode };

/** One group of the form, as a section that its title names. */
function Card({ title, className, children }: CardProps) {
    const id = useId();
    return (
        <section
            aria-labelledby={id}
            className={cn("flex min-w-0 flex-col gap-3 rounded-md border border-border bg-card p-4", className)}
        >
            <h2 id={id} className="text-title font-bold text-foreground">
                {title}
            </h2>
            {children}
        </section>
    );
}

type Props = { identity: ReactNode; address: ReactNode; point: ReactNode; contact: ReactNode };

/**
 * The four cards in one order for each width, so the Tab order does not change. From `xl` the point stands at the
 * right and takes the height of the three other cards, which stand at the left.
 */
export function LocationCards({ identity, address, point, contact }: Props) {
    return (
        <div className="grid gap-4 xl:grid-cols-2 xl:grid-rows-[auto_auto_1fr]">
            <Card title={LOCATION_TEXT.identityCard} className="xl:col-start-1 xl:row-start-1">
                {identity}
            </Card>
            <Card title={LOCATION_TEXT.addressCard} className="xl:col-start-1 xl:row-start-2">
                {address}
            </Card>
            <Card title={LOCATION_TEXT.pointCard} className="@container xl:col-start-2 xl:row-span-3 xl:row-start-1">
                {point}
            </Card>
            <Card title={LOCATION_TEXT.contactCard} className="xl:col-start-1 xl:row-start-3 xl:self-start">
                {contact}
            </Card>
        </div>
    );
}
