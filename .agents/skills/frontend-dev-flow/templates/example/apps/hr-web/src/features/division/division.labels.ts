import type { Division } from "@hris/api-client";

/** A new value of the enum fails the type check here (FU07). */
export const DIVISION_STATUS = { active: "Aktif", inactive: "Nonaktif" } satisfies Record<Division["status"], string>;
