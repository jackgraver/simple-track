// ESLint: UI design-system rules (see docs/design/RULES.md).
//
// eslint-suppressions.json is empty and stays empty: never run --suppress-all or
// --suppress-rule. A legitimate exception gets an inline disable with a reason.
import pluginVue from "eslint-plugin-vue";
import betterTailwind from "eslint-plugin-better-tailwindcss";
import { getDefaultSelectors } from "eslint-plugin-better-tailwindcss/defaults";
import tseslint from "typescript-eslint";
import noDayAsMoment from "./eslint/noDayAsMoment.js";

const PALETTE =
    "red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|slate|gray|zinc|neutral|stone|black|white";
const COLOR_UTILITIES =
    "bg|text|border|ring|ring-offset|outline|fill|stroke|from|via|to|divide|decoration|caret|accent|shadow|placeholder";
// Optional variant prefixes (hover:, lg:, group-hover:...) and important marker.
const VARIANTS = "^!?(?:[\\w@\\[\\]&*>=:/.-]+:)*!?";

// Hex colours and rgb()/hsl() in JS strings and template expressions.
const COLOR_LITERAL = "/#[0-9a-fA-F]{3,8}\\b|\\b(?:rgba?|hsla?)\\(/";
const COLOR_LITERAL_MESSAGE =
    "No colour literals outside src/style.css. Use a token (docs/design/TOKENS.md); chart code reads tokens via shared/chart/theme.ts.";
const colorLiteralSelectors = [
    { selector: `Literal[value=${COLOR_LITERAL}]`, message: COLOR_LITERAL_MESSAGE },
    { selector: `TemplateElement[value.raw=${COLOR_LITERAL}]`, message: COLOR_LITERAL_MESSAGE },
];

const UI_LIBRARY_IMPORTS = [
    { group: ["reka-ui", "reka-ui/*"], message: "Import Reka UI only inside src/shared/ui/. Pages use the shared/ui primitives." },
    { group: ["motion-v", "motion-v/*"], message: "Import motion-v only inside src/shared/ui/. Pages use the shared/ui motion primitives (WeekCarousel, ...)." },
    { group: ["@dnd-kit/*"], message: "Import dnd-kit only inside src/shared/ui/. Pages use Sortable and SortableItem." },
];
const AXIOS_IMPORT = {
    group: ["axios", "axios/*"],
    message: "Only src/api/client.ts and src/api/httpError.ts import axios. Inspect errors with ~/api/httpError (httpStatus, getApiErrorMessage).",
};
const CLIENT_IMPORT = {
    group: ["~/api/client", "./client", "../client", "../../client"],
    message: "Only src/api/<domain>/endpoints.ts (and src/api/ shared modules) import the HTTP client. Add a fetcher to the domain's endpoints.ts.",
};
const ENDPOINTS_IMPORT = {
    group: ["~/api/*/endpoints"],
    message: "Outside src/api/, use the domain's queries.ts / mutations.ts hooks, not its endpoints.",
};
const restrictImports = (...patterns) => ["error", { patterns: patterns.flat() }];

