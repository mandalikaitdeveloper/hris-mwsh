import { createQueryClient } from "@hris/web-core/query-client";
import { createBrowserHistory } from "@tanstack/react-router";
import { act, fireEvent, screen } from "@testing-library/react";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import type { CurrentSession } from "#/features/session/current-session.functions";
import { renderAt, session } from "../../../test/frame";
import { COMPANY } from "../../../test/mock-api";
import { createPageSession } from "./page-session";
import { SignedIn } from "./signed-in";
import { useUnsaved } from "./use-unsaved";

const server = vi.hoisted(() => ({ read: vi.fn(), signOut: vi.fn() }));
vi.mock("#/features/session/current-session.functions", () => ({ currentSessionFn: server.read }));
vi.mock("#/features/session/context-rights.functions", () => ({
    contextRightsFn: async () => ({ permissions: [], references: [] }),
}));
vi.mock("#/features/session/sign-out.functions", () => ({ signOutFn: server.signOut }));

const assign = vi.fn();
beforeEach(() => {
    setUrl(`http://localhost:3201/c/${COMPANY}`);
    vi.spyOn(window.location, "assign").mockImplementation(assign);
});
/** happy-dom only: it moves the address of the window without a navigation. */
const setUrl = (url: string) =>
    (window as unknown as { happyDOM: { setURL: (to: string) => void } }).happyDOM.setURL(url); // reason: a test global

afterEach(() => {
    vi.useRealTimers();
    vi.clearAllMocks();
    vi.restoreAllMocks();
});

const ENDED = `/login?reason=ended&redirect=%2Fc%2F${COMPANY}`;
const wait = (ms = 0) => act(() => vi.advanceTimersByTimeAsync(ms));

async function open(
    initial: CurrentSession,
    children: ReactNode = <p>isi halaman</p>,
    history?: ReturnType<typeof createBrowserHistory>,
) {
    const queryClient = createQueryClient(() => page.end("ended"));
    const page = createPageSession(queryClient);
    const view = await renderAt(
        `/c/${COMPANY}`,
        () => (
            <SignedIn
                initial={initial}
                pageSession={page}
                appName="Contoh HR"
                environment="production"
                collapsed={false}
                onCollapsedChange={() => {}}
            >
                {children}
            </SignedIn>
        ),
        queryClient,
        history,
    );
    await wait();
    return view;
}

/** The answer of the web server at this moment of the fake clock. */
const answer = (over: Partial<CurrentSession>) => session({ ...over, server_now: new Date().toISOString() });
const at = (time: string) => `2027-01-01T${time}:00.000Z`;

function clock(time: string) {
    vi.useFakeTimers();
    vi.setSystemTime(at(time));
}

test("a tab that becomes visible asks with the background mark and leaves a dead session (AC33, S31)", async () => {
    clock("08:00");
    server.read.mockResolvedValue(null);
    await open(answer({}));
    expect(server.read).not.toHaveBeenCalled();
    document.dispatchEvent(new Event("visibilitychange"));
    await wait();
    expect(server.read).toHaveBeenCalledExactlyOnceWith({ data: { background: true } });
    expect(assign).toHaveBeenCalledExactlyOnceWith(ENDED);
});

test("a page back from the history checks the session again (AC33)", async () => {
    clock("08:00");
    server.read.mockResolvedValue(null);
    await open(answer({}));
    window.dispatchEvent(Object.assign(new Event("pageshow"), { persisted: true }));
    await wait();
    expect(assign).toHaveBeenCalledExactlyOnceWith(ENDED);
});

