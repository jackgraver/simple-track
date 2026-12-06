import playwright from "eslint-plugin-playwright";
import tseslint from "typescript-eslint";

export default [
    { ignores: ["node_modules/**", ".cache/**", "playwright-report/**", "test-results/**"] },
    {
        files: ["**/*.ts"],
        languageOptions: { parser: tseslint.parser, parserOptions: { project: "./tsconfig.json" } },
        plugins: { playwright },
        rules: {
            "playwright/no-wait-for-timeout": "error",
            "playwright/no-focused-test": "error",
            "playwright/no-page-pause": "error",
            "playwright/missing-playwright-await": "error",
        },
    },
    {
        files: ["tests/**/*.ts"],
        rules: {
            "no-restricted-syntax": [
                "error",
                {
                    selector: "CallExpression[callee.property.name='fulfill']",
                    message: "No made-up responses: trigger the real cause with e2e.fault / e2e.hold / upstream (README principle 2).",
                },
                {
                    selector: "CallExpression[callee.property.name='locator'] > Literal.arguments[value=/(^|[\\s>+~(,])\\.[A-Za-z_-]/]",
                    message: "No class selectors: getByRole / getByLabel first, data-testid as the escape hatch (README principle 8).",
                },
            ],
        },
    },
];
