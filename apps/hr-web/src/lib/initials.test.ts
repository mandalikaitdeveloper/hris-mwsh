import { expect, test } from "vitest";
import { companyInitials, initials } from "./initials";

test.each([
    ["PT Uji Satu", "US"],
    ["PT Uji Dua", "UD"],
    ["PT. Uji Satu", "US"],
    ["PT.Uji Satu", "US"],
    ["pt uji satu", "US"],
    ["CV Uji Satu", "US"],
    ["UD Uji Satu", "US"],
    ["PD Uji Satu", "US"],
    ["Fa. Uji Satu", "US"],
    ["Firma Uji Satu", "US"],
    ["Koperasi Uji Satu", "US"],
    ["Yayasan Uji Satu", "US"],
    ["Perum Uji Satu", "US"],
    ["Persero Uji Satu", "US"],
    ["Uji Satu", "US"],
    ["PT Sejahtera", "SE"],
    ["PT Sejahtera Tbk", "SE"],
    ["PT Sejahtera Tbk.", "SE"],
    ["Sejahtera", "SE"],
    ["Fajar Satu", "FS"],
    ["Satu PT Uji", "SP"],
    ["P.T. Contoh Satu", "CS"],
    ["C.V. Contoh Satu", "CS"],
    ["PT Contoh (Persero)", "CO"],
    ["PT Pertamina (Persero)", "PE"],
    ["PT Pertamina(Persero)", "PE"],
    ["PT Contoh Satu (Persero) Tbk", "CS"],
    ["PT Contoh Satu Tbk (Persero)", "CS"],
    ["pt contoh satu (PERSERO), TBK.", "CS"],
])("the initials of the Company %s are %s, without its legal form (BR8)", (name, expected) => {
    expect(companyInitials(name)).toBe(expected);
});

test.each([
    ["PT", "PT"],
    ["PT.", "PT"],
    ["CV", "CV"],
    ["Koperasi", "KO"],
    ["PT Tbk", "PT"],
    ["PT. Tbk", "PT"],
    ["P.T.", "PT"],
    ["P.T. (Persero)", "PT"],
    ["(Persero)", "PE"],
])("a Company with the name %s, a legal form alone, keeps its letters: %s", (name, expected) => {
    expect(companyInitials(name)).toBe(expected);
});

test.each([
    ["PT (Contoh) Satu", "CS"],
    ["PT(Contoh) Satu", "CS"],
    ['PT "Contoh"', "CO"],
    ["PT Contoh & Satu", "CS"],
    ["PT 3 Contoh", "3C"],
    ["PT Élan Örn", "ÉÖ"],
    ["PT E\u0301lan", "ÉL"],
    ["PT ***", "PT"],
])("the initials of the Company %s come from letters and digits only: %s", (name, expected) => {
    expect(companyInitials(name)).toBe(expected);
});

test.each(["***", "&", "( )", "🙂"])("a Company with the name %s, without a letter, still has a text", (name) => {
    expect(companyInitials(name).trim()).not.toBe("");
});

test.each([
    ["Budi Santoso", "BS"],
    ["Fa Santoso", "FS"],
    ["Budi", "B"],
])("the initials of the person %s are %s", (name, expected) => {
    expect(initials(name)).toBe(expected);
});
