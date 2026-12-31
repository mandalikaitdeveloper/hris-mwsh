import { group } from "@hris/web-core/active-context";
import { can } from "@hris/web-core/rights";
import { startQuery } from "@hris/web-core/start-query";
import { createFileRoute } from "@tanstack/react-router";
import { groupRights, useRights } from "#/components/layout/use-rights";
import { GroupStart } from "#/features/company/components/group-start";
import { companyQueries } from "#/features/company/company.queries";
import { StartPage } from "#/features/session/components/start-page";
import { SHELL_TEXT } from "#/features/session/current-session.labels";
import { pageHead } from "#/lib/page-head";

const READ_SETUP = "GET /hr/group/setup";

export const Route = createFileRoute("/(app)/group/")({
    loader: ({ context: { queryClient, session } }) => {
        if (can(groupRights(session), READ_SETUP)) return startQuery(queryClient, companyQueries.setup());
    },
    head: ({ matches }) => pageHead(SHELL_TEXT.home, matches),
    component: GroupHome,
});

/** Without the right for the steps, the menu of the person shows as links, without a state. */
function GroupHome() {
    const { rights } = useRights(group);
    return rights && can(rights, READ_SETUP) ? <GroupStart /> : <StartPage mode="group" />;
}
