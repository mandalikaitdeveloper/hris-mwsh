import { TextField } from "@hris/ui/text-field";
import { TextareaField } from "@hris/ui/textarea-field";
import type { Control } from "react-hook-form";
import { COMPANY_TEXT } from "../company.labels";
import type { CompanyForm } from "../company.schema";

/** In the order of the form. The line above the button uses the same names (DS-O04). */
export const FIELD_LABELS: Record<keyof CompanyForm, string> = {
    code: "Kode",
    name: "Nama",
    address: "Alamat",
    phone: "Telepon",
    email: "Email",
};

type Props = {
    control: Control<CompanyForm>;
    /** The Company mode shows the code as text (BR3). */
    withCode: boolean;
    /** While the request runs: a change that is typed now would be lost with the answer. */
    readOnly: boolean;
};

/** `autoComplete` is off: the browser would offer the contact of the person, not of the Company (FF09). */
export function CompanyFields({ control, withCode, readOnly }: Props) {
    const shared = { control, readOnly, autoComplete: "off" };
    return (
        <>
            {withCode && (
                <TextField {...shared} name="code" label={FIELD_LABELS.code} help={COMPANY_TEXT.codeHelp} required />
            )}
            <TextField {...shared} name="name" label={FIELD_LABELS.name} required />
            {/* Over both columns where the parent is a grid (DS-L07). */}
            <div className="lg:col-span-2">
                <TextareaField {...shared} name="address" label={FIELD_LABELS.address} />
            </div>
            <TextField {...shared} name="phone" label={FIELD_LABELS.phone} type="tel" />
            <TextField {...shared} name="email" label={FIELD_LABELS.email} type="email" />
        </>
    );
}
