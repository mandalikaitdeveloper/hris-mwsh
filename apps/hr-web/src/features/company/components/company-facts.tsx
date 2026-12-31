import { COMPANY_TEXT } from "../company.labels";
import type { CompanyForm } from "../company.schema";
import type { CompanyRecord } from "../company.server";
import { FIELD_LABELS } from "./company-fields";

type Props = { company: CompanyRecord; names: readonly (keyof CompanyForm)[] };

/** Values that cannot change here, as text (DS-O03). */
export function CompanyFacts({ company, names }: Props) {
    return (
        <dl className="flex flex-col gap-4">
            {names.map((name) => (
                <div key={name} className="flex flex-col gap-1">
                    <dt className="text-label font-medium text-muted-foreground">{FIELD_LABELS[name]}</dt>
                    <dd className="text-body wrap-anywhere whitespace-pre-line text-foreground">
                        {company[name] || COMPANY_TEXT.notFilled}
                    </dd>
                </div>
            ))}
        </dl>
    );
}
