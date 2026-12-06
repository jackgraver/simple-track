import { fileURLToPath } from "node:url";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";
import { mergeConfig } from "vite";
import { defineConfig } from "vitest/config";
import viteConfig from "./vite.config";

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
                projects: [
                    {
                        extends: true,
                        test: { name: "unit", environment: "node", include: ["src/**/*.test.ts"] },
                    },
                    {
                        extends: true,
                        plugins: [storybookTest({ configDir: fileURLToPath(new URL(".storybook", import.meta.url)) })],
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
