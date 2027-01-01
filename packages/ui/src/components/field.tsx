import { type ReactNode, useId } from "react";

export type FieldAria = {
    id: string;
    "aria-required": boolean | undefined;
    "aria-invalid": boolean;
    "aria-describedby": string | undefined;
};

type Options = { help?: ReactNode; error?: string; required?: boolean; describedBy?: string };

/** The ids that tie a control to its help and its message (DS-M06). */
export function useFieldAria({ help, error, required, describedBy }: Options): FieldAria {
    const id = useId();
    const described = [help && `${id}-help`, error && `${id}-error`, describedBy].filter(Boolean).join(" ");
    return {
        id,
        "aria-required": required,
        "aria-invalid": error !== undefined,
        "aria-describedby": described || undefined,
    };
}

export function FieldMessages({ id, help, error }: { id: string; help?: ReactNode; error?: string }) {
    return (
        <>
            {help && (
                <p id={`${id}-help`} className="text-help text-muted-foreground">
                    {help}
                </p>
            )}
            {error && (
                <p id={`${id}-error`} className="text-help text-destructive">
                    {error}
                </p>
            )}
        </>
    );
}

type Props = { label: string; aria: FieldAria; help?: ReactNode; error?: string; children: ReactNode };

/** Label above the control, then help and message. The required mark is for the eye; the control says it too (DS-O01). */
export function Field({ label, aria, help, error, children }: Props) {
    return (
        <div className="flex min-w-0 flex-col gap-2 wrap-anywhere">
            <label htmlFor={aria.id} className="field-label text-label font-medium text-foreground">
                {label}
                {aria["aria-required"] && (
                    <span aria-hidden className="field-required">
                        {" *"}
                    </span>
                )}
            </label>
            {children}
            <FieldMessages id={aria.id} help={help} error={error} />
        </div>
    );
}