export default [
    { ignores: ["dist/**", "public/**", "coverage/**"] },

    ...pluginVue.configs["flat/base"],

    {
        files: ["**/*.{ts,vue}"],
        languageOptions: {
            parserOptions: {
                parser: tseslint.parser,
                extraFileExtensions: [".vue"],
                sourceType: "module",
            },
        },
    },
    {
        files: ["**/*.ts"],
        languageOptions: { parser: tseslint.parser },
    },

    {
        files: ["src/**/*.{ts,vue}"],
        plugins: { "better-tailwindcss": betterTailwind },
        settings: {
            "better-tailwindcss": {
                entryPoint: "src/style.css",
                selectors: [
                    ...getDefaultSelectors(),
                    // finances/format.ts keeps class strings in a `ui` object.
                    { kind: "variable", name: "^ui$", match: [{ type: "objectValues" }] },
                ],
            },
        },
        rules: {
            // Tokens only: no Tailwind palette colours, no arbitrary values for
            // things the token layer covers.
            "better-tailwindcss/no-restricted-classes": [
                "error",
                {
                    restrict: [
                        {
                            pattern: `${VARIANTS}-?(?:${COLOR_UTILITIES})-(?:${PALETTE})(?:-\\d{2,3})?(?:/\\d+)?!?$`,
                            message:
                                "Tailwind palette colour. Use a semantic token (text-fg-muted, bg-surface, border-line, text-danger...): docs/design/TOKENS.md.",
                        },
                        {
                            pattern: "(?:^|:)dark:",
                            message:
                                "No dark: variant. Tokens flip with the theme on their own; if light looks wrong, fix the token in src/style.css.",
                        },
                        {
                            pattern: `${VARIANTS}duration-(?!(?:100|150|250)$).+$`,
                            message:
                                "Durations are duration-100 (hover, press), duration-150 (state change) or duration-250 (enter, exit): docs/design/PRINCIPLES.md §4.",
                        },
                        {
                            pattern: "^!|!$",
                            message:
                                "No ! (important) classes. If something overrides a class, fix the cause or use a primitive (docs/design/RULES.md).",
                        },
                        {
                            pattern: `${VARIANTS}-?(?:${COLOR_UTILITIES}|rounded(?:-[a-z]+)?|z)-\\[.+\\]!?$`,
                            message:
                                "Arbitrary value for something tokens cover (colour, type size, radius, shadow, z). Use or add a token: docs/design/TOKENS.md.",
                        },
                    ],
                },
            ],
            // Correctness: classes Tailwind doesn't know (e.g. the undefined
            // `bg-primary`), contradictory or duplicate classes.
            "better-tailwindcss/no-unknown-classes": "error",
            "better-tailwindcss/no-conflicting-classes": "error",
            "better-tailwindcss/no-duplicate-classes": "error",
            "better-tailwindcss/no-deprecated-classes": "error",

            // No component-local CSS: Tailwind classes + tokens only.
            "vue/no-restricted-block": [
                "error",
                {
                    element: "style",
                    message:
                        "No <style> blocks. Use Tailwind classes with tokens, or a primitive (docs/design/RULES.md).",
                },
            ],
            "vue/no-restricted-static-attribute": [
                "error",
                {
                    key: "style",
                    value: "/#[0-9a-fA-F]{3,8}|rgba?\\(|hsla?\\(/",
                    message: COLOR_LITERAL_MESSAGE,
                },
            ],
            "no-restricted-syntax": ["error", ...colorLiteralSelectors],
            // Reka UI, motion-v and dnd-kit are implementation details of shared/ui/ (docs/design/PRIMITIVES.md).
            "no-restricted-imports": restrictImports(UI_LIBRARY_IMPORTS, AXIOS_IMPORT, CLIENT_IMPORT, ENDPOINTS_IMPORT),
            "vue/no-restricted-syntax": ["error", ...colorLiteralSelectors],
            // Primitives only: raw form controls live in shared/ui/. A legitimate exception
            // (an sr-only native radio, a range input under a drawn slider) gets an
            // inline disable comment for this rule that says why.
            "vue/no-restricted-html-elements": [
                "error",
                ...["button", "input", "select", "textarea"].map((element) => ({
                    element,
                    message: `No raw <${element}> outside src/shared/ui/. Use Button/IconButton/Input/Select/Textarea/Checkbox/NumberField (docs/design/PRIMITIVES.md).`,
                })),
            ],
        },
    },

    // The one rule that needs types, so only src/ pays for them.
    {
        files: ["src/**/*.{ts,vue}"],
        // TODO(simple-track-142.6): drop the diet paths once diet's days are typed.
        ignores: ["src/utils/day.ts", "src/pages/diet/**", "src/api/diet/**"],
        languageOptions: { parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname } },
        plugins: { day: { rules: { "no-day-as-moment": noDayAsMoment } } },
        rules: { "day/no-day-as-moment": "error" },
    },

    // The only place allowed to import the headless and motion libraries.
    {
        files: ["src/shared/ui/**/*.{ts,vue}"],
        rules: { "no-restricted-imports": "off", "vue/no-restricted-html-elements": "off" },
    },

    // src/api layers (frontend/CLAUDE.md): hooks reach the server only through their domain's
    // endpoints.ts, endpoints.ts only through client.ts, and only client.ts/httpError.ts touch axios.
    // The auth session is resolved in the router guard, before and outside the query cache.
    {
        files: ["src/composables/auth/useAuth.ts"],
        rules: { "no-restricted-imports": restrictImports(UI_LIBRARY_IMPORTS, AXIOS_IMPORT, CLIENT_IMPORT) },
    },
    {
        files: ["src/api/**/*.ts"],
        rules: { "no-restricted-imports": restrictImports(UI_LIBRARY_IMPORTS, AXIOS_IMPORT, CLIENT_IMPORT) },
    },
    {
        files: ["src/api/*.ts", "src/api/*/endpoints.ts"],
        rules: { "no-restricted-imports": restrictImports(UI_LIBRARY_IMPORTS, AXIOS_IMPORT) },
    },
    {
        files: ["src/api/client.ts", "src/api/httpError.ts", "src/api/**/*.test.ts"],
        rules: { "no-restricted-imports": restrictImports(UI_LIBRARY_IMPORTS) },
    },
];
