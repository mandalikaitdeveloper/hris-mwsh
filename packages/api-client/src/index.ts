// The only hand-written file of this package: names for the generated types (FT02).
import type { components } from "./schema";

export type { components, paths } from "./schema";
export { type Operation, operations } from "./operations";

export type ErrorBody = components["schemas"]["ErrorBody"];
/** A new code of the API arrives here and fails the check of `messages.ts`. */
export type ErrorCode = ErrorBody["code"];
export type DetailCode = components["schemas"]["Detail"]["code"];
