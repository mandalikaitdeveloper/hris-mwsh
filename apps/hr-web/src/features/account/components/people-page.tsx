import { Button } from "@hris/ui/button";
import { cn, focusRing } from "@hris/ui/cn";
import { CodeBadge } from "@hris/ui/code-badge";
import { columnHelper, DataTable } from "@hris/ui/data-table";
import { StatusBadge } from "@hris/ui/status-badge";
import { type ActiveContext, company, group } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus, SearchX, Users } from "lucide-react";
import { lazy, Suspense, useMemo, useState } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { ListCard } from "#/components/layout/list-card";
import { PageTitle } from "#/components/layout/page-title";
import { useRights } from "#/components/layout/use-rights";
import { ACCESS_STATE, ACCESS_TONE, PEOPLE_TEXT } from "../account.labels";
import { operationsOf, personLink } from "../account.mode";
import { accountQueries } from "../account.queries";
import { type PeopleSearch, toQuery } from "../account.schema";
import type { PersonRow } from "../account.server";
import type { ShownLink } from "./access-link-dialog";
import { PeopleFilters } from "./people-filters";
import { useTitleFocus } from "./use-title-focus";

// Loaded when they open, so the list stays small (FA16).
const PersonAddSheet = lazy(() => import("./person-add-sheet").then((part) => ({ default: part.PersonAddSheet })));
const GroupPersonAddSheet = lazy(() =>
    import("./group-person-add-sheet").then((part) => ({ default: part.GroupPersonAddSheet })),
);
const AccessLinkDialog = lazy(() =>
    import("./access-link-dialog").then((part) => ({ default: part.AccessLinkDialog })),
);

type Props = {
    context: ActiveContext;
    search: PeopleSearch;
    /** Writes the list state to the URL. */
    onSearch: (next: Partial<PeopleSearch>) => void;
};

const column = columnHelper<PersonRow>();
const columnsOf = (context: ActiveContext) =>
    column.columns([
        column.accessor("username", {
            header: "Nama Pengguna",
            cell: ({ getValue }) => <CodeBadge className="uppercase">{getValue()}</CodeBadge>,
        }),
        column.accessor("name", {
            header: "Nama",
            cell: ({ row: { original }, getValue }) => (
                <Link
                    {...personLink(context, original.id)}
                    className={cn(
                        "inline-flex min-h-6 items-center rounded-md border border-transparent text-sm font-bold wrap-anywhere text-foreground underline-offset-4 hover:underline",
                        focusRing,
                    )}
                >
                    {getValue()}
                </Link>
            ),
        }),
        column.accessor("role_name", {
            header: context.kind === "group" ? "Role Grup" : "Jabatan",
            cell: ({ getValue }) => getValue() ?? <span className="text-muted-foreground">{PEOPLE_TEXT.none}</span>,
        }),
        column.accessor("access_state", {
            header: "Status Akses",
            cell: ({ getValue }) => (
                <StatusBadge tone={ACCESS_TONE[getValue()]}>{ACCESS_STATE[getValue()]}</StatusBadge>
            ),
        }),
    ]);

/** The people of a Company, or of every Company in the Group mode. */
export function PeoplePage({ context, search, onSearch }: Props) {
    const inGroup = context.kind === "group";
    const companyId = inGroup ? undefined : context.companyId;
    const columns = useMemo(() => columnsOf(companyId ? company(companyId) : group), [companyId]);
    const [adding, setAdding] = useState(false);
    /** The link of a new person. It lives here only, until the dialog closes (FS14). */
    const [link, setLink] = useState<ShownLink>();
    const { titleRef, focusTitle } = useTitleFocus();

    /** `left` is the cursor of the list before the last search. The address drops it a moment later. */
    const [asked, setAsked] = useState<{ q: string; left?: string }>({ q: "" });
    if (asked.left && search.cursor === undefined) setAsked({ q: asked.q });
    const cursor = asked.left === search.cursor ? undefined : search.cursor;
    const ask = (q: string) => {
        if (q === asked.q) return;
        setAsked({ q, left: search.cursor });
        if (search.cursor) onSearch({ cursor: undefined });
    };

    const { rights } = useRights(context);
    const mayAdd = rights !== undefined && can(rights, operationsOf(context).add);
    const people = useQuery({
        ...accountQueries.list(context, toQuery({ ...search, cursor }, asked.q)),
        placeholderData: keepPreviousData,
    });
    const filtered = asked.q !== "" || search.access !== undefined || search.company !== undefined;
    const AddSheet = inGroup ? GroupPersonAddSheet : PersonAddSheet;
    return (
        <div className="flex w-full flex-col gap-5">
            <div className="flex flex-wrap items-center justify-between gap-4">
                <PageTitle
                    title={PEOPLE_TEXT.title}
                    titleRef={titleRef}
                    badge={<ContextBadge />}
                    hint={PEOPLE_TEXT.hint}
                />
                {mayAdd && (
                    <Button onClick={() => setAdding(true)}>
                        <Plus aria-hidden />
                        Tambah Pengguna
                    </Button>
                )}
            </div>
            <ListCard filters={<PeopleFilters inGroup={inGroup} search={search} onSearch={onSearch} onText={ask} />}>
                <DataTable
                    label={PEOPLE_TEXT.title}
                    columns={columns}
                    rows={people.data?.items}
                    getRowId={(row) => row.id}
                    pager={{
                        hasPrevious: cursor !== undefined,
                        nextCursor: people.data?.next_cursor,
                        onFirst: () => onSearch({ cursor: undefined }),
                        onNext: (next) => onSearch({ cursor: next }),
                    }}
                    busy={people.isPlaceholderData}
                    error={
                        people.error
                            ? { text: errorText(people.error), onRetry: () => void people.refetch() }
                            : undefined
                    }
                    empty={<Empty filtered={filtered} mayAdd={mayAdd} />}
                />
            </ListCard>
            <Suspense>
                {adding && <AddSheet context={context} onLink={setLink} onClose={() => setAdding(false)} />}
                {link && (
                    <AccessLinkDialog
                        link={link}
                        onClose={() => {
                            setLink(undefined);
                            focusTitle();
                        }}
                    />
                )}
            </Suspense>
        </div>
    );
}

/** The button of the first use is the one in the header: a page has one primary action (DS-B01). */
function Empty({ filtered, mayAdd }: { filtered: boolean; mayAdd: boolean }) {
    const Icon = filtered ? SearchX : Users;
    return (
        <div className="flex flex-col items-center gap-2">
            <span className="rounded-md bg-primary/10 p-2.5 text-primary">
                <Icon aria-hidden className="size-5" />
            </span>
            <p className="font-bold">{filtered ? PEOPLE_TEXT.noMatch : PEOPLE_TEXT.empty}</p>
            {(filtered || mayAdd) && (
                <p className="text-muted-foreground">{filtered ? PEOPLE_TEXT.noMatchHint : PEOPLE_TEXT.emptyHint}</p>
            )}
        </div>
    );
}
