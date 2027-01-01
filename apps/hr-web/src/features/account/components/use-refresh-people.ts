import { companyQueries } from "#/features/company/company.queries";
import { EVERY_STRUCTURE } from "#/features/organization/organization.queries";
import { useRefresh } from "#/features/session/use-refresh";
import { EVERY_PERSON } from "../account.queries";

/** After a change of a person. The structure and the roles count their holders, and the Group start its steps. The keys name nobody (FD10). */
export function useRefreshPeople() {
    const refresh = useRefresh();
    return () => refresh(EVERY_PERSON, EVERY_STRUCTURE, companyQueries.setup().queryKey);
}
