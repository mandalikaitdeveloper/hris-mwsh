// Stands for the generated package @hris/api-client (FD01). Never write these types by hand in the product.
type Json<T> = { content: { "application/json": T } };
export type ErrorBody = {
    code: string;
    message: string;
    details?: { path: string; code: string; message: string }[];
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
type Session = {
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
            responses: { 200: Json<{ token: string; expires_at: string }> } & Failure;
        };
    };
    "/auth/sign-out": { post: { responses: { 204: { content: never } } & Failure } };
    "/hr/session": { get: { responses: { 200: Json<Session> } & Failure } };
    "/hr/divisions": {
        get: {
            parameters: {
                query?: {
                    status?: "active" | "inactive";
                    sort?: "name" | "created_at";
                    dir?: "asc" | "desc";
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
        patch: {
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
    "PATCH /hr/divisions/{id}": { permission: "division:write" },
    "POST /hr/divisions/{id}/deactivate": { permission: "division:write" },
} as const;
export type Operation = keyof typeof operations;
