import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@hris/ui/dropdown-menu";
import { FormAlert } from "@hris/ui/form-alert";
import type { ActiveContext } from "@hris/web-core/active-context";
import { errorText } from "@hris/web-core/app-error";
import { can } from "@hris/web-core/rights";
import { useMutation } from "@tanstack/react-query";
import { Ellipsis, Link2, LoaderCircle, LogOut, RotateCcwKey } from "lucide-react";
import { lazy, Suspense, useRef, useState } from "react";
import { useRights } from "#/components/layout/use-rights";
import { resetFactorFn } from "../account.functions";
import { LINK_ERRORS, PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { operationsOf, peopleCalls } from "../account.mode";
import type { Person } from "../account.server";
import type { ShownLink } from "./access-link-dialog";
import type { PersonAction } from "./action-dialog";
import { useRefreshPeople } from "./use-refresh-people";
import { useTitleFocus } from "./use-title-focus";

// Loaded when they open, so the page stays small (FA16).
const ActionDialog = lazy(() => import("./action-dialog").then((part) => ({ default: part.ActionDialog })));
const AccessLinkDialog = lazy(() =>
    import("./access-link-dialog").then((part) => ({ default: part.AccessLinkDialog })),
);

type Props = { context: ActiveContext; person: Person };

/** In the Group mode it works in every Company, and the dialog says so (DS-HR05). */
const effectIn = ({ kind }: ActiveContext, effect: string) =>
    kind === "group" ? `${PEOPLE_TEXT.everyCompany} ${effect}` : effect;

type AccessProps = Props & {
    /** The person has no password, and a new right ended the link that they may hold. */
    linkEnded: boolean;
    onLinked: () => void;
};

/** The link for a password, and the end of all access. */
export function PersonAccess({ context, person, linkEnded, onLinked }: AccessProps) {
    const { rights } = useRights(context);
    const refresh = useRefreshPeople();
    const { titleRef, focusTitle } = useTitleFocus();
    /** The link lives here only, until the dialog closes (FS14). */
    const [link, setLink] = useState<ShownLink>();
    const [ending, setEnding] = useState<PersonAction>();
    const calls = peopleCalls(context);
    const issue = useMutation({
        // No answer: the cache of mutations would keep the link. A repeat replaces a link that got lost.
        mutationFn: async () => {
            // The link comes once, so the dialog that shows it must be there first.
            await import("./access-link-dialog");
            setLink({ ...(await calls.issueLink(person.id)), person: person.name });
        },
        onSuccess: onLinked,
    });
    const operations = operationsOf(context);
    const mayLink = rights !== undefined && can(rights, operations.link);
    const mayEnd = rights !== undefined && can(rights, operations.endAccess);
    if (!mayLink && !mayEnd) return null;
    const end = () =>
        setEnding({
            title: PEOPLE_TEXT.end(person.name),
            effect: effectIn(context, PEOPLE_TEXT.endEffect),
            icon: LogOut,
            verb: "Akhiri Semua Akses",
            texts: {
                busy: PEOPLE_TEXT.ending,
                done: PEOPLE_TEXT.ended,
                uncertain: PEOPLE_TEXT.uncertainAction,
                errors: PERSON_ERRORS[context.kind],
            },
            run: () => calls.endAccess(person.id),
        });
    return (
        <section className="flex flex-col gap-3 rounded-md border border-border bg-card p-4">
            <h2 ref={titleRef} tabIndex={-1} className="text-title font-bold outline-none">
                {PEOPLE_TEXT.access}
            </h2>
            {mayLink && <p className="text-help text-muted-foreground">{PEOPLE_TEXT.accessHint}</p>}
            {mayLink && linkEnded && <Alert tone="info">{PEOPLE_TEXT.linkEnded}</Alert>}
            <div className="flex flex-wrap justify-between gap-2">
                {mayLink && (
                    <Button variant="outline" disabled={issue.isPending} onClick={() => issue.mutate()}>
                        {issue.isPending ? (
                            <LoaderCircle aria-hidden className="motion-safe:animate-spin" />
                        ) : (
                            <Link2 aria-hidden />
                        )}
                        {issue.isPending ? PEOPLE_TEXT.linking : "Buat Tautan"}
                    </Button>
                )}
                {mayEnd && (
                    <Button variant="destructive" onClick={end}>
                        <LogOut aria-hidden />
                        Akhiri Semua Akses
                    </Button>
                )}
            </div>
            <FormAlert>{issue.error && errorText(issue.error, LINK_ERRORS[context.kind])}</FormAlert>
            <Suspense>
                {ending && <ActionDialog action={ending} refresh={refresh} onClose={() => setEnding(undefined)} />}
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
        </section>
    );
}

/** The menu of the header: the reset of a lost phone, which only the Group mode has. */
export function PersonMenu({ context, person }: Props) {
    const { rights } = useRights(context);
    const refresh = useRefreshPeople();
    const chosen = useRef(false);
    const [resetting, setResetting] = useState(false);
    if (context.kind !== "group" || !rights || !can(rights, "POST /hr/group/accounts/{id}/second-factor/reset"))
        return null;
    const reset: PersonAction = {
        title: PEOPLE_TEXT.reset(person.name),
        effect: effectIn(context, PEOPLE_TEXT.resetEffect),
        icon: RotateCcwKey,
        verb: "Atur Ulang Verifikasi",
        texts: {
            busy: PEOPLE_TEXT.resetting,
            done: PEOPLE_TEXT.resetDone,
            uncertain: PEOPLE_TEXT.uncertainAction,
            errors: PERSON_ERRORS.group,
        },
        run: () => resetFactorFn({ data: { context: { kind: "group" }, id: person.id } }),
    };
    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger asChild>
                    <Button variant="outline">
                        <Ellipsis aria-hidden />
                        Lainnya
                    </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent
                    // The dialog opens after the menu gave the focus back, so it returns the focus there (DS-A07).
                    onCloseAutoFocus={() => {
                        if (chosen.current) queueMicrotask(() => setResetting(true));
                        chosen.current = false;
                    }}
                >
                    <DropdownMenuItem
                        icon={RotateCcwKey}
                        className="text-destructive"
                        onSelect={() => {
                            chosen.current = true;
                        }}
                    >
                        Atur Ulang Verifikasi
                    </DropdownMenuItem>
                </DropdownMenuContent>
            </DropdownMenu>
            <Suspense>
                {resetting && <ActionDialog action={reset} refresh={refresh} onClose={() => setResetting(false)} />}
            </Suspense>
        </>
    );
}