test("the warning shows 2 minutes before the idle end, and Tetap Masuk moves it (AC52, BR37)", async () => {
    clock("10:00");
    const ends = { expires_at: at("20:00"), idle_ends_at: at("10:30") };
    server.read.mockImplementation(async ({ data }: { data: { background: boolean } }) =>
        // A background read never moves the end; the read of a person does (S31).
        answer(data.background ? ends : { ...ends, idle_ends_at: at("10:59") }),
    );
    await open(answer(ends));
    await wait(27 * 60_000);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    await wait(60_000); // 10:28
    screen.getByRole("alertdialog", { name: "Anda akan keluar dalam 2 menit" });
    screen.getByText("Pilih Tetap Masuk agar isian Anda tidak hilang.");
    expect(server.read).toHaveBeenCalledExactlyOnceWith({ data: { background: true } });
    await wait(60_000); // 10:29
    screen.getByRole("alertdialog", { name: "Anda akan keluar dalam 1 menit" });
    fireEvent.click(screen.getByRole("button", { name: "Tetap Masuk" }));
    await wait();
    expect(server.read).toHaveBeenLastCalledWith(expect.objectContaining({ data: { background: false } }));
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(assign).not.toHaveBeenCalled();
});

test("before the fixed end the warning offers no way to stay, and Tutup keeps it closed (AC53, BR37)", async () => {
    clock("19:57");
    const ends = { expires_at: at("20:00"), idle_ends_at: at("20:28") };
    server.read.mockImplementation(async () => answer(ends));
    await open(answer(ends));
    await wait(60_000); // 19:58
    screen.getByRole("alertdialog", { name: "Anda akan keluar dalam 2 menit" });
    screen.getByText("Batas waktu masuk 12 jam hampir habis. Simpan pekerjaan Anda, lalu masuk lagi.");
    expect(screen.queryByRole("button", { name: "Tetap Masuk" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Tutup" }));
    await wait(60_000); // 19:59: the minutes change, and the dialog stays closed
    expect(screen.queryByRole("alertdialog")).toBeNull();
    server.read.mockResolvedValue(null);
    await wait(60_000); // 20:00
    expect(assign).toHaveBeenCalledExactlyOnceWith(ENDED);
});

test("Keluar in the warning signs out (BR36)", async () => {
    clock("10:29");
    const ends = { expires_at: at("20:00"), idle_ends_at: at("10:30") };
    server.read.mockImplementation(async () => answer(ends));
    server.signOut.mockResolvedValue(undefined);
    await open(answer(ends));
    await wait();
    fireEvent.click(screen.getByRole("button", { name: "Keluar" }));
    await wait();
    expect(server.signOut).toHaveBeenCalledOnce();
    expect(assign).toHaveBeenCalledExactlyOnceWith("/login");
});

/** A form with a typed value that nobody saved. */
function Draft() {
    const unsaved = useUnsaved(true);
    return (
        <>
            <input aria-label="Nama" defaultValue="Budi Santoso" />
            {unsaved.dialog}
        </>
    );
}
/** Whether the browser would ask before it leaves the page. */
const asks = () => !window.dispatchEvent(new Event("beforeunload", { cancelable: true }));

test.each([
    [
        "the end of the session",
        () => {
            server.read.mockResolvedValue(null);
            document.dispatchEvent(new Event("visibilitychange"));
        },
        ENDED,
    ],
    ["a sign-out", () => fireEvent.click(screen.getByRole("button", { name: "Keluar" })), "/login"],
])("%s wins over a draft: no question, and no typed value stays (FS14, W1)", async (_name, leave, target) => {
    clock("10:29");
    const ends = { expires_at: at("20:00"), idle_ends_at: at("10:30") };
    server.read.mockImplementation(async () => answer(ends));
    server.signOut.mockResolvedValue(undefined);
    const history = createBrowserHistory();
    await open(answer(ends), <Draft />, history);
    screen.getByLabelText("Nama");
    expect(asks()).toBe(true);
    let asked = true;
    assign.mockImplementationOnce(() => {
        asked = asks();
    });
    leave();
    await wait();
    expect(assign).toHaveBeenCalledExactlyOnceWith(target);
    expect(asked).toBe(false);
    expect(screen.queryByLabelText("Nama")).toBeNull();
    expect(document.body.textContent).not.toContain("Sari Wulandari");
    history.destroy();
});
