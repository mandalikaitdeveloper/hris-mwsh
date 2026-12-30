// Stands for the generated package @hris/api-client (FD01). Never write these types by hand in the product.
type Json<T> = { content: { "application/json": T } };
/** The `enum` of `ErrorBody.code` in the contract. A new code of the API arrives here and fails the check of `messages.ts`. */
export type ErrorCode =
    | "bad_request"
    | "conflict"
    | "idempotency_in_progress"
    | "idempotency_key_reused"
    | "internal"
    | "invalid_credentials"
    | "invalid_state"
    | "method_not_allowed"
    | "not_found"
    | "payload_too_large"
    | "permission_denied"
    | "rate_limited"
    | "stale_version"
    | "timeout"
    | "unauthenticated"
    | "unavailable"
    | "validation_failed";
export type DetailCode = "required" | "unknown_field" | "invalid" | "taken";
export type ErrorBody = {
    code: ErrorCode;
    message: string;
    details?: { path: string; code: DetailCode; message: string }[];
    request_id: string;
};
type Failure = { default: Json<ErrorBody> };

export type Division = {
    id: string;
    name: string;
    status: "active" | "inactive";
    version: number;
    employee_count: number;
};
type DivisionPage = { items: Division[]; next_cursor: string | null };
/** `idle_ends_at` moves with each read of a person, `expires_at` never (ADR 0019). */
type SessionEnds = { expires_at: string; idle_ends_at: string };
type Session = SessionEnds & {
    account: { id: string; name: string };
    permissions: string[];
    references: string[];
    companies: { id: string; name: string }[];
};
type ById = { path: { id: string } };

export interface components {
    schemas: {
        Division: Division;
        CreateDivisionRequest: { name: string };
        UpdateDivisionRequest: { name: string; version: number };
        DeactivateDivisionRequest: { reason: string; version: number };
    };
}

export interface paths {
    "/auth/sign-in": {
        post: {
            requestBody: Json<{ email: string; password: string; audience: "hr" | "employee" }>;
            responses: { 200: Json<SessionEnds & { token: string }> } & Failure;
        };
    };
    "/auth/sign-out": { post: { responses: { 204: { content: never } } & Failure } };
    "/hr/session": { get: { responses: { 200: Json<Session> } & Failure } };
    "/hr/divisions": {
        get: {
            parameters: {
                query?: {
                    status?: "active" | "inactive";
                    sort?: "name" | "-name" | "created_at" | "-created_at";
                    cursor?: string;
                };
            };
            responses: { 200: Json<DivisionPage> } & Failure;
        };
        post: {
            requestBody: Json<components["schemas"]["CreateDivisionRequest"]>;
            responses: { 201: Json<Division> } & Failure;
        };
    };
    "/hr/divisions/{id}": {
        get: { parameters: ById; responses: { 200: Json<Division> } & Failure };
        put: {
            parameters: ById;
            requestBody: Json<components["schemas"]["UpdateDivisionRequest"]>;
            responses: { 200: Json<Division> } & Failure;
        };
    };
    "/hr/divisions/{id}/deactivate": {
        post: {
            parameters: ById & { header: { "Idempotency-Key": string } };
            requestBody: Json<components["schemas"]["DeactivateDivisionRequest"]>;
            responses: { 200: Json<Division> } & Failure;
        };
    };
}

/** `x-permission` and `x-reference` of each operation (ADR 0011, skill `rbac`). */
export const operations = {
    "GET /hr/divisions": { permission: "division:read" },
    "POST /hr/divisions": { permission: "division:write" },
    "GET /hr/divisions/{id}": { permission: "division:read" },
    "PUT /hr/divisions/{id}": { permission: "division:write" },
    "POST /hr/divisions/{id}/deactivate": { permission: "division:write" },
} as const;
export type Operation = keyof typeof operations;
