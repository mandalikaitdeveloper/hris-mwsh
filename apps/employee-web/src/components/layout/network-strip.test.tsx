import { webError } from "@hris/web-core/app-error";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, render, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { NetworkStrip } from "./network-strip";

const TEXT = "Tidak ada koneksi. Anda belum dapat mengirim data.";

afterEach(() => vi.restoreAllMocks());

function renderStrip() {
    const client = new QueryClient({
        defaultOptions: { queries: { retry: false }, mutations: { networkMode: "always" } },
    });
    render(
        <QueryClientProvider client={client}>
            <NetworkStrip />
        </QueryClientProvider>,
    );
    return client;
}
const network = (type: "online" | "offline") => act(() => void window.dispatchEvent(new Event(type)));
const read = (client: QueryClient, queryFn: () => Promise<unknown>) =>
    act(() => client.query({ queryKey: [crypto.randomUUID()], queryFn }).catch(() => {}));
const save = (client: QueryClient, mutationFn: () => Promise<unknown>) =>
    act(() =>
        client
            .getMutationCache()
            .build(client, { mutationFn })
            .execute(undefined)
            .catch(() => {}),
    );
const lost = () => Promise.reject(webError(0, "no_connection"));

test("AC54: the strip lasts as long as the network is gone (DS-EMP05)", () => {
    renderStrip();
    expect(screen.queryByText(TEXT)).toBeNull();
    network("offline");
    screen.getByText(TEXT);
    network("online");
    expect(screen.queryByText(TEXT)).toBeNull();
});

test("AC54: a page that opens without a network says so", () => {
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    renderStrip();
    screen.getByText(TEXT);
});

test("AC54: a failed request shows the strip, although the browser claims a network", async () => {
    const client = renderStrip();
    await read(client, lost);
    screen.getByText(TEXT);
    await read(client, () => Promise.resolve("ok"));
    expect(screen.queryByText(TEXT)).toBeNull();
});

test("AC54: a failed save shows the strip too", async () => {
    const client = renderStrip();
    await save(client, lost);
    screen.getByText(TEXT);
    await save(client, () => Promise.resolve("ok"));
    expect(screen.queryByText(TEXT)).toBeNull();
});

test("AC54: a refusal of the server is no lost network", async () => {
    const client = renderStrip();
    await read(client, () => Promise.reject(webError(500, "internal")));
    expect(screen.queryByText(TEXT)).toBeNull();
});

test("AC54: a value set by the app itself does not hide the strip", async () => {
    const client = renderStrip();
    network("offline");
    act(() => void client.setQueryData(["me"], {}));
    screen.getByText(TEXT);
});
