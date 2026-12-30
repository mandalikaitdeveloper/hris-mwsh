#!/usr/bin/env bun
// Runs one read-only statement on the local development database and prints the rows as JSON lines:
//   bun scripts/dev-sql.ts "SELECT tablename, tableowner FROM pg_tables WHERE schemaname = 'public'"
// An agent may run it without a question. So it knows no psql meta command, uses the role hris_app and never the
// owner, and opens a read-only transaction. The guard on the address keeps it away from every other database.
import { SQL } from "bun";

export function checkTarget(url: string | undefined): string | null {
  if (!url) return "DATABASE_URL is not set";
  let target: URL;
  try {
    target = new URL(url);
  } catch {
    return "DATABASE_URL is not a URL"; // never print it: it holds a password
  }
  if (!["localhost", "127.0.0.1", "[::1]"].includes(target.hostname)) return "the host is not local";
  if (target.search !== "") return "parameters in the address are not allowed";
  if (target.username !== "hris_app") return "the role is not hris_app";
  if (!/^\/hris_core_[a-z0-9_]+$/.test(target.pathname)) return "the database name does not start with hris_core_";
  return null;
}

/** One statement that reads. Without this, `SELECT 1; COMMIT; INSERT …` would leave the read-only transaction. */
export function checkStatement(statement: string | undefined): string | null {
  const text = (statement ?? "").trim().replace(/;$/, "");
  if (text.includes(";")) return "give exactly one statement, without a semicolon inside";
  if (!/^(select|with|show|explain|table)\b/i.test(text)) return "only SELECT, WITH, TABLE, SHOW, and EXPLAIN";
  return null;
}

if (import.meta.main) {
  const [statement, ...rest] = process.argv.slice(2);
  const problem = checkTarget(process.env.DATABASE_URL) ?? (rest.length > 0 ? "give exactly one statement" : checkStatement(statement));
  if (problem) {
    console.error(`dev-sql: ${problem}`);
    process.exit(2);
  }
  const sql = new SQL(process.env.DATABASE_URL ?? "", { max: 1 });
  try {
    const rows = await sql.begin("read only", async (tx) => {
      await tx`SET LOCAL statement_timeout = '10s'`;
      return tx.unsafe(statement ?? "");
    });
    for (const row of rows) console.log(JSON.stringify(row));
  } catch (error) {
    console.error(`dev-sql: ${error instanceof Error ? error.message : "failed"}`);
    process.exitCode = 1;
  } finally {
    await sql.close();
  }
}
