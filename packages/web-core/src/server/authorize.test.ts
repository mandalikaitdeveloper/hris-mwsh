import { expect, test, vi } from "vitest";
import { authorize, type SessionPort } from "./authorize";

vi.mock("@tanstack/react-start/server-only", () => ({}));

function port(token: string | undefined, permissions: string[] = []) {
    const readActor = vi.fn(async () => ({ account: { id: "a", name: "A" }, permissions, references: [] }));
    const apiFor = vi.fn(() => ({}) as ReturnType<SessionPort["apiFor"]>); // reason: no call uses it
    return { session: { readToken: () => token, readActor, apiFor } satisfies SessionPort, readActor, apiFor };
}

test("without a session the guard answers 401 and calls nothing (FS01)", async () => {
    const { session, readActor, apiFor } = port(undefined);
    await expect(authorize(session, { requestId: "r" })).rejects.toMatchObject({
        status: 401,
        code: "unauthenticated",
    });
    expect(readActor).not.toHaveBeenCalled();
    expect(apiFor).not.toHaveBeenCalled();
});

test("a session without the right is 403, and no client is made (FS01)", async () => {
    const { session, apiFor } = port("t");
    const call = authorize(session, { requestId: "r", operation: "GET /hr/accounts/{id}/access" });
    await expect(call).rejects.toMatchObject({ status: 403, code: "permission_denied" });
    expect(apiFor).not.toHaveBeenCalled();
});

test("a session with the right gets the actor and the client of this request", async () => {
    const { session, apiFor } = port("t", ["account:access"]);
    const result = await authorize(session, {
        requestId: "r",
        operation: "GET /hr/accounts/{id}/access",
        context: { kind: "group" },
        background: true,
    });
    expect(result).toMatchObject({ token: "t", requestId: "r", actor: { account: { id: "a" } } });
    expect(apiFor).toHaveBeenCalledWith("r", { kind: "group" }, true);
});
