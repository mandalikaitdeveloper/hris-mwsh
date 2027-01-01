import { Alert } from "@hris/ui/alert";
import { Button } from "@hris/ui/button";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Copy, Eye, ShieldCheck, Trash2 } from "lucide-react";
import { useId } from "react";
import { useRights } from "#/components/layout/use-rights";
import { PANEL_TEXT } from "../chart.labels";
import { ORGANIZATION_TEXT } from "../organization.labels";
import { contextOf, type Place } from "../organization.mode";
import { organizationQueries } from "../organization.queries";
import type { CompanyRole, Structure } from "../organization.server";
import { summaryOf } from "../rights";
import { COPY_FROM, RIGHTS_TEXT } from "../rights.labels";
import { DataStates } from "./data-states";
import { HolderList } from "./holder-list";
import { PanelSection, PanelSheet } from "./panel-sheet";

type Props = {
    place: Place;
    role: CompanyRole;
    name: string;
    path: string;
    structure: Structure;
    /** Undefined without the right. */
    onRemove: (() => void) | undefined;
    /** Whether the person may change the rights. */
    mayGrant: boolean;
    /** Opens the rights dialog; `copy` opens the choice of another Jabatan with it. */
    onRights: (copy: boolean) => void;
    onClose: () => void;
};

/** The panel of a Jabatan: what it is, what it may do, who holds it, and its delete (L9). */
export function RolePanel(props: Props) {
    const { place, role, name, path, structure, onRemove, mayGrant, onRights, onClose } = props;
    const read = useQuery(organizationQueries.role(place, role.id));
    const context = contextOf(place);
    const { rights } = useRights(context);
    const reason = useId();
    const readPerson = context.kind === "group" ? "GET /hr/group/accounts/{id}" : "GET /hr/accounts/{id}";
    const rank = structure.positions.find(({ id }) => id === role.position_id)?.rank;
    const facts = [
        [PANEL_TEXT.position, role.position_name],
        [PANEL_TEXT.order, rank],
        [PANEL_TEXT.people, role.people_count],
    ] as const;
    return (
        <PanelSheet title={name} description={path} onClose={onClose}>
            <dl className="grid grid-cols-3 gap-2 text-body">
                {facts.map(([label, value]) => (
                    <div key={label}>
                        <dt className="text-[0.6875rem] font-black tracking-widest text-muted-foreground uppercase">
                            {label}
                        </dt>
                        <dd className="font-bold wrap-anywhere">{value}</dd>
                    </div>
                ))}
            </dl>
            <DataStates read={read}>
                {(data) => {
                    const summary = summaryOf(data.modules, data.keys);
                    return (
                        <>
                            <PanelSection title={PANEL_TEXT.rights}>
                                {data.is_own && <Alert tone="info">{RIGHTS_TEXT.own}</Alert>}
                                {summary.length === 0 ? (
                                    <p className="text-body text-muted-foreground">{ORGANIZATION_TEXT.noRights}</p>
                                ) : (
                                    <ul
                                        aria-label={PANEL_TEXT.rights}
                                        className="rounded-md border border-border text-body"
                                    >
                                        {summary.map(({ label, text }) => (
                                            <li
                                                key={label}
                                                className="flex justify-between gap-2 border-b border-border p-2 last:border-0"
                                            >
                                                <span>{label}</span>
                                                <span className="text-right font-bold">{text}</span>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                                {mayGrant && !data.is_own ? (
                                    <div className="flex flex-wrap gap-2">
                                        <Button onClick={() => onRights(false)}>
                                            <ShieldCheck aria-hidden />
                                            {PANEL_TEXT.grant}
                                        </Button>
                                        {structure.roles.length > 1 && (
                                            <Button variant="outline" onClick={() => onRights(true)}>
                                                <Copy aria-hidden />
                                                {COPY_FROM.jabatan.button}
                                            </Button>
                                        )}
                                    </div>
                                ) : (
                                    <Button variant="outline" className="self-start" onClick={() => onRights(false)}>
                                        <Eye aria-hidden />
                                        {RIGHTS_TEXT.view}
                                    </Button>
                                )}
                            </PanelSection>
                            <PanelSection title={RIGHTS_TEXT.holders}>
                                <HolderList
                                    holders={data.holders}
                                    count={data.people_count}
                                    people={rights && can(rights, readPerson) ? context : undefined}
                                />
                            </PanelSection>
                        </>
                    );
                }}
            </DataStates>
            {onRemove && (
                <div className="flex flex-col items-start gap-2 border-t border-border pt-4">
                    <Button
                        variant="outline"
                        className="text-destructive"
                        disabled={role.people_count > 0}
                        aria-describedby={role.people_count > 0 ? reason : undefined}
                        onClick={onRemove}
                    >
                        <Trash2 aria-hidden />
                        {PANEL_TEXT.removeRole}
                    </Button>
                    {role.people_count > 0 && (
                        <p id={reason} className="text-help text-muted-foreground">
                            {PANEL_TEXT.roleBlocked(role.people_count)}
                        </p>
                    )}
                </div>
            )}
        </PanelSheet>
    );
}
