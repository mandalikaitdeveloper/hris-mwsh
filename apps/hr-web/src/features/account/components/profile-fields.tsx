import { TextField } from "@hris/ui/text-field";
import type { Control, FieldPath, FieldValues } from "react-hook-form";
import type { PersonForm } from "../account.schema";

type Props<T extends FieldValues> = {
    control: Control<T>;
    /** While the request runs: a change that is typed now would be lost with the answer. */
    readOnly: boolean;
    /** The name of an Employee is text here. */
    withName?: boolean;
};

/** `autoComplete` is off: the browser would offer the data of the signed-in person, not of this one (FF09). */
export function ProfileFields<T extends PersonForm>({ control, readOnly, withName = true }: Props<T>) {
    const shared = { control, readOnly, autoComplete: "off" };
    // reason: each form here has the fields of PersonForm
    const at = (name: keyof PersonForm) => name as FieldPath<T>;
    return (
        <>
            {withName && <TextField {...shared} name={at("name")} label="Nama" required />}
            <TextField {...shared} name={at("email")} label="Email" type="email" />
        </>
    );
}
