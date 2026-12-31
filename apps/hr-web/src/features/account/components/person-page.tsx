import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { Skeleton } from "@hris/ui/skeleton";
import { StatusBadge } from "@hris/ui/status-badge";
import type { ActiveContext } from "@hris/web-core/active-context";
import { AppError } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import { useState } from "react";
import { ContextBadge } from "#/components/layout/context-badge";
import { RouteError } from "#/components/layout/route-states";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { ACCESS_STATE, ACCESS_TONE, PEOPLE_TEXT } from "../account.labels";
import { operationsOf, peopleLink } from "../account.mode";
import { accountQueries } from "../account.queries";
import type { Person } from "../account.server";
import { PersonAccess, PersonMenu } from "./person-access";
import { PersonForm } from "./person-form";
import { PersonRoles } from "./person-roles";

type Props = { context: ActiveContext; id: string };

/** One person, the same page in both modes. The Company mode never tells of access beyond it (BR17). */
export function PersonPage({ context, id }: Props) {
    const person = useQuery(accountQueries.detail(context, id));
    if (person.data) return <PersonView key={id} context={context} read={person.data} />;
    return person.error ? <RouteError error={person.error} /> : <PersonSkeleton />;
}

const sameFields = (a: Person, b: Person) =>
    a.name === b.name && a.email === b.email && a.name_from_employee === b.name_from_employee;

function PersonView({ context, read }: { context: ActiveContext; read: Person }) {
    const { rights } = useRights(context);
    const isOwn = useSession().account_id === read.id; // nobody changes the own access (BR8)
    const queryClient = useQueryClient();
    const navigate = useNavigate();
    const detail = accountQueries.detail(context, read.id);
    const [base, setBase] = useState(read);
    const open = !isOwn && read.access_state !== "closed";
    const editing = open && rights !== undefined && can(rights, operationsOf(context).change);
    const watched = useQuery({
        ...accountQueries.watch(context, read.id),
        enabled: editing,
        initialData: read, // the page read it just now
    });
    const latest = watched.data.version > read.version ? watched.data : read;
    const ahead = latest.version > base.version;
    // A role raises the version too, and it is no field of the form. Then only the version moves on, and a draft stays.
    if (ahead && (!editing || sameFields(latest, base))) setBase(latest);
    const newer = ahead && !sameFields(latest, base) ? latest : undefined;

    /** A right given on this page ends a link that nobody used, until a new link replaces it. */
    const [linkEnded, setLinkEnded] = useState(false);
    const show = (person: Person) => queryClient.setQueryData(detail.queryKey, person);
    const reread = async () => {
        await queryClient.cancelQueries({ queryKey: detail.queryKey }); // a read on its way can be older
        return queryClient.query({ ...detail, staleTime: 0 }).then(
            () => true,
            // Without a Jabatan, a person who is no Employee here leaves the Company. Another failure shows later.
            (cause: unknown) => !(cause instanceof AppError && cause.status === 404),
        );
    };
    return (
        <div className="flex h-full w-full flex-col gap-5">
            <header className="flex shrink-0 flex-col items-start gap-2">
                <Button asChild variant="ghost" size="sm" className="-ml-3">
                    <Link {...peopleLink(context)}>
                        <ArrowLeft aria-hidden />
                        Kembali
                    </Link>
                </Button>
                <div className="flex w-full flex-wrap items-center justify-between gap-4">
                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                        <h1
                            tabIndex={-1}
                            className="text-lg font-bold tracking-tight wrap-anywhere outline-none md:text-2xl"
                        >
                            {base.name}
                        </h1>
                        <span className="text-body text-muted-foreground uppercase">{read.username}</span>
                        <StatusBadge tone={ACCESS_TONE[read.access_state]}>
                            {ACCESS_STATE[read.access_state]}
                        </StatusBadge>
                        <ContextBadge />
                    </div>
                    {open && <PersonMenu context={context} person={latest} />}
                </div>
            </header>
            {/* The padding keeps a focus ring inside the scroll box. */}
            <div className="-m-1 flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto p-1">
                {isOwn && <Alert tone="info">{PEOPLE_TEXT.own}</Alert>}
                {editing ? (
                    <PersonForm
                        context={context}
                        base={base}
                        newer={newer}
                        onNewer={setBase}
                        onSaved={(profile) => {
                            const saved = { ...latest, ...profile };
                            show(saved);
                            setBase(saved);
                        }}
                    />
                ) : (
                    <PersonFacts person={latest} />
                )}
                <PersonRoles
                    context={context}
                    person={latest}
                    mayChange={!isOwn}
                    onGiven={(person) => {
                        show(person);
                        setLinkEnded(true);
                    }}
                    reread={reread}
                    onLeft={() => void navigate(peopleLink(context))}
                />
                {open && (
                    <PersonAccess
                        context={context}
                        person={latest}
                        linkEnded={linkEnded && latest.access_state === "no_password"}
                        onLinked={() => setLinkEnded(false)}
                    />
                )}
            </div>
        </div>
    );
}

/** Values that cannot change here, as text (DS-O03). */
function PersonFacts({ person }: { person: Person }) {
    const facts = [
        ["Nama", person.name],
        ["Email", person.email || PEOPLE_TEXT.notFilled],
    ];
    return (
        <dl className="flex flex-col gap-4 rounded-md border border-border bg-card p-4">
            {facts.map(([label, value]) => (
                <div key={label} className="flex flex-col gap-1">
                    <dt className="text-label font-medium text-muted-foreground">{label}</dt>
                    <dd className="text-body wrap-anywhere">{value}</dd>
                </div>
            ))}
        </dl>
    );
}

/** The shape of the page while its record loads (DS-M04). */
export function PersonSkeleton() {
    return (
        <div className="flex w-full flex-col gap-5">
            <Skeleton className="h-10 w-72 max-w-full" />
            <Skeleton className="h-48" />
            <Skeleton className="h-48" />
        </div>
    );
}
