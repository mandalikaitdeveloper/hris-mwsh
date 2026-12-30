import { company, group } from "@hris/web-core/active-context";
import { expect, test } from "vitest";
import { divisionQueries } from "./division.queries";
import { divisionSearch } from "./division.schema";

test("a bad URL value falls back", () => {
    expect(divisionSearch.parse({ status: "x", sort: "salary", dir: 1 })).toEqual({ sort: "name", dir: "asc" });
});

test("a key holds the active context and every list value (FA06)", () => {
    const search = divisionSearch.parse({});
    const key = (context: Parameters<typeof divisionQueries.list>[0]) => divisionQueries.list(context, search).queryKey;
    expect(key(company("a"))).not.toEqual(key(company("b")));
    expect(key(group)).toEqual(["division", group, "list", search]);
});
