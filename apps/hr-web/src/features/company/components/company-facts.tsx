import { COMPANY_TEXT } from "../company.labels";
import type { CompanyForm } from "../company.schema";
import type { CompanyRecord } from "../company.server";
import { FIELD_LABELS } from "./company-fields";

type Props = { company: CompanyRecord; names: readonly (keyof CompanyForm)[] };

/** Values that cannot change here, as text (DS-O03). */
export function CompanyFacts({ company, names }: Props) {
    return (
        // One fact alone is a cell of the grid of the form.
        <dl className={names.length > 1 ? "grid gap-4 lg:grid-cols-2" : "grid gap-4"}>
            {names.map((name) => (
                <div
                    key={name}
                    className={name === "address" ? "flex flex-col gap-1 lg:col-span-2" : "flex flex-col gap-1"}
                >
                    <dt className="field-label">{FIELD_LABELS[name]}</dt>
                    <dd className="text-body wrap-anywhere whitespace-pre-line text-foreground">
                        {company[name] || COMPANY_TEXT.notFilled}
                    </dd>
                </div>
            ))}
        </dl>
    );
}
