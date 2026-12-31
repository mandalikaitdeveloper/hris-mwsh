import { type FieldValues, useController } from "react-hook-form";
import { cn } from "../cn";
import { Field, useFieldAria } from "./field";
import { FieldBox, fieldPadding } from "./field-box";
import { Input } from "./input";
import type { FieldInputProps } from "./text-field";

// A recovery code is three groups of five with two dashes (BR39).
const MODES = {
    totp: { inputMode: "numeric", autoComplete: "one-time-code", autoCapitalize: "none", drop: /\D/g, length: 6 },
    recovery: { inputMode: "text", autoComplete: "off", autoCapitalize: "characters", drop: /[^A-Z0-9-]/g, length: 17 },
} as const;

type Props<T extends FieldValues> = Omit<
    FieldInputProps<T>,
    "type" | "autoComplete" | "inputMode" | "maxLength" | "onChange"
> & { mode?: keyof typeof MODES };

/** One field, not one box per digit: a paste and the autofill of the phone work. */
export function CodeField<T extends FieldValues>(props: Props<T>) {
    const {
        control,
        name,
        label,
        help,
        required,
        size = "default",
        mode = "totp",
        icon,
        className,
        describedBy,
        ...input
    } = props;
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required, describedBy });
    const { drop, length, ...keyboard } = MODES[mode];
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <FieldBox icon={icon}>
                <Input
                    {...input}
                    {...field}
                    {...aria}
                    {...keyboard}
                    spellCheck={false}
                    size={size === "touch" ? "touch" : "field"}
                    className={cn("font-mono tabular-nums", className, fieldPadding(!!icon))}
                    // No `maxLength`: the browser would cut a paste with spaces before this filter sees it.
                    onChange={(event) =>
                        field.onChange(event.target.value.toUpperCase().replace(drop, "").slice(0, length))
                    }
                />
            </FieldBox>
        </Field>
    );
}
