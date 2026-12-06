type Vars = Record<string, string>;
export type Rgba = { r: number; g: number; b: number; a: number };

function block(css: string, header: string): string {
    const start = css.indexOf(header);
    if (start < 0) throw new Error(`style.css: no ${header} block`);
    const end = css.indexOf("\n}", start);
    return css.slice(start, end);
}

function declarations(src: string): Vars {
    const vars: Vars = {};
    for (const m of src.matchAll(/^\s*(--[\w-]+):\s*([^;{]+);/gm)) vars[m[1]] = m[2].trim();
    return vars;
}

export function themes(css: string): { dark: Vars; light: Vars } {
    const theme = declarations(block(css, "@theme static {"));
    const root = declarations(block(css, "\n:root {"));
    const light = declarations(block(css, ':root[data-theme="light"] {'));
    const dark = { ...theme, ...root };
    return { dark, light: { ...dark, ...light } };
}

export function zIndexes(css: string): Record<string, number> {
    const out: Record<string, number> = {};
    for (const m of css.matchAll(/@utility (z-[\w-]+) \{ z-index: (\d+); \}/g)) out[m[1]] = Number(m[2]);
    return out;
}

export function resolve(value: string, vars: Vars, depth = 0): string {
    if (depth > 20) throw new Error(`var() cycle in ${value}`);
    const replaced = value.replace(/var\((--[\w-]+)\)/g, (_, name: string) => {
        if (!(name in vars)) throw new Error(`undefined ${name}`);
        return resolve(vars[name], vars, depth + 1);
    });
    return replaced.replace(/calc\(\s*([\d.]+)\s*([+-])\s*([\d.]+)\s*\)/g, (_, a: string, op: string, b: string) =>
        String(op === "+" ? Number(a) + Number(b) : Number(a) - Number(b)),
    );
}

const clamp = (x: number) => Math.min(1, Math.max(0, x));
const encode = (x: number) => (x <= 0.0031308 ? 12.92 * x : 1.055 * x ** (1 / 2.4) - 0.055);
const decode = (x: number) => (x <= 0.04045 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4);

function alphaOf(rest: string | undefined): number {
    if (!rest) return 1;
    const v = rest.trim();
    return v.endsWith("%") ? Number(v.slice(0, -1)) / 100 : Number(v);
}

function oklch(l: number, c: number, h: number): [number, number, number] {
    const a = c * Math.cos((h * Math.PI) / 180);
    const b = c * Math.sin((h * Math.PI) / 180);
    const l_ = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
    const m_ = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
    const s_ = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
    return [
        encode(clamp(4.0767416621 * l_ - 3.3077115913 * m_ + 0.2309699292 * s_)),
        encode(clamp(-1.2684380046 * l_ + 2.6097574011 * m_ - 0.3413193965 * s_)),
        encode(clamp(-0.0041960863 * l_ - 0.7034186147 * m_ + 1.707614701 * s_)),
    ];
}

function hsl(h: number, s: number, l: number): [number, number, number] {
    const k = (n: number) => (n + h / 30) % 12;
    const a = s * Math.min(l, 1 - l);
    const f = (n: number) => l - a * Math.max(-1, Math.min(k(n) - 3, Math.min(9 - k(n), 1)));
    return [f(0), f(8), f(4)];
}

export function parseColor(value: string): Rgba {
    const v = value.trim();
    let m = /^#([0-9a-f]{6})$/i.exec(v);
    if (m) {
        const n = parseInt(m[1], 16);
        return { r: (n >> 16) / 255, g: ((n >> 8) & 255) / 255, b: (n & 255) / 255, a: 1 };
    }
    m = /^hsl\(\s*([\d.]+)\s+([\d.]+)%\s+([\d.]+)%\s*(?:\/\s*([\d.]+%?))?\s*\)$/.exec(v);
    if (m) {
        const [r, g, b] = hsl(Number(m[1]), Number(m[2]) / 100, Number(m[3]) / 100);
        return { r, g, b, a: alphaOf(m[4]) };
    }
    m = /^oklch\(\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)\s*(?:\/\s*([\d.]+%?))?\s*\)$/.exec(v);
    if (m) {
        const [r, g, b] = oklch(Number(m[1]), Number(m[2]), Number(m[3]));
        return { r, g, b, a: alphaOf(m[4]) };
    }
    m = /^color-mix\(in oklab,\s*(.+)\s+([\d.]+)%,\s*transparent\)$/.exec(v);
    if (m) {
        const c = parseColor(m[1]);
        return { ...c, a: c.a * (Number(m[2]) / 100) };
    }
    throw new Error(`can't parse colour ${value}`);
}

export function over(top: Rgba, bottom: Rgba): Rgba {
    const mix = (t: number, b: number) => t * top.a + b * (1 - top.a);
    return { r: mix(top.r, bottom.r), g: mix(top.g, bottom.g), b: mix(top.b, bottom.b), a: 1 };
}

const luminance = (c: Rgba) => 0.2126 * decode(c.r) + 0.7152 * decode(c.g) + 0.0722 * decode(c.b);

export function contrast(fg: Rgba, bg: Rgba): number {
    const [hi, lo] = [luminance(fg), luminance(bg)].sort((x, y) => y - x);
    return (hi + 0.05) / (lo + 0.05);
}
