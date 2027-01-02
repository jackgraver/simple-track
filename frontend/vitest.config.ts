import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";
import { mergeConfig } from "vite";
import { defineConfig } from "vitest/config";
import viteConfig from "./vite.config";

const IMPORT = /^\s*(?:import|export)\s(?!\s*type\s)(?:[^"';]*?\sfrom\s*)?["']([^"']+)["']|\bimport\(\s*["']([^"']+)["']/gm;

/**
 * Vite reuses its dependency cache until the lockfile or config changes, not when a story newly
 * imports a package. It would then bundle that package mid-run and reload, failing whichever story
 * files were loading. Listing the imports in the config makes it rebundle before the run instead.
 */
function importedPackages(...dirs: string[]): string[] {
    const ids = dirs
        .map((dir) => fileURLToPath(new URL(dir, import.meta.url)))
        .flatMap((dir) => readdirSync(dir, { recursive: true, encoding: "utf8" }).map((file) => join(dir, file)))
        .filter((file) => /\.(ts|vue)$/.test(file) && !file.endsWith(".test.ts"))
        .flatMap((file) => Array.from(readFileSync(file, "utf8").matchAll(IMPORT), ([, from, dynamic]) => from ?? dynamic))
        .filter((id) => !/^[.~]|\.css$/.test(id));
    return Array.from(new Set(ids)).sort();
}

export default defineConfig(({ mode }) =>
    mergeConfig(
        viteConfig({
            command: "serve",
            mode,
            isSsrBuild: false,
            isPreview: false,
        }),
        {
            test: {
                // Vitest reads this from the root config, not the browser project's.
                browser: { connectTimeout: 180_000 },
                projects: [
                    {
                        extends: true,
                        test: { name: "unit", environment: "node", include: ["src/**/*.test.ts"] },
                    },
                    {
                        extends: true,
                        plugins: [storybookTest({ configDir: fileURLToPath(new URL(".storybook", import.meta.url)) })],
                        optimizeDeps: { include: importedPackages("src", ".storybook") },
                        test: {
                            name: "storybook",
                            browser: {
                                enabled: true,
                                headless: true,
                                provider: playwright(),
                                instances: [{ browser: "chromium" }],
                            },
                            setupFiles: [".storybook/vitest.setup.ts"],
                        },
                    },
                ],
            },
        },
    ),
);
