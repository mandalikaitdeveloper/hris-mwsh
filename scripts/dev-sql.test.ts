import { expect, test } from "bun:test";
import { checkStatement, checkTarget } from "./dev-sql";

test("only the role hris_app on a local hris_core_ database passes", () => {
  expect(checkTarget("postgres://hris_app:x@localhost:5432/hris_core_dev")).toBeNull();
  for (const [url, reason] of [
    [undefined, "not set"],
    ["nonsense", "not a URL"],
    ["postgres://hris_app:x@db.example.com/hris_core_dev", "not local"],
    ["postgres://owner:x@localhost/hris_core_dev", "role"],
    ["postgres://hris_app:x@localhost/postgres", "name"],
    ["postgres://hris_app:x@localhost/hris_core_dev?host=other", "parameters"],
  ] as const) {
    expect(checkTarget(url)).toContain(reason);
  }
});

test("only one reading statement passes", () => {
  for (const good of ["SELECT 1", " with a as (select 1) table a;", "EXPLAIN SELECT 1", "SHOW search_path"]) expect(checkStatement(good)).toBeNull();
  for (const bad of [undefined, "", "COMMIT", "SELECT 1; COMMIT; INSERT INTO x VALUES (1)", "INSERT INTO x VALUES (1)", "\\! id", "SET ROLE x"]) {
    expect(checkStatement(bad)).not.toBeNull();
  }
});
