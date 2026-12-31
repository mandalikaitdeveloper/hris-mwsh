import { SearchChoice } from "@hris/ui/search-choice";
import { useQuery } from "@tanstack/react-query";
import { Building2 } from "lucide-react";
import { COMPANY_TEXT } from "#/features/company/company.labels";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { organizationQueries } from "../organization.queries";
import type { CompanySearch } from "../organization.schema";
import { DataStates, EmptyState } from "./data-states";
import { PageHeader } from "./page-header";
import { StructurePage } from "./structure-page";
import { useCompanySearch } from "./use-company-search";

type Props = {
    search: CompanySearch;
    /** Writes the chosen Company to the URL. */
    onSearch: (next: CompanySearch) => void;
};

/** The Group mode prepares the structure of each Company, one at a time (ADR 0008). */
export function GroupStructurePage({ search, onSearch }: Props) {
    const first = useQuery(organizationQueries.companies(""));
    const named = useQuery({
        ...organizationQueries.company(search.company ?? ""),
        enabled: search.company !== undefined,
    });
    const company = search.company
        ? [...(named.data ?? []), ...(first.data ?? [])].find(({ id }) => id === search.company)
        : first.data?.[0];
    const companyId = search.company ?? company?.id;
    const choice = useCompanySearch(company);
    if (!companyId)
        return (
            <div className="flex w-full flex-col gap-5">
                <PageHeader title={ORGANIZATION_TEXT.title} />
                <DataStates read={first}>
                    {() => <EmptyState icon={Building2} title={COMPANY_TEXT.empty} hint={COMPANY_TEXT.emptyHint} />}
                </DataStates>
            </div>
        );
    return (
        <StructurePage
            key={companyId} // another Company starts without the search and the open rows of this one
            place={{ mode: "group", companyId }}
            companyName={company?.label}
            choice={
                <SearchChoice
                    {...choice}
                    label="Perusahaan"
                    searchLabel="Cari perusahaan"
                    placeholder="Pilih perusahaan"
                    emptyText={COMPANY_TEXT.noMatch}
                    value={companyId}
                    onChange={(next) => onSearch({ company: next })}
                    className="md:w-72"
                />
            }
        />
    );
}
