import { Button } from "@hris/ui/button";
import type { ActiveContext } from "@hris/web-core/active-context";
import { ERROR_TEXT } from "@hris/web-core/messages";
import { can } from "@hris/web-core/rights";
import { Pencil, Plus, UserMinus } from "lucide-react";
import { lazy, type ReactNode, type Ref, Suspense, useState } from "react";
import { useSession } from "#/components/layout/session-context";
import { useRights } from "#/components/layout/use-rights";
import { GROUP_ROLE_TEXT } from "#/features/organization/rights.labels";
import { takeGroupRoleFn } from "../account.functions";
import { PEOPLE_TEXT, PERSON_ERRORS } from "../account.labels";
import { operationsOf, peopleCalls } from "../account.mode";
import type { ChangedRole, CompanyRole, Person } from "../account.server";
import type { PersonAction } from "./action-dialog";
import { useRefreshPeople } from "./use-refresh-people";
import { useTitleFocus } from "./use-title-focus";

// Loaded when they open, so the page stays small (FA16).
const ActionDialog = lazy(() => import("./action-dialog").then((part) => ({ default: part.ActionDialog })));
const PersonRoleSheet = lazy(() => import("./person-role-sheet").then((part) => ({ default: part.PersonRoleSheet })));
const PersonGroupRoleSheet = lazy(() =>
    import("./person-group-role-sheet").then((part) => ({ default: part.PersonGroupRoleSheet })),
);

type Props = {
    context: ActiveContext;
    /** The newest answer, not the one of the open form: a role is no field of it. */
    person: Person;
    /** False for the own Account (BR8). */
    mayChange: boolean;
    /** A role was given: the person of the answer takes the place of the one that the page shows. */
    onGiven: (person: Person) => void;
    /** Reads the person after a role went away. It answers whether the person is still here. */
    reread: () => Promise<boolean>;
    onLeft: () => void;
};

const Section = ({
    title,
    titleRef,
    children,
}: {
    title: string;
    titleRef: Ref<HTMLHeadingElement>;
    children: ReactNode;
}) => (
    <section className="flex flex-col gap-3 rounded-md border border-border bg-card p-4">
        <h2 ref={titleRef} tabIndex={-1} className="text-title font-bold outline-none">
            {title}
        </h2>
        {children}
    </section>
);

type LineProps = {
    /** What the line is about, for the names of its buttons. */
    changeName: string;
    takeName: string;
    onChange?: () => void;
    onTake?: () => void;
    children: ReactNode;
};
const Line = ({ changeName, takeName, onChange, onTake, children }: LineProps) => (
    <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0 text-body wrap-anywhere">{children}</div>
        <div className="flex flex-wrap gap-2">
            {onChange && (
                <Button variant="outline" size="sm" aria-label={changeName} onClick={onChange}>
                    <Pencil aria-hidden />
                    Ubah
                </Button>
            )}
            {onTake && (
                <Button variant="destructive" size="sm" aria-label={takeName} onClick={onTake}>
                    <UserMinus aria-hidden />
                    Keluarkan
                </Button>
            )}
        </div>
    </div>
);

/** The Jabatan in each Company, and in the Group mode the Group role beside them (BR10). */
export function PersonRoles(props: Props) {
    return (
        <>
            {props.context.kind === "group" && <GroupRole {...props} />}
            <CompanyRoles {...props} />
        </>
    );
}

