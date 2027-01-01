import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { useQuery } from "@tanstack/react-query";
import { Suspense } from "react";
import { useRights } from "#/components/layout/use-rights";
import { organizationQueries } from "../organization.queries";
import type { StructureSearch } from "../organization.schema";
import { GroupPanel, GroupRoleRightsDialog } from "./lazy-overlays";

type Props = {
    /** The number of Companies. Undefined when it is not known. */
    companies?: number;
    search: StructureSearch;
    onSearch: (next: StructureSearch, replace?: boolean) => void;
};

/** The panel of the Group and the rights dialog of a Group role, both from the address (L14). */
export function GroupOverlays({ companies, search, onSearch }: Props) {
    const { rights } = useRights(group);
    const mayRead = rights !== undefined && can(rights, "GET /hr/group/roles");
    const roles = useQuery({ ...organizationQueries.groupRoles(), enabled: mayRead });
    const roleId = search.group_role;
    if (!mayRead) return null;
    return (
        <Suspense>
            {search.of === "group" && (
                <GroupPanel
                    companies={companies}
                    onRole={(id) => onSearch({ ...search, group_role: id })}
                    onClose={() => onSearch({ company: search.company }, true)}
                />
            )}
            {/* Its own boundary: the panel stays while the dialog loads. An id that the list does not hold opens none. */}
            <Suspense>
                {roleId && roles.data?.some(({ id }) => id === roleId) && (
                    <GroupRoleRightsDialog
                        key={roleId}
                        roleId={roleId}
                        onClose={() => onSearch({ ...search, group_role: undefined }, true)}
                    />
                )}
            </Suspense>
        </Suspense>
    );
}
