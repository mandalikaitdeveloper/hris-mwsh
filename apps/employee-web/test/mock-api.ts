import type { components, ErrorBody, Operation } from "@hris/api-client";

type Schemas = components["schemas"];

export const ACCOUNT = "33333333-3333-4333-8333-333333333333";
export const IDLE_END = "2099-01-31T00:00:00Z";

const ENDS = { expires_at: null, idle_ends_at: IDLE_END };

export type Seen = { operation: string; headers: Headers; body: unknown };
type Reply = { status: number; code: ErrorBody["code"]; details?: ErrorBody["details"] };
type Options = { hrAppOpen?: boolean; idleEndsAt?: string };

const reply = <T>(body: T, status = 200) => Response.json(body, { status });

/** A stand-in for the operations of module auth behind a fake `fetch`: the only boundary that a test mocks (FQ03). */
export function mockApi({ hrAppOpen = false, idleEndsAt = IDLE_END }: Options = {}) {
    const seen: Seen[] = [];
    /** The next call of an operation fails like this. `throw` means a lost answer. */
    const failures = new Map<Operation, Reply | "throw">();
    const error = ({ status, code, details }: Reply) =>
        Response.json({ code, message: "internal text of the API", details, request_id: "req-1" }, { status });

    const answer = (operation: string, request: Request, body: Record<string, unknown>): Response => {
        const live = request.headers.get("authorization") === "Bearer token-1";
        switch (operation as Operation) {
            case "POST /auth/employee/sign-in":
                if (body.password !== "rahasia") return error({ status: 401, code: "invalid_credentials" });
                return reply<Schemas["SessionToken"]>({ token: "token-1", ...ENDS });
            case "POST /auth/employee/handoff":
                return reply<Schemas["SessionToken"]>({ token: "token-1", ...ENDS });
            case "POST /auth/links/redeem":
            case "POST /auth/sign-out":
                return new Response(null, { status: 204 });
        }
        if (!live) return error({ status: 401, code: "unauthenticated" });
        switch (operation as Operation) {
            case "GET /me/session":
                return reply<Schemas["MySessionDTO"]>({
                    account_id: ACCOUNT,
                    name: "Budi Santoso",
                    company_name: "PT Contoh Satu",
                    hr_app_open: hrAppOpen,
                    expires_at: null,
                    idle_ends_at: idleEndsAt,
                });
            case "POST /me/session/handoff":
                return reply<Schemas["HandoffKeyDTO"]>({ key: "key-1" }, 201);
        }
        return error({ status: 404, code: "not_found" });
    };

    const handle = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
        const request = new Request(input, init);
        const operation = `${request.method} ${new URL(request.url).pathname}`;
        const text = await request.text();
        const body = (text ? JSON.parse(text) : {}) as Record<string, unknown>;
        seen.push({ operation, headers: request.headers, body });
        const failure = failures.get(operation as Operation);
        failures.delete(operation as Operation);
        if (failure && failure !== "throw") return error(failure);
        const response = answer(operation, request, body);
        if (failure === "throw") throw new TypeError("connection lost"); // after the effect, like a real lost answer
        return response;
    };
    /** Without the session read, so a test can count the calls of one operation (FQ07). */
    const calls = () => seen.filter(({ operation }) => operation !== "GET /me/session");
    return { handle, seen, calls, failures };
}
