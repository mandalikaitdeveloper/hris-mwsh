import { Button } from "@hris/ui/button";
import { SearchChoice } from "@hris/ui/search-choice";
import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Building2, Copy } from "lucide-react";
import { useRights } from "#/components/layout/use-rights";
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
    const { rights } = useRights(group);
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
            copy={
                rights !== undefined &&
                can(rights, "POST /hr/group/organization/copy/preview") && (
                    <Button asChild variant="outline">
                        <Link to="/group/organization/copy" search={{ company: companyId }}>
                            <Copy aria-hidden />
                            Salin dari Perusahaan Lain
                        </Link>
                    </Button>
                )
            }
        />
    );
}
