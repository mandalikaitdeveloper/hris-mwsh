import { Eye, EyeOff } from "lucide-react";
import { useState } from "react";
import { type FieldValues, useController } from "react-hook-form";
import { cn } from "../cn";
import { Button } from "./button";
import { Field, useFieldAria } from "./field";
import { FieldBox, fieldPadding } from "./field-box";
import { Input } from "./input";
import type { FieldInputProps } from "./text-field";
import { Tooltip } from "./tooltip";

// `autoComplete` is required: the browser must know a current password from a new one (FF09).
type Props<T extends FieldValues> = Omit<FieldInputProps<T>, "type" | "autoComplete"> & {
    autoComplete: "current-password" | "new-password";
};

export function PasswordField<T extends FieldValues>(props: Props<T>) {
    const { control, name, label, help, required, size = "default", icon, className, describedBy, ...input } = props;
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required, describedBy });
    const [shown, setShown] = useState(false);
    const touch = size === "touch";
    const toggleName = shown ? "Sembunyikan kata sandi" : "Tampilkan kata sandi";
    const Toggle = shown ? EyeOff : Eye;
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <FieldBox icon={icon}>
                <Input
                    autoCapitalize="none"
                    spellCheck={false}
                    {...input}
                    {...field}
                    {...aria}
                    type={shown ? "text" : "password"}
                    size={touch ? "touch" : "field"}
                    className={cn(className, fieldPadding(!!icon, size))}
                />
                <Tooltip label={toggleName}>
                    <Button
                        variant="ghost"
                        size="icon"
                        className={cn(
                            "absolute top-1/2 right-0 -translate-y-1/2 text-muted-foreground",
                            touch ? "size-11" : "size-9",
                        )}
                        aria-label={toggleName}
                        aria-controls={aria.id}
                        onClick={() => setShown(!shown)}
                    >
                        <Toggle aria-hidden />
                    </Button>
                </Tooltip>
            </FieldBox>
        </Field>
    );
}
