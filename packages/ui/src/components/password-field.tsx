import { useState } from "react";
import { type FieldValues, useController } from "react-hook-form";
import { cn } from "../cn";
import { Button } from "./button";
import { Field, useFieldAria } from "./field";
import { Input } from "./input";
import type { FieldInputProps } from "./text-field";

// `autoComplete` is required: the browser must know a current password from a new one (FF09).
type Props<T extends FieldValues> = Omit<FieldInputProps<T>, "type" | "autoComplete"> & {
    autoComplete: "current-password" | "new-password";
};

export function PasswordField<T extends FieldValues>(props: Props<T>) {
    const { control, name, label, help, required, size = "default", className, ...input } = props;
    const { field, fieldState } = useController({ control, name });
    const error = fieldState.error?.message;
    const aria = useFieldAria({ help, error, required });
    const [shown, setShown] = useState(false);
    const touch = size === "touch";
    return (
        <Field label={label} aria={aria} help={help} error={error}>
            <div className="flex items-center gap-2">
                <Input
                    autoCapitalize="none"
                    spellCheck={false}
                    {...input}
                    {...field}
                    {...aria}
                    type={shown ? "text" : "password"}
                    size={touch ? "touch" : "field"}
                    className={className}
                />
                <Button
                    variant="ghost"
                    size={touch ? "lg" : "sm"}
                    className={cn("text-muted-foreground", touch ? "px-3" : "h-9")}
                    aria-label={shown ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
                    aria-controls={aria.id}
                    onClick={() => setShown(!shown)}
                >
                    {shown ? "Sembunyikan" : "Tampilkan"}
                </Button>
            </div>
        </Field>
    );
}
