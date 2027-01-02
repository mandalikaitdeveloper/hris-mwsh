import type { ActiveContext } from "@hris/web-core/active-context";
import { useQueryClient } from "@tanstack/react-query";
import { PrintPage } from "#/components/print/print-page";
import { REPORT_TEXT } from "#/components/print/report.labels";
import { organizationQueries } from "#/features/organization/organization.queries";
import { PEOPLE_TEXT } from "../account.labels";
import { peopleCalls } from "../account.mode";
import { type PeopleReport, peopleReport } from "../account.schema";

/** The printed list of people. The request holds the id of a Company, so its name comes from the API. */
export function PeoplePrint({ context }: { context: ActiveContext }) {
    const queryClient = useQueryClient();
    const nameOf = async (companyId?: string) =>
        companyId ? (await queryClient.query(organizationQueries.company(companyId)))[0]?.label : undefined;
    const print = async (request: PeopleReport) => {
        const { q, access, company_id, ids } = request;
        const company = await nameOf(company_id);
        const answer = await peopleCalls(context).print(request);
        const { filter } = PEOPLE_TEXT;
        const filters = [
            q && REPORT_TEXT.search(q),
            access && filter.access(access),
            company && filter.company(company),
            ids && REPORT_TEXT.selected(ids.length),
        ];
        return { ...answer, filters: filters.filter((text) => text !== undefined) };
    };
    return <PrintPage title={PEOPLE_TEXT.title} schema={peopleReport} print={print} />;
}
