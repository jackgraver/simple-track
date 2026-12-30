/** Category colours by `TimeCategory.color`: 0 is grey, then `chart-1..5`. */
export const TONES = [
    { name: "Grey", dot: "bg-fg-subtle", edge: "border-l-fg-subtle", tint: "bg-fg-subtle/15" },
    { name: "Blue", dot: "bg-chart-1", edge: "border-l-chart-1", tint: "bg-chart-1/15" },
    { name: "Green", dot: "bg-chart-2", edge: "border-l-chart-2", tint: "bg-chart-2/15" },
    { name: "Orange", dot: "bg-chart-3", edge: "border-l-chart-3", tint: "bg-chart-3/15" },
    { name: "Purple", dot: "bg-chart-4", edge: "border-l-chart-4", tint: "bg-chart-4/15" },
    { name: "Pink", dot: "bg-chart-5", edge: "border-l-chart-5", tint: "bg-chart-5/15" },
] as const;

export const toneOf = (color: number | undefined) => TONES[color ?? 0] ?? TONES[0];
