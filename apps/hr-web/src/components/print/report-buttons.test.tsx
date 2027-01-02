import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { COMPANY } from "../../../test/mock-api";
import { failure, renderScreen } from "../../../test/screen";
import { askPrint } from "./print-channel";
import { useReports } from "./use-reports";

const makeCsv = vi.fn<(request: unknown) => Promise<Response>>();
const PATH = `/c/${COMPANY}/print/accounts`;
const saved: { name: string; blob: Blob }[] = [];
let blob: Blob;

beforeEach(() => {
    vi.useFakeTimers({ now: new Date("2027-01-01T18:00:00Z"), toFake: ["Date"] });
    makeCsv.mockReset().mockImplementation(async () => new Response("\uFEFFNama\r\nBudi\r\n"));
    saved.length = 0;
    vi.spyOn(URL, "createObjectURL").mockImplementation((next) => {
        blob = next as Blob; // reason: this code never makes a MediaSource
        return "blob:1";
    });
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
        saved.push({ name: this.download, blob });
    });
    // The link opens a tab. The test reads its address only.
    document.addEventListener("click", stay);
});
const stay = (event: Event) => event.preventDefault();
afterEach(() => {
    document.removeEventListener("click", stay);
    vi.useRealTimers();
    vi.restoreAllMocks();
});

async function open(total: number | undefined = 45) {
    let filter: (status: string) => void = () => {};
    let select: (ids: string[]) => void = () => {};
    function Page() {
        const [status, setStatus] = useState("all");
        const [ids, setIds] = useState<string[]>([]);
        filter = setStatus;
        select = setIds;
        const reports = useReports({
            file: "pengguna",
            path: PATH,
            total,
            selected: ids,
            request: (columns) => ({ status, ids, columns }),
            makeCsv,
        });
        return (
            <>
                {reports.problem}
                {reports.buttons(["name", "access"])}
            </>
        );
    }
    const view = await renderScreen(`/c/${COMPANY}/accounts`, () => <Page />, []);
    return {
        ...view,
        filter: (to: string) => act(() => filter(to)),
        select: (ids: string[]) => act(() => select(ids)),
    };
}
const csv = (name = "CSV") => screen.getByRole<HTMLButtonElement>("button", { name });
const print = (name = "Cetak") => screen.getByRole<HTMLAnchorElement>("link", { name });

test("AC13: one click makes one file with the filter and the visible columns, named with the day of WIB", async () => {
    let answer: (file: Response) => void = () => {};
    makeCsv.mockReturnValue(new Promise((done) => (answer = done)));
    await open();
    fireEvent.click(csv());
    await waitFor(() => expect(csv().disabled).toBe(true));
    fireEvent.click(csv());
    answer(new Response("\uFEFFNama\r\nBudi\r\n"));
    await waitFor(() => expect(saved).toHaveLength(1));
    expect(makeCsv).toHaveBeenCalledExactlyOnceWith({ status: "all", ids: [], columns: ["name", "access"] });
    expect(saved[0]?.name).toBe("pengguna-2027-01-02.csv"); // 01.00 WIB on the next day
    const bytes = new Uint8Array(await (saved[0] as { blob: Blob }).blob.arrayBuffer());
    expect([...bytes.slice(0, 3)]).toEqual([0xef, 0xbb, 0xbf]); // Excel needs the mark of UTF-8
});

test("AC13: a selection shows its count on both buttons and goes into the request", async () => {
    const { select } = await open();
    select(["a", "b"]);
    print("Cetak (2)");
    fireEvent.click(csv("CSV (2)"));
    await waitFor(() => expect(makeCsv).toHaveBeenCalledOnce());
    expect(makeCsv.mock.lastCall?.[0]).toMatchObject({ ids: ["a", "b"] });
});

const rows = "Ada 5.001 baris. Batasnya 5.000 baris. Persempit filter.";
test.each([
    [
        "AC15: over the cap",
        { status: 422, code: "validation_failed", details: [{ path: "rows", code: "invalid", message: rows }] },
        rows,
    ],
    [
        "an old selection",
        { status: 404, code: "not_found" },
        "Sebagian baris terpilih sudah berubah. Pilih ulang barisnya.",
    ],
    [
        "a row outside the filter",
        { status: 409, code: "invalid_state" },
        "Sebagian baris terpilih sudah berubah. Pilih ulang barisnya.",
    ],
    [
        "AB5: too many reports",
        { status: 429, code: "rate_limited" },
        "Terlalu banyak unduhan. Coba lagi sebentar lagi.",
    ],
    [
        "two reports already run",
        { status: 503, code: "unavailable" },
        "Terlalu banyak unduhan. Coba lagi sebentar lagi.",
    ],
])("%s has its own text, and no file comes", async (_name, cause, text) => {
    makeCsv.mockRejectedValue(failure(cause));
    const { filter } = await open();
    fireEvent.click(csv());
    expect((await screen.findByRole("alert")).textContent).toBe(text);
    expect(saved).toHaveLength(0);
    filter("closed"); // the person followed the text, so it is over
    expect(screen.queryByRole("alert")).toBeNull();
});

test("a list without rows makes no file and opens no print tab", async () => {
    await open(0);
    fireEvent.click(csv());
    expect((await screen.findByRole("status")).textContent).toBe("Tidak ada data untuk diunduh.");
    expect(makeCsv).not.toHaveBeenCalled();
    fireEvent.click(print());
    expect(screen.getByRole("status").textContent).toBe("Tidak ada data untuk dicetak.");
    expect(print().hash).toBe("");
});

/** What the print tab does with the address that the click made. */
const heard = (hash: string) => {
    const answers: unknown[] = [];
    const close = askPrint(hash.slice(1), (answer) => answers.push(answer));
    return { answers, close };
};
const delivered = () => act(() => new Promise((done) => setTimeout(done, 50)));

test("Cetak is a link to a new tab; the request goes over the channel and never into the address (FS11)", async () => {
    const { filter, unmount } = await open();
    filter("bud");
    expect([print().target, print().rel]).toEqual(["_blank", "noopener"]);
    fireEvent.click(print());
    const { pathname, hash } = print();
    expect(pathname).toBe(PATH);
    expect(hash).toMatch(/^#[0-9a-f-]{36}$/);
    filter("other"); // the tab prints what the list showed at the click
    const tab = heard(hash);
    await delivered();
    expect(tab.answers).toEqual([{ status: "bud", ids: [], columns: ["name", "access"] }]);
    tab.close();
    fireEvent.click(print());
    expect(print().hash).not.toBe(hash); // each tab has its own channel

    unmount(); // the list is gone, and so is its data
    const late = heard(hash);
    await delivered();
    expect(late.answers).toEqual([]);
    late.close();
});
