import { Tabs as Primitive } from "radix-ui";
import type { ReactNode } from "react";
import { cn, focusRing } from "../cn";

type Props = {
    /** The name of the tab list. */
    label: string;
    tabs: { value: string; label: string }[];
    value: string;
    onChange: (value: string) => void;
    /** The content of the chosen tab. The other panels stay empty. */
    children: ReactNode;
    className?: string;
};

/** Tabs above the card of a page (DS-F02, DS-F07). The arrows choose, and Tab goes on to the panel. */
export function Tabs({ label, tabs, value, onChange, children, className }: Props) {
    return (
        <Primitive.Root value={value} onValueChange={onChange} className={cn("flex min-w-0 flex-col gap-4", className)}>
            <Primitive.List
                aria-label={label}
                className="flex w-fit max-w-full flex-wrap gap-1 rounded-md bg-muted p-1"
            >
                {tabs.map((tab) => (
                    <Primitive.Trigger
                        key={tab.value}
                        value={tab.value}
                        className={cn(
                            "min-h-8 rounded-md border border-transparent px-4 py-1 text-body font-semibold text-muted-foreground",
                            "data-[state=active]:bg-card data-[state=active]:text-foreground data-[state=active]:shadow-card",
                            focusRing,
                        )}
                    >
                        {tab.label}
                    </Primitive.Trigger>
                ))}
            </Primitive.List>
            {tabs.map((tab) => (
                <Primitive.Content
                    key={tab.value}
                    value={tab.value}
                    className={cn("min-w-0 rounded-md border border-transparent", focusRing)}
                >
                    {children}
                </Primitive.Content>
            ))}
        </Primitive.Root>
    );
}
