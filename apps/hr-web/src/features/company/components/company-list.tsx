import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { CodeBadge } from "@hris/ui/code-badge";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import { StatusBadge } from "@hris/ui/status-badge";
import { group } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Building2, Plus, SearchX } from "lucide-react";
import { lazy, Suspense, useState } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { ListCard } from "#/components/layout/list-card";
import { PageTitle } from "#/components/layout/page-title";
import { useRights } from "#/components/layout/use-rights";
import { useReports } from "#/components/print/use-reports";
import { pagerOf } from "#/lib/list-place";
import { useSelection } from "#/lib/use-selection";
import { COMPANY_STATUS, COMPANY_TEXT, STATUS_TONE } from "../company.labels";
import { exportCompaniesFn } from "../company.functions";
import { companyQueries } from "../company.queries";
import { type CompanySearch, companySearch, toQuery, toReport } from "../company.schema";
import type { CompanyRow } from "../company.server";
import { CompanyFilters } from "./company-filters";
import { CompanyLogo } from "./company-logo";

// Loaded when it opens, so the list stays small (FA16).
const CompanyAddSheet = lazy(() => import("./company-add-sheet").then((part) => ({ default: part.CompanyAddSheet })));

type Props = {
    search: CompanySearch;
    /** Writes the list state to the URL. */
    onSearch: (next: Partial<CompanySearch>) => void;
};

const column = columnHelper<CompanyRow>();
/** The ids are the columns of the reports of the API. */
const columns = column.columns([
    column.accessor("code", {
        header: "Kode",
        meta: { sortable: true },
        cell: ({ getValue }) => <CodeBadge>{getValue()}</CodeBadge>,
    }),
    column.accessor("name", {
        header: "Nama",
        meta: { sortable: true, identifier: true },
        cell: ({ row: { original }, getValue }) => (
            <Link
                to="/group/companies/$companyId"
                params={{ companyId: original.id }}
                className={cn(
                    "inline-flex min-h-6 items-center gap-3 rounded-md border border-transparent text-sm font-bold text-primary underline-offset-4 hover:underline",
                    focusRing,
                )}
            >
                <CompanyLogo name={getValue()} url={original.logo_url} />
                <span className="wrap-anywhere">{getValue()}</span>
            </Link>
        ),
    }),
    column.accessor("status", {
        header: "Status",
        meta: { sortable: true },
        cell: ({ getValue }) => <StatusBadge tone={STATUS_TONE[getValue()]}>{COMPANY_STATUS[getValue()]}</StatusBadge>,
    }),
]);

export function CompanyList({ search, onSearch }: Props) {
    const [adding, setAdding] = useState(false);
    const { rights } = useRights(group);
    const mayAdd = rights !== undefined && can(rights, "POST /hr/group/companies");
    const mayExport = rights !== undefined && can(rights, "POST /hr/group/companies/export");
    const query = toQuery(search);
    const companies = useQuery({ ...companyQueries.list(group, query), placeholderData: keepPreviousData });
    const selection = useSelection(query.q, query.status, query.sort);
    const reports = useReports({
        file: "perusahaan",
        path: "/group/print/companies",
        total: companies.data?.total,
        selected: selection.ids,
        request: (shown) => toReport(query, selection.ids, shown),
        makeCsv: (report) => exportCompaniesFn({ data: { context: { kind: "group" }, report } }),
    });
    const filtered = search.q !== undefined || search.status !== undefined;
    const addButton = (
        <Button onClick={() => setAdding(true)}>
            <Plus aria-hidden />
            Tambah Perusahaan
        </Button>
    );
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <PageTitle title={COMPANY_TEXT.listTitle} badge={<ContextBadge />} hint={COMPANY_TEXT.listHint} />
                {mayAdd && addButton}
            </div>
            <ListCard filters={<CompanyFilters search={search} onSearch={onSearch} />}>
                {reports.problem}
                <DataTable
                    name="companies"
                    label={COMPANY_TEXT.listTitle}
                    columns={columns}
                    rows={companies.data?.items}
                    getRowId={(row) => row.id}
                    total={companies.data?.total}
                    nameOf={(row) => row.name}
                    sort={query.sort}
                    onSort={(sort) => onSearch({ sort: companySearch.parse({ sort }).sort, page: undefined })}
                    onReload={() => void companies.refetch()}
                    detail={{
                        link: ({ id }, icon) => (
                            <Link to="/group/companies/$companyId" params={{ companyId: id }}>
                                {icon}
                            </Link>
                        ),
                    }}
                    selection={mayExport ? selection : undefined}
                    reports={mayExport ? reports.buttons : undefined}
                    pager={pagerOf(query, onSearch)}
                    busy={companies.isPlaceholderData}
                    error={
                        companies.error
                            ? { text: errorText(companies.error), onRetry: () => void companies.refetch() }
                            : undefined
                    }
                    empty={<Empty filtered={filtered} mayAdd={mayAdd} />}
                />
            </ListCard>
            <Suspense>{adding && <CompanyAddSheet onClose={() => setAdding(false)} />}</Suspense>
        </div>
    );
}

/** The button of the first use is the one in the header: a page has one primary action (DS-B01). */
function Empty({ filtered, mayAdd }: { filtered: boolean; mayAdd: boolean }) {
    const Icon = filtered ? SearchX : Building2;
    return (
        <div className="flex flex-col items-center gap-2">
            <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <p className="font-bold">{filtered ? COMPANY_TEXT.noMatch : COMPANY_TEXT.empty}</p>
            {(filtered || mayAdd) && (
                <p className="text-muted-foreground">{filtered ? COMPANY_TEXT.noMatchHint : COMPANY_TEXT.emptyHint}</p>
            )}
        </div>
    );
}
