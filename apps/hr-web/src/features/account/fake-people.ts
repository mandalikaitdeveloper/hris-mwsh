/** Test only: invented people, as the API answers them. */
import type { components } from "@hris/api-client";
import type { Person } from "./account.server";

type Schemas = components["schemas"];

/** The two Companies of `test/mock-api.ts`. Only a test file may import across folders (FA05). */
const COMPANY = "11111111-1111-4111-8111-111111111111";
const OTHER_COMPANY = "22222222-2222-4222-8222-222222222222";

export const PERSON = "dddddddd-dddd-4ddd-8ddd-ddddddddddd1";
export const HR_MANAGER = "cccccccc-cccc-4ccc-8ccc-ccccccccccc1";
export const HR_STAFF = "cccccccc-cccc-4ccc-8ccc-ccccccccccc2";
export const GROUP_ROLE = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee2";
export const OTHER_GROUP_ROLE = "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeee3";
export const TOKEN = "invented-token-of-the-link";

export const PROFILE: Schemas["AccountProfile"] = {
    id: PERSON,
    name: "Budi Santoso",
    username: "bud",
    email: "budi@contoh.test",
    access_state: "active",
    name_from_employee: false,
    version: 5,
};
export const ACCOUNT_ANSWER: Schemas["AccountDTO"] = {
    ...PROFILE,
    role: { id: HR_MANAGER, name: "HR · Manager" },
};
export const GROUP_ACCOUNT_ANSWER: Schemas["GroupAccountDTO"] = {
    ...PROFILE,
    group_role: { id: GROUP_ROLE, name: "HR Pusat", is_system: false },
    roles: [
        { company_id: COMPANY, company_name: "PT Contoh Satu", role_id: HR_MANAGER, role_name: "HR · Manager" },
        { company_id: OTHER_COMPANY, company_name: "PT Contoh Dua", role_id: HR_STAFF, role_name: "HR · Staff" },
    ],
};
export const LINK_ANSWER: Schemas["AccessLinkDTO"] = {
    token: TOKEN,
    purpose: "activate",
    expires_at: "2027-01-01T00:00:00Z",
    phone: "628123456789",
};

/** The same person as the server functions answer: one shape for both modes. */
export const OWN_PERSON: Person = {
    ...PROFILE,
    group_role: null,
    roles: [{ company_id: COMPANY, company_name: null, role_id: HR_MANAGER, role_name: "HR · Manager" }],
};
export const GROUP_PERSON: Person = GROUP_ACCOUNT_ANSWER;
