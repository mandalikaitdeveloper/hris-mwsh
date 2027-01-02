import type { components, ErrorBody, Operation } from "@hris/api-client";

type Schemas = components["schemas"];

export const COMPANY = "11111111-1111-4111-8111-111111111111";
export const OTHER_COMPANY = "22222222-2222-4222-8222-222222222222";
export const ACCOUNT = "33333333-3333-4333-8333-333333333333";

const ENDS = { expires_at: "2099-01-01T00:00:00Z", idle_ends_at: "2099-01-01T00:00:00Z" };
const CODES = Array.from({ length: 10 }, (_, i) => `AAAAA-BBBBB-CCC${String(i).padStart(2, "2")}`);

export type Seen = { operation: string; search: string; headers: Headers; body: unknown };
type Reply = { status: number; code: ErrorBody["code"]; details?: ErrorBody["details"] };
type Options = {
    companyKeys?: string[];
    groupKeys?: string[];
    /** The choices of other modules that these keys open (S27). */
    companyReferences?: string[];
    groupReferences?: string[];
    groupName?: string | null;
    next?: Schemas["HRSignInStep"]["next"];
};

export const UPLOAD: Schemas["CompanyLogoUploadDTO"] = {
    id: "44444444-4444-4444-8444-444444444444",
    url: "https://files.test/bucket/upload?signature=1",
    headers: { "Content-Type": "image/png" },
    expires_at: "2027-01-01T00:05:00Z",
};

/** A Company as the API answers it. The tests of the screens use it too. */
export const RECORD: Schemas["CompanyDTO"] = {
    id: COMPANY,
    code: "PTA",
    name: "PT Contoh Satu",
    address: "Jalan Contoh 1",
    phone: null,
    email: "halo@contoh.test",
    logo_url: null,
    status: "active",
    version: 3,
    created_at: "2027-01-01T00:00:00Z",
    updated_at: "2027-01-01T00:00:00Z",
};

const PLACE_AT: Schemas["PlaceAtDTO"] = {
    address: "Jalan Contoh 1",
    region: {
        province_code: "34",
        province_name: "DI Yogyakarta",
        regency_code: "34.71",
        regency_name: "Kota Yogyakarta",
        district_code: "34.71.01",
        district_name: "Gedongtengen",
        village_code: "34.71.01.1001",
        village_name: "Sosromenduran",
        postal_code: "55271",
        time_zone: "Asia/Jakarta",
    },
};

const reply = <T>(body: T, status = 200) => Response.json(body, { status });

