import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { SearchChoice } from "@hris/ui/search-choice";
import { errorText } from "@hris/web-core/app-error";
import { useQuery } from "@tanstack/react-query";
import { RotateCw } from "lucide-react";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { useCompanySearch } from "#/features/organization/components/use-company-search";
import { organizationQueries } from "#/features/organization/organization.queries";
import { LOCATION_TEXT } from "../location.labels";

type Props = { value: string | undefined; onChange: (company: string) => void };

/** The Company whose Locations the Group mode shows. It needs no right on the Companies (S27). */
export function CompanyChoice({ value, onChange }: Props) {
    const first = useQuery(organizationQueries.companies(""));
    // A Company of the address can be missing in the first 20.
    const named = useQuery({ ...organizationQueries.company(value ?? ""), enabled: value !== undefined });
    const chosen = [...(named.data ?? []), ...(first.data ?? [])].find(({ id }) => id === value);
    const choice = useCompanySearch(chosen);
    // A name that the first options hold needs no lookup, so its failure says nothing.
    const nameError = chosen ? null : named.error;
    const error = first.error ?? nameError;
    const retry = () => {
        if (first.error) void first.refetch();
        if (nameError) void named.refetch();
    };
    return (
        <>
            <SearchChoice
                {...choice}
                label={LOCATION_TEXT.companyFilter}
                searchLabel="Cari perusahaan"
                placeholder="Pilih perusahaan"
                emptyText={COMPANY_TEXT.noMatch}
                value={value ?? ""}
                onChange={onChange}
                className="h-9 min-h-9 md:w-64"
            />
            {error && (
                <Alert>
                    {errorText(error)}
                    <Button variant="outline" onClick={retry}>
                        <RotateCw aria-hidden />
                        Coba Lagi
                    </Button>
                </Alert>
            )}
        </>
    );
}
