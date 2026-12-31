import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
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
import { useRights } from "#/components/layout/use-rights";
import { COMPANY_STATUS, COMPANY_TEXT, STATUS_TONE } from "../company.labels";
import { companyQueries } from "../company.queries";
import type { CompanySearch } from "../company.schema";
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
const columns = column.columns([
    column.accessor("name", {
        header: "Nama",
        cell: ({ row: { original }, getValue }) => (
            <Link
                to="/group/companies/$companyId"
                params={{ companyId: original.id }}
                className={cn(
                    "inline-flex min-h-6 items-center gap-3 rounded-md border border-transparent text-sm font-bold text-foreground underline-offset-4 hover:underline",
                    focusRing,
                )}
            >
                <CompanyLogo name={getValue()} url={original.logo_url} />
                <span className="wrap-anywhere">{getValue()}</span>
            </Link>
        ),
    }),
    column.accessor("code", { header: "Kode", cell: ({ getValue }) => getValue() }),
    column.accessor("status", {
        header: "Status",
        cell: ({ getValue }) => <StatusBadge tone={STATUS_TONE[getValue()]}>{COMPANY_STATUS[getValue()]}</StatusBadge>,
    }),
]);

export function CompanyList({ search, onSearch }: Props) {
    const [adding, setAdding] = useState(false);
    const { rights } = useRights(group);
    const mayAdd = rights !== undefined && can(rights, "POST /hr/group/companies");
    const companies = useQuery({ ...companyQueries.list(group, search), placeholderData: keepPreviousData });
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
                <div className="flex flex-col gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                        <h1 tabIndex={-1} className="text-2xl font-bold tracking-tight outline-none">
                            {COMPANY_TEXT.listTitle}
                        </h1>
                        <ContextBadge />
                    </div>
                    <p className="text-body text-muted-foreground">{COMPANY_TEXT.listHint}</p>
                </div>
                {mayAdd && addButton}
            </div>
            <CompanyFilters search={search} onSearch={onSearch} />
            <DataTable
                label={COMPANY_TEXT.listTitle}
                columns={columns}
                rows={companies.data?.items}
                getRowId={(row) => row.id}
                pager={{
                    hasPrevious: search.cursor !== undefined,
                    nextCursor: companies.data?.next_cursor,
                    onFirst: () => onSearch({ cursor: undefined }),
                    onNext: (cursor) => onSearch({ cursor }),
                }}
                busy={companies.isPlaceholderData}
                error={
                    companies.error
                        ? { text: errorText(companies.error), onRetry: () => void companies.refetch() }
                        : undefined
                }
                empty={<Empty filtered={filtered} mayAdd={mayAdd} />}
            />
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
