import { Tooltip as Primitive } from "radix-ui";
import type { ReactElement } from "react";

type Props = { label: string; side?: "top" | "right" | "bottom" | "left"; children: ReactElement };

/** The name of an icon button for the eye (DS-B05). The button still needs its `aria-label`. */
export function Tooltip({ label, side = "top", children }: Props) {
    return (
        <Primitive.Provider delayDuration={300}>
            <Primitive.Root>
                <Primitive.Trigger asChild>{children}</Primitive.Trigger>
                <Primitive.Portal>
                    <Primitive.Content
                        side={side}
                        sideOffset={4}
                        className="rounded-md bg-foreground px-2 py-1 text-help text-background shadow-elevated"
                    >
                        {label}
                    </Primitive.Content>
                </Primitive.Portal>
            </Primitive.Root>
        </Primitive.Provider>
    );
}