/** A stand-in for the operations of the modules auth and company behind a fake `fetch`: the only boundary that a test mocks (FQ03). */
export function mockApi(options: Options = {}) {
    const { companyKeys = [], groupKeys = [], companyReferences = [], groupReferences = [] } = options;
    const { groupName = null, next = "code" } = options;
    const seen: Seen[] = [];
    /** The next call of an operation fails like this. `throw` means a lost answer. */
    const failures = new Map<Operation, Reply | "throw">();
    const error = ({ status, code, details }: Reply) =>
        Response.json({ code, message: "internal text of the API", details, request_id: "req-1" }, { status });

    const answer = (operation: string, request: Request, body: Record<string, unknown>): Response => {
        const live = request.headers.get("authorization") === "Bearer token-1";
        switch (operation as Operation) {
            case "POST /auth/hr/sign-in":
                if (body.password !== "rahasia") return error({ status: 401, code: "invalid_credentials" });
                return reply<Schemas["HRSignInStep"]>(
                    next === "session" ? { next, token: "token-1", ...ENDS } : { next, challenge: "challenge-1" },
                );
            case "POST /auth/hr/sign-in/code":
                return reply<Schemas["HRCodeDone"]>({ token: "token-1", ...ENDS });
            case "POST /auth/hr/sign-in/setup":
                return reply<Schemas["FactorSetupDTO"]>({
                    otpauth_url: "otpauth://totp/HRIS:sari?secret=JBSWY3DPEHPK3PXP",
                    secret: "JBSWY3DPEHPK3PXP",
                });
            case "POST /auth/hr/sign-in/setup/confirm":
                return reply<Schemas["HRSetupDone"]>({ token: "token-1", recovery_codes: CODES, ...ENDS });
            case "POST /auth/hr/handoff":
                return reply<Schemas["HRHandoffStep"]>({
                    challenge: "challenge-1",
                    next: "code",
                    needs_password: false,
                });
            case "POST /auth/sign-out":
                return new Response(null, { status: 204 });
        }
        if (!live) return error({ status: 401, code: "unauthenticated" });
        const company = request.headers.get("x-company-id");
        if (company !== null && company !== COMPANY) return error({ status: 404, code: "not_found" });
        switch (operation as Operation) {
            case "GET /hr/session":
                return reply<Schemas["HRSessionDTO"]>({
                    account_id: ACCOUNT,
                    name: "Sari Wulandari",
                    username: "sari",
                    companies: [{ id: COMPANY, name: "PT Contoh Satu", logo_url: null }],
                    company_keys: company ? companyKeys : [],
                    references: company ? companyReferences : [],
                    group_keys: groupKeys,
                    group_references: groupReferences,
                    group_name: groupName,
                    employee_app_open: true,
                    ...ENDS,
                });
            case "POST /hr/session/handoff":
                return reply<Schemas["HandoffKeyDTO"]>({ key: "key-1" }, 201);
            case "POST /hr/account/recovery-codes":
                return reply<Schemas["RecoveryCodesDTO"]>({ recovery_codes: CODES });
            case "GET /hr/group/companies": {
                const { id, code, name, logo_url, status } = RECORD;
                return reply<Schemas["NumberedPageCompanySummaryDTO"]>({
                    items: [{ id, code, name, logo_url, status }],
                    total: 1,
                    page: 1,
                    limit: 20,
                });
            }
            case "POST /hr/group/companies/export":
                return new Response("Kode\r\nPTA\r\n", { headers: { "Content-Type": "text/csv; charset=utf-8" } });
            case "POST /hr/group/companies/print":
                return reply<Schemas["Print"]>({
                    columns: [{ key: "code", label: "Kode" }],
                    rows: [["PTA"]],
                    total: 1,
                    printed_at: "2027-01-02T01:30:00Z",
                });
            case "GET /hr/locations/places/at":
            case "GET /hr/group/companies/{company_id}/locations/places/at":
                return reply<Schemas["PlaceAtDTO"]>(PLACE_AT);
            case "GET /hr/group/setup":
                return reply<Schemas["GroupSetupDTO"]>({
                    group_name: "Grup Contoh",
                    active_companies: 1,
                    without_structure: [{ id: COMPANY, name: "PT Contoh Satu" }],
                    without_people: [],
                    without_locations: [{ id: COMPANY, name: "PT Contoh Satu" }],
                });
            case "GET /hr/group/profile":
                return reply<Schemas["GroupProfileDTO"]>({ name: null, version: 0 });
            case "PUT /hr/group/profile":
                return reply<Schemas["GroupProfileDTO"]>({ name: "Grup Contoh", version: 1 });
            case "POST /hr/group/companies":
                return reply<Schemas["CompanyDTO"]>({ ...RECORD, version: 1 }, 201);
            case "GET /hr/group/companies/{company_id}":
            case "GET /hr/company":
                return reply<Schemas["CompanyDTO"]>(RECORD);
            case "PATCH /hr/group/companies/{company_id}":
            case "PATCH /hr/company":
            case "POST /hr/group/companies/{company_id}/activate":
                return reply<Schemas["CompanyDTO"]>({ ...RECORD, version: 4 });
            case "POST /hr/group/companies/{company_id}/deactivate":
                return reply<Schemas["CompanyDTO"]>({ ...RECORD, status: "inactive", version: 4 });
            case "POST /hr/group/companies/{company_id}/logo/uploads":
            case "POST /hr/company/logo/uploads":
                return reply(UPLOAD, 201);
            case "POST /hr/group/companies/{company_id}/logo/uploads/{upload_id}/complete":
            case "POST /hr/company/logo/uploads/{upload_id}/complete":
                return reply<Schemas["CompanyDTO"]>({ ...RECORD, logo_url: "https://files.test/bucket/logo" });
            case "DELETE /hr/group/companies/{company_id}/logo":
            case "DELETE /hr/company/logo":
                return new Response(null, { status: 204 });
        }
        return error({ status: 404, code: "not_found" });
    };

    const handle = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
        const request = new Request(input, init);
        const { pathname, search } = new URL(request.url);
        const path = pathname
            .replace(/(companies\/)[0-9a-f-]{36}/, "$1{company_id}")
            .replace(/(uploads\/)[0-9a-f-]{36}/, "$1{upload_id}");
        const operation = `${request.method} ${path}`;
        const text = await request.text();
        const body = (text ? JSON.parse(text) : {}) as Record<string, unknown>;
        seen.push({ operation, search, headers: request.headers, body });
        const failure = failures.get(operation as Operation);
        failures.delete(operation as Operation);
        if (failure && failure !== "throw") return error(failure);
        const response = answer(operation, request, body);
        if (failure === "throw") throw new TypeError("connection lost"); // after the effect, like a real lost answer
        return response;
    };
    /** Without the session read, so a test can count the calls of one operation (FQ07). */
    const calls = () => seen.filter(({ operation }) => operation !== "GET /hr/session");
    return { handle, seen, calls, failures };
}
