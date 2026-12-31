// The lint tools need the API of TypeScript 6. The apps type-check with TypeScript 7 (`AGENTS.md` → Stack).
import js from "@eslint/js";
import query from "@tanstack/eslint-plugin-query";
import a11y from "eslint-plugin-jsx-a11y";
import hooks from "eslint-plugin-react-hooks";
import globals from "globals";
import ts from "typescript-eslint";

export default ts.config(
    {
        ignores: [
            "**/.output/**",
            "**/dist/**",
            "**/routeTree.gen.ts",
            "packages/api-client/src/schema.d.ts",
            "packages/api-client/src/operations.ts",
        ],
    },
    js.configs.recommended,
    ...ts.configs.strict,
    ...query.configs["flat/recommended"],
    a11y.flatConfigs.recommended,
    hooks.configs.flat.recommended,
    {
        files: ["**/*.{ts,tsx}"],
        languageOptions: { globals: { ...globals.browser, ...globals.node } },
        rules: {
            // FT01: a needed cast carries `// reason:`, which the review checks.
            "@typescript-eslint/no-explicit-any": "error",
            "@typescript-eslint/ban-ts-comment": ["error", { "ts-expect-error": "allow-with-description" }],
            // Checked by `tsc`, also for unused locals and parameters.
            "@typescript-eslint/no-unused-vars": "off",
            "no-undef": "off",
        },
    },
    {
        files: ["**/sw.js"],
        languageOptions: { globals: globals.serviceworker },
    },
);
