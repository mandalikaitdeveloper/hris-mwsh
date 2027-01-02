import { PrintPage } from "#/components/print/print-page";
import { REPORT_TEXT } from "#/components/print/report.labels";
import { printCompaniesFn } from "../company.functions";
import { COMPANY_STATUS, COMPANY_TEXT } from "../company.labels";
import { type CompanyReport, companyReport } from "../company.schema";

async function print(report: CompanyReport) {
    const answer = await printCompaniesFn({ data: { context: { kind: "group" }, report } });
    const { q, status, ids } = report;
    const filters = [
        q && REPORT_TEXT.search(q),
        status && COMPANY_TEXT.statusFilter(COMPANY_STATUS[status]),
        ids && REPORT_TEXT.selected(ids.length),
    ];
    return { ...answer, filters: filters.filter((text) => text !== undefined) };
}

/** The printed list of Companies. */
export const CompanyPrint = () => <PrintPage title={COMPANY_TEXT.listTitle} schema={companyReport} print={print} />;
