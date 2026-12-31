import { AppError } from "@hris/web-core/app-error";
import { onlineManager } from "@tanstack/react-query";
import { afterEach, expect, test, vi } from "vitest";
import { createRouterContext } from "./router-context";

afterEach(() => {
    vi.restoreAllMocks();
    onlineManager.setOnline(true);
});

const refused = () =>
    Promise.reject(
        new AppError({ status: 401, code: "unauthenticated", message: "x", details: [], requestId: "req-1" }),
    );
const fail = (queryClient: ReturnType<typeof createRouterContext>["queryClient"], key: string) =>
    queryClient.query({ queryKey: [key], queryFn: refused }).catch(() => {});

function at(path: string) {
    window.history.replaceState({}, "", path);
    return vi.spyOn(window.location, "assign").mockImplementation(() => {});
}

test("a 401 of a query ends the session once, on the one path (BR25, FS14)", async () => {
    const assign = at("/profil?tab=1");
    const { queryClient } = createRouterContext();
    queryClient.setQueryData(["me"], { name: "Budi Santoso" });
    await fail(queryClient, "a");
    await fail(queryClient, "b");
    expect(assign).toHaveBeenCalledOnce();
    expect(assign).toHaveBeenCalledWith("/login?reason=ended&redirect=%2Fprofil%3Ftab%3D1");
    expect(queryClient.getQueryData(["me"])).toBeUndefined();
});

test("AC54: a save without a network fails at once and never waits to look saved (DS-EMP05)", async () => {
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    onlineManager.setOnline(false);
    const { queryClient } = createRouterContext();
    const mutation = queryClient.getMutationCache().build(queryClient, { mutationFn: () => Promise.resolve("sent") });
    await expect(mutation.execute(undefined)).resolves.toBe("sent");
    expect(mutation.state.isPaused).toBe(false);
}, 1000);

test("the sign-in page shows its dead session itself, without a loop (AC35)", async () => {
    const assign = at("/login");
    await fail(createRouterContext().queryClient, "a");
    expect(assign).not.toHaveBeenCalled();
});

test("the end of a session reaches the other tabs of this app (FD10, AB16)", async () => {
    at("/");
    const other = new BroadcastChannel("hris-employee");
    const heard: unknown[] = [];
    other.onmessage = ({ data }) => heard.push(data);
    await fail(createRouterContext().queryClient, "a");
    await vi.waitFor(() => expect(heard).toContainEqual({ account: "", keys: [] }));
    other.close();
});

test("the channel of the signed-in layout is used when it is there (FD10)", async () => {
    at("/");
    const ended = vi.fn();
    const context = createRouterContext();
    context.tabs.current = { ended };
    await fail(context.queryClient, "a");
    expect(ended).toHaveBeenCalledOnce();
});
