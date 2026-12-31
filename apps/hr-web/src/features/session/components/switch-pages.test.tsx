import { AppError } from "@hris/web-core/app-error";
import { ERROR_TEXT, UI_TEXT } from "@hris/web-core/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import { type ReactNode, StrictMode } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { receiveSwitchFn, sendSwitchFn } from "../switch.functions";
import { SwitchReceive } from "./switch-receive";
import { SwitchSend } from "./switch-send";

vi.mock("../switch.functions", () => ({ sendSwitchFn: vi.fn(), receiveSwitchFn: vi.fn() }));

const send = vi.mocked(sendSwitchFn);
const receive = vi.mocked(receiveSwitchFn);
let queries = new QueryClient();
/** The address at the moment of each request. */
let addresses: string[] = [];
let replace: ReturnType<typeof vi.spyOn>;

beforeEach(() => {
    queries = new QueryClient();
    addresses = [];
    replace = vi.spyOn(window.location, "replace").mockImplementation(() => {});
});
afterEach(() => vi.resetAllMocks());

/** Strict mode runs each effect twice, as the dev build of the app does. */
function open(path: string, page: ReactNode) {
    window.history.replaceState(null, "", path);
    render(
        <StrictMode>
            <QueryClientProvider client={queries}>{page}</QueryClientProvider>
        </StrictMode>,
    );
}
const spy =
    <T,>(answer: () => Promise<T>) =>
    () => {
        addresses.push(window.location.pathname + window.location.hash);
        return answer();
    };
const refusal = (status: number, code: keyof typeof ERROR_TEXT) =>
    new AppError({ status, code, message: ERROR_TEXT[code], details: [], requestId: "" });
const leftFor = (address: string) => waitFor(() => expect(replace).toHaveBeenCalledWith(address));

test("AB14: send removes the fragment before its one request, and leaves for the other app", async () => {
    send.mockImplementation(spy(async () => ({ address: "http://other.test/switch/receive#k.s" })));
    open("/switch/send#state-1", <SwitchSend />);
    expect(screen.getByRole("status").textContent).toBe(UI_TEXT.switching);
    screen.getByRole("heading", { level: 1, name: UI_TEXT.switching }); // DS-F06
    await leftFor("http://other.test/switch/receive#k.s");
    expect(addresses).toEqual(["/switch/send"]);
    expect(send).toHaveBeenCalledTimes(1);
    expect(send).toHaveBeenCalledWith({ data: { state: "state-1" } });
    expect(replace).toHaveBeenCalledTimes(1);
});

test("send without a session goes to the sign-in page of this app, without a way back", async () => {
    send.mockRejectedValue(refusal(401, "unauthenticated"));
    open("/switch/send#state-1", <SwitchSend />);
    await leftFor("/login");
});

test.each(["", "#a.b", "#not ok"])(
    "send with the fragment %j asks for no key and opens the start page",
    async (hash) => {
        open(`/switch/send${hash}`, <SwitchSend />);
        await leftFor("/");
        expect(send).not.toHaveBeenCalled();
        expect(window.location.hash).toBe("");
    },
);

test("a refusal of the key shows the text and a way back", async () => {
    send.mockRejectedValue(refusal(403, "permission_denied"));
    open("/switch/send#state-1", <SwitchSend />);
    expect(await screen.findByRole("heading", { name: UI_TEXT.pageRefused })).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain(ERROR_TEXT.permission_denied);
    expect(screen.getByRole("link", { name: "Ke Beranda" }).getAttribute("href")).toBe("/");
    expect(replace).not.toHaveBeenCalled();
});

test("another failure of send shows the text of its code", async () => {
    send.mockRejectedValue(refusal(503, "unavailable"));
    open("/switch/send#state-1", <SwitchSend />);
    expect(await screen.findByRole("heading", { name: UI_TEXT.pageFailed })).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain(ERROR_TEXT.unavailable);
});

test.each(["code", "setup"] as const)(
    "AB14: receive removes the fragment before its one request, then opens /login/%s",
    async (next) => {
        receive.mockImplementation(spy(async () => ({ next })));
        open("/switch/receive#key-1.state-1", <SwitchReceive />);
        expect(screen.getByRole("status").textContent).toBe(UI_TEXT.switching);
        await leftFor(`/login/${next}`);
        expect(addresses).toEqual(["/switch/receive"]);
        expect(receive).toHaveBeenCalledTimes(1);
        expect(receive).toHaveBeenCalledWith({ data: { key: "key-1", state: "state-1" } });
        expect(replace).toHaveBeenCalledTimes(1);
    },
);

test.each([
    ["a state that does not match", () => receive.mockResolvedValue(null)],
    ["a wrong key", () => receive.mockRejectedValue(refusal(401, "invalid_credentials"))],
    ["a lost network", () => receive.mockRejectedValue(new TypeError("lost"))],
])("AB15: %s ends at the one text of /login", async (_, arrange) => {
    arrange();
    open("/switch/receive#key-1.state-1", <SwitchReceive />);
    await leftFor("/login?reason=switch");
});

/** What the other tabs of the app hear. */
async function heard(run: () => Promise<unknown>) {
    const tab = new BroadcastChannel("hris-hr");
    const messages: unknown[] = [];
    tab.onmessage = ({ data }) => messages.push(data);
    await run();
    await new Promise((resolve) => setTimeout(resolve, 20)); // the channel delivers in a later task
    tab.close();
    return messages;
}

test("AB16: a change clears the cache and tells the other tabs that the session ended", async () => {
    queries.setQueryData(["old-person"], "data");
    receive.mockResolvedValue({ next: "code" });
    const messages = await heard(async () => {
        open("/switch/receive#key-1.state-1", <SwitchReceive />);
        await leftFor("/login/code");
    });
    expect(queries.getQueryData(["old-person"])).toBeUndefined();
    expect(messages).toContainEqual({ account: "", keys: [] });
});

test("AB16: a refused change clears nothing and tells nobody", async () => {
    queries.setQueryData(["old-person"], "data");
    receive.mockResolvedValue(null);
    const messages = await heard(async () => {
        open("/switch/receive#key-1.state-1", <SwitchReceive />);
        await leftFor("/login?reason=switch");
    });
    expect(queries.getQueryData(["old-person"])).toBe("data");
    expect(messages).toEqual([]);
});

test.each(["", "#key-only", "#a.b.c"])("AB15: receive with the fragment %j posts nothing", async (hash) => {
    open(`/switch/receive${hash}`, <SwitchReceive />);
    await leftFor("/login?reason=switch");
    expect(receive).not.toHaveBeenCalled();
    expect(window.location.hash).toBe("");
});

test("receive shows its wait text as the title of the page (DS-F06)", () => {
    receive.mockReturnValue(new Promise(() => {}));
    open("/switch/receive#key-1.state-1", <SwitchReceive />);
    screen.getByRole("heading", { level: 1, name: UI_TEXT.switching });
});
