import type { ActiveContext } from "@hris/web-core/active-context";
import { currentSessionQueries } from "#/features/session/current-session.queries";
import { useRefresh } from "#/features/session/use-refresh";
import { companyQueries } from "../company.queries";

/** After a change of a Company. The switcher shows names of active Companies, so the session reads again too. */
export function useRefreshCompanies(context: ActiveContext) {
    const refresh = useRefresh();
    return () => refresh(companyQueries.all(context), currentSessionQueries.current().queryKey);
}
