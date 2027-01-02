/**
 * The menu of both modes, in the order of `docs/modules/organization/ui.md`. An entry comes with its page: it names the
 * operation that fills the page, and hides without that right (FS12).
 */
import type { ActiveContext } from "@hris/web-core/active-context";
import { can, type Rights } from "@hris/web-core/rights";
import { Building2, type LucideIcon, MapPin, Network, Users } from "lucide-react";
import type { FileRouteTypes } from "#/routeTree.gen";

export type NavGroup = "main" | "organization" | "access";

/** The groups of the menu, in the order of the work (DS-L06). Beranda leads the first one. */
export const NAV_GROUPS: readonly NavGroup[] = ["main", "organization", "access"];

type Operation = Parameters<typeof can>[1];

/** A page with more than one operation opens with any of them: each part of it checks its own. */
export type Operations = Operation | readonly Operation[];

export const canAny = (rights: Rights, operations: Operations) =>
    [operations].flat().some((operation) => can(rights, operation));

export type NavEntry = {
    /** The same list has the same name in both modes, so a switch of the context can keep it (DS-HR04). */
    screen: string;
    label: string;
    group: NavGroup;
    icon: LucideIcon;
    operation: Operations;
    to: FileRouteTypes["to"];
};

const NAVIGATION: Record<ActiveContext["kind"], readonly NavEntry[]> = {
    group: [
        {
            screen: "companies",
            group: "main",
            label: "Perusahaan",
            icon: Building2,
            operation: "GET /hr/group/companies",
            to: "/group/companies",
        },
        {
            screen: "organization",
            group: "organization",
            label: "Struktur Organisasi",
            icon: Network,
            operation: ["GET /hr/group/companies/{company_id}/organization", "GET /hr/group/roles"],
            to: "/group/organization",
        },
        {
            screen: "locations",
            group: "organization",
            label: "Lokasi",
            icon: MapPin,
            operation: "GET /hr/group/companies/{company_id}/locations",
            to: "/group/locations",
        },
        {
            screen: "accounts",
            group: "access",
            label: "Pengguna",
            icon: Users,
            operation: "POST /hr/group/accounts/search",
            to: "/group/accounts",
        },
    ],
    company: [
        {
            screen: "profile",
            group: "main",
            label: "Profil Perusahaan",
            icon: Building2,
            operation: "GET /hr/company",
            to: "/c/$companyId/profile",
        },
        {
            screen: "organization",
            group: "organization",
            label: "Struktur Organisasi",
            icon: Network,
            operation: "GET /hr/organization",
            to: "/c/$companyId/organization",
        },
        {
            screen: "locations",
            group: "organization",
            label: "Lokasi",
            icon: MapPin,
            operation: "GET /hr/locations",
            to: "/c/$companyId/locations",
        },
        {
            screen: "accounts",
            group: "access",
            label: "Pengguna",
            icon: Users,
            operation: "POST /hr/accounts/search",
            to: "/c/$companyId/accounts",
        },
    ],
};

export const homeOf = (context: ActiveContext) => (context.kind === "group" ? "/group" : `/c/${context.companyId}`);

export const addressOf = ({ to }: Pick<NavEntry, "to">, context: ActiveContext): string =>
    context.kind === "group" ? to : to.replace("$companyId", context.companyId);

export const entriesOf = (context: ActiveContext, rights: Rights | undefined) =>
    rights ? NAVIGATION[context.kind].filter(({ operation }) => canAny(rights, operation)) : [];

/** The entry of an address, also on a page below it. */
export const entryAt = (context: ActiveContext, path: string) =>
    NAVIGATION[context.kind].find((entry) => `${path}/`.startsWith(`${addressOf(entry, context)}/`));

/**
 * Where a switch leads: the same screen in the new context, else its start page (DS-HR04). It asks for the rights there
 * only when that context has the screen.
 */
export async function switchAddress(
    from: NavEntry | undefined,
    target: ActiveContext,
    rightsOf: (context: ActiveContext) => Promise<Rights | undefined>,
) {
    const same = NAVIGATION[target.kind].find(({ screen }) => screen === from?.screen);
    if (!same) return homeOf(target);
    const rights = await rightsOf(target);
    return rights && canAny(rights, same.operation) ? addressOf(same, target) : homeOf(target);
}
