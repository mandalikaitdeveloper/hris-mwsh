import { expect, test } from "vitest";
import { COMPANY, OTHER_COMPANY } from "../../../test/mock-api";
import type { GroupSetup } from "./company.server";
import { stepsOf } from "./company.setup";

const B = { id: OTHER_COMPANY, name: "PT Contoh Dua" };
const SETUP: GroupSetup = {
    group_name: "Grup Contoh",
    active_companies: 2,
    without_structure: [],
    without_people: [],
    without_locations: [],
};
const fifth = (over: Partial<GroupSetup>) => stepsOf({ ...SETUP, ...over })[4];

test("AC16: the fifth step is Lokasi, done when no active Company is left (BR15)", () => {
    expect(fifth({})).toMatchObject({ title: "Lokasi", done: true, state: "Selesai" });
    expect(fifth({ without_locations: [B] })).toMatchObject({ done: false, state: "PT Contoh Dua belum diisi" });
    expect(fifth({ without_locations: [B, { id: COMPANY, name: "PT Contoh Satu" }] })?.state).toBe(
        "2 Perusahaan belum diisi",
    );
});

test("without an active Company the step is open", () => {
    expect(fifth({ active_companies: 0 })).toMatchObject({ done: false, state: "Belum diisi" });
});

test("it opens the Locations of the first Company that is left, with their read right (ui.md → Group start)", () => {
    expect(fifth({ without_locations: [B] })).toMatchObject({
        screen: "locations",
        needs: "GET /hr/group/companies/{company_id}/locations",
        company: OTHER_COMPANY,
    });
});
