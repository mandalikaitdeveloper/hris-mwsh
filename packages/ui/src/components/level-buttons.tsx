import { RadioGroup as Primitive } from "radix-ui";
import { cn, focusRing } from "../cn";
import type { RadioOption } from "./radio-group";

type Props = {
    /** The name of the group, such as the name of the module. */
    label: string;
    value: string;
    onChange: (value: string) => void;
    options: RadioOption[];
    disabled?: boolean;
    className?: string;
    /** The text that explains the levels, or why one is closed. */
    "aria-describedby"?: string;
};

/** One row of buttons for one level, such as the rights of a module (DS-F09). Tab enters the row, the arrows choose. */
export function LevelButtons(props: Props) {
    const { label, value, onChange, options, disabled, className } = props;
    return (
        <Primitive.Root
            aria-label={label}
            aria-describedby={props["aria-describedby"]}
            value={value}
            onValueChange={onChange}
            disabled={disabled}
            orientation="horizontal"
            className={cn(
                "flex w-fit max-w-full flex-wrap gap-1 rounded-md border border-border bg-card p-1",
                className,
            )}
        >
            {options.map((option) => (
                <Primitive.Item
                    key={option.value}
                    value={option.value}
                    disabled={option.disabled}
                    className={cn(
                        "min-h-7 rounded-md border border-transparent px-3 py-0.5 text-xs font-semibold text-foreground",
                        "hover:bg-muted disabled:pointer-events-none disabled:opacity-50",
                        "data-[state=checked]:bg-primary data-[state=checked]:text-primary-foreground",
                        focusRing,
                    )}
                >
                    {option.label}
                </Primitive.Item>
            ))}
        </Primitive.Root>
    );
}