function CompanyRoles({ context, person, mayChange, onGiven, reread, onLeft }: Props) {
    const { companies } = useSession();
    const { rights } = useRights(context);
    const refresh = useRefreshPeople();
    const { titleRef, focusTitle } = useTitleFocus();
    const [giving, setGiving] = useState<{ role?: CompanyRole }>();
    const [taking, setTaking] = useState<PersonAction>();
    const inGroup = context.kind === "group";
    const operations = operationsOf(context);
    // A closed Account can only lose a role.
    const mayGive = mayChange && person.access_state !== "closed" && !!rights && can(rights, operations.giveRole);
    const mayTake = mayChange && !!rights && can(rights, operations.takeRole);
    const companyName = ({ company_id, company_name }: CompanyRole) =>
        company_name ?? companies.find(({ id }) => id === company_id)?.name ?? "";

    const showGiven = (company: { id: string; name: string | null }, { id, name, version }: ChangedRole) => {
        const given = { company_id: company.id, company_name: company.name, role_id: id, role_name: name };
        const known = person.roles.some(({ company_id }) => company_id === company.id);
        const roles = known
            ? person.roles.map((role) => (role.company_id === company.id ? given : role))
            : [...person.roles, given];
        onGiven({ ...person, roles, version });
        focusTitle();
    };
    const take = (role: CompanyRole) => {
        let stays = true;
        setTaking({
            title: PEOPLE_TEXT.take(person.name, companyName(role)),
            effect: PEOPLE_TEXT.takeEffect,
            icon: UserMinus,
            verb: "Keluarkan",
            texts: {
                busy: PEOPLE_TEXT.taking,
                done: PEOPLE_TEXT.taken(person.name),
                uncertain: PEOPLE_TEXT.uncertainPerson,
                errors: PERSON_ERRORS[context.kind],
            },
            needsReason: inGroup,
            run: async (reason) => {
                const removal = { company_id: role.company_id, version: person.version, reason };
                await peopleCalls(context).takeRole(person.id, removal);
                stays = await reread();
            },
            onDone: () => (stays ? focusTitle() : onLeft()),
        });
    };
    return (
        <Section title="Jabatan" titleRef={titleRef}>
            {person.roles.length === 0 && <p className="text-body text-muted-foreground">{PEOPLE_TEXT.noRole}</p>}
            {person.roles.map((role) => (
                <Line
                    key={role.company_id}
                    changeName={`Ubah Jabatan di ${companyName(role)}`}
                    takeName={`Keluarkan dari ${companyName(role)}`}
                    onChange={mayGive ? () => setGiving({ role }) : undefined}
                    onTake={mayTake ? () => take(role) : undefined}
                >
                    <p className="font-semibold">{companyName(role)}</p>
                    <p>{role.role_name}</p>
                </Line>
            ))}
            {mayGive && (inGroup || person.roles.length === 0) && (
                <Button variant="outline" className="self-start" onClick={() => setGiving({})}>
                    <Plus aria-hidden />
                    Beri Jabatan
                </Button>
            )}
            <Suspense>
                {giving && (
                    <PersonRoleSheet
                        context={context}
                        person={person}
                        role={giving.role}
                        onGiven={showGiven}
                        onClose={() => setGiving(undefined)}
                    />
                )}
                {taking && <ActionDialog action={taking} refresh={refresh} onClose={() => setTaking(undefined)} />}
            </Suspense>
        </Section>
    );
}

function GroupRole({ context, person, mayChange, onGiven, reread }: Props) {
    const { rights } = useRights(context);
    const refresh = useRefreshPeople();
    const { titleRef, focusTitle } = useTitleFocus();
    const [giving, setGiving] = useState(false);
    const [taking, setTaking] = useState<PersonAction>();
    const role = person.group_role;
    // Nobody gives or takes the system role here (AB5).
    const changeable = mayChange && !role?.is_system && rights !== undefined;
    const mayGive =
        changeable && person.access_state !== "closed" && can(rights, "PUT /hr/group/accounts/{id}/group-role");
    const mayTake = changeable && can(rights, "DELETE /hr/group/accounts/{id}/group-role");

    const showGiven = ({ id, name, version }: ChangedRole) => {
        onGiven({ ...person, group_role: { id, name, is_system: false }, version });
        focusTitle();
    };
    const take = (name: string) =>
        setTaking({
            title: PEOPLE_TEXT.takeGroupRole(person.name, name),
            effect: `${GROUP_ROLE_TEXT.hint} ${PEOPLE_TEXT.takeGroupRoleEffect}`, // DS-HR05
            icon: UserMinus,
            verb: "Keluarkan",
            texts: {
                busy: PEOPLE_TEXT.taking,
                done: PEOPLE_TEXT.taken(person.name),
                uncertain: PEOPLE_TEXT.uncertainPerson,
                errors: PERSON_ERRORS.group,
            },
            needsReason: true,
            run: async (reason) => {
                const removal = { id: person.id, version: person.version, reason };
                await takeGroupRoleFn({ data: { context: { kind: "group" }, ...removal } });
                await reread();
            },
            onDone: focusTitle,
        });
    return (
        <Section title="Role Grup" titleRef={titleRef}>
            {role ? (
                <Line
                    changeName="Ubah Role Grup"
                    takeName="Keluarkan dari Role Grup"
                    onChange={mayGive ? () => setGiving(true) : undefined}
                    onTake={mayTake ? () => take(role.name) : undefined}
                >
                    <p>{role.name}</p>
                    {role.is_system && <p className="text-help text-muted-foreground">{ERROR_TEXT.system_role}</p>}
                </Line>
            ) : (
                <>
                    <p className="text-body text-muted-foreground">{PEOPLE_TEXT.noGroupRole}</p>
                    {mayGive && (
                        <Button variant="outline" className="self-start" onClick={() => setGiving(true)}>
                            <Plus aria-hidden />
                            Beri Role Grup
                        </Button>
                    )}
                </>
            )}
            <Suspense>
                {giving && (
                    <PersonGroupRoleSheet person={person} onGiven={showGiven} onClose={() => setGiving(false)} />
                )}
                {taking && <ActionDialog action={taking} refresh={refresh} onClose={() => setTaking(undefined)} />}
            </Suspense>
        </Section>
    );
}
