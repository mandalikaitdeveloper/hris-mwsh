import { company, group } from "@hris/web-core/active-context";
import { screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { offerPrint } from "#/components/print/print-channel";
import { companyOptionsFn } from "#/features/organization/organization.functions";
import { COMPANY, OTHER_COMPANY } from "../../../../test/mock-api";
import { renderScreen } from "../../../../test/screen";
import * as functions from "../account.functions";
import { PERSON } from "../fake-people";
import { PeoplePrint } from "./people-print";

// In the browser a server function is a network call, so this is the network boundary (FQ03).
vi.mock("../account.functions");
vi.mock("#/features/organization/organization.functions");
const server = vi.mocked(functions);
const ANSWER = {
    columns: [{ key: "name", label: "Nama" }],
    rows: [["Budi Santoso"]],
    total: 1,
    printed_at: "2027-01-02T01:30:00Z",
};
const REPORT = {
    q: "bud",
    access: "active",
    company_id: OTHER_COMPANY,
    sort: "name",
    ids: [PERSON],
    columns: ["name"],
};
let list: ReturnType<typeof offerPrint>;

beforeEach(() => {
    vi.resetAllMocks();
    vi.stubGlobal("print", vi.fn());
    Object.defineProperty(document, "fonts", { value: { ready: Promise.resolve() }, configurable: true }); // not in happy-dom
    server.printPeopleFn.mockResolvedValue(ANSWER);
    server.printGroupPeopleFn.mockResolvedValue(ANSWER);
    vi.mocked(companyOptionsFn).mockResolvedValue([{ id: OTHER_COMPANY, label: "PT Contoh Dua", hint: "PTB" }]);
});
afterEach(() => {
    list.close();
    vi.unstubAllGlobals();
});
const offer = (request: object) => {
    list = offerPrint(request);
    window.history.replaceState(null, "", `#${list.name}`);
};

test("the Group print says each filter in words, with the name of the Company from the API", async () => {
    offer(REPORT);
    await renderScreen("/group/accounts", () => <PeoplePrint context={group} />, []);
    await screen.findByText('Cari "bud" · Status Akses: Aktif · Perusahaan: PT Contoh Dua · 1 baris terpilih');
    screen.getByRole("heading", { level: 1, name: "Pengguna" });
    expect(server.printGroupPeopleFn).toHaveBeenCalledExactlyOnceWith({ data: { context: group, report: REPORT } });
    expect(server.printPeopleFn).not.toHaveBeenCalled();
});

test("the Company print asks for its own Company only", async () => {
    const { company_id: _, ...own } = REPORT;
    offer(own);
    await renderScreen(`/c/${COMPANY}/accounts`, () => <PeoplePrint context={company(COMPANY)} />, []);
    await screen.findByText("PT Contoh Satu");
    await waitFor(() =>
        expect(server.printPeopleFn).toHaveBeenCalledExactlyOnceWith({
            data: { context: company(COMPANY), report: own },
        }),
    );
    expect(companyOptionsFn).not.toHaveBeenCalled();
});
