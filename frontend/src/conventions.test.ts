import { readFileSync, readdirSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const root = fileURLToPath(new URL("..", import.meta.url));
const src = join(root, "src");

function files(dir: string, ext: RegExp): string[] {
    return readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
        e.isDirectory() ? files(join(dir, e.name), ext) : ext.test(e.name) ? [join(dir, e.name)] : [],
    );
}

describe("shared/ui", () => {
    const ui = join(src, "shared/ui");
    const components = readdirSync(ui)
        .filter((f) => f.endsWith(".vue"))
        .map((f) => f.slice(0, -4));
    const index = readFileSync(join(ui, "index.ts"), "utf8");
    const stories = files(ui, /\.stories\.ts$/)
        .map((f) => readFileSync(f, "utf8"))
        .join("\n");

    it.each(components)("%s is exported from shared/ui/index.ts", (name) => {
        expect(index).toMatch(new RegExp(`\\b${name}\\b.*from "\\./${name}\\.vue"`));
    });

    it.each(components)("%s is rendered by a story", (name) => {
        expect(stories, `add ${name} to a *.stories.ts in shared/ui`).toMatch(new RegExp(`from "\\./${name}\\.vue"`));
    });
});

describe("pages", () => {
    it("use Reveal or another primitive instead of a raw <Transition>", () => {
        const raw = files(join(src, "pages"), /\.vue$/).flatMap((f) =>
            readFileSync(f, "utf8")
                .split("\n")
                .flatMap((line, i) => (/<transition(?![\w-])/i.test(line) ? [`${relative(root, f)}:${i + 1}`] : [])),
        );
        expect(raw, "wrap it in Reveal (docs/design/PRIMITIVES.md); <TransitionGroup> is fine").toEqual([]);
    });
});

describe("lint exceptions", () => {
    it("eslint-suppressions.json stays empty", () => {
        expect(JSON.parse(readFileSync(join(root, "eslint-suppressions.json"), "utf8"))).toEqual({});
    });

    it("every eslint-disable names its rule and says why", () => {
        const bad: string[] = [];
        for (const f of files(src, /\.(ts|vue)$/)) {
            readFileSync(f, "utf8")
                .split("\n")
                .forEach((line, i) => {
                    const m = /(?:\/\/|\/\*|<!--)\s*eslint-disable(?:-next-line|-line)?(.*?)(?:\*\/|-->)?\s*$/.exec(line);
                    if (m && !/^\s+[\w@/-]+(?:\s*,\s*[\w@/-]+)*\s+--\s+\S/.test(m[1])) bad.push(`${relative(root, f)}:${i + 1}`);
                });
        }
        expect(bad, "write `eslint-disable-next-line <rule> -- <why>`").toEqual([]);
    });
});
