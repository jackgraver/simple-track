import type { ChartType, Plugin } from "chart.js";

export type MarkerPoint = { index: number; lines: string[] };

declare module "chart.js" {
    interface PluginOptionsByType<TType extends ChartType> {
        eventMarkers?: { indices: number[]; color: string };
    }
}

/** Dashed vertical line at each marked index, with a small dot on the x axis. Options: plugins.eventMarkers. */
export const eventMarkers: Plugin<"line"> = {
    id: "eventMarkers",
    afterDatasetsDraw(chart, _args, opts) {
        const o = opts as { indices?: number[]; color?: string } | undefined;
        if (!o?.indices?.length) return;
        const x = chart.scales.x;
        const area = chart.chartArea;
        if (!x) return;
        const { ctx } = chart;
        const color = o.color ?? chart.options.color?.toString() ?? "currentColor";
        ctx.save();
        ctx.strokeStyle = color;
        ctx.fillStyle = color;
        ctx.lineWidth = 1;
        ctx.setLineDash([3, 3]);
        for (const i of o.indices) {
            const px = x.getPixelForValue(i);
            ctx.beginPath();
            ctx.moveTo(px, area.top);
            ctx.lineTo(px, area.bottom);
            ctx.stroke();
        }
        ctx.setLineDash([]);
        for (const i of o.indices) {
            ctx.beginPath();
            ctx.arc(x.getPixelForValue(i), area.top + 3, 3, 0, Math.PI * 2);
            ctx.fill();
        }
        ctx.restore();
    },
};

/** Tooltip footer lines for the hovered index (the tooltip's index mode already snaps to it). */
export function markerFooter(points: MarkerPoint[]) {
    const by = new Map(points.map((p) => [p.index, p.lines]));
    return (items: { dataIndex: number }[]) => by.get(items[0]?.dataIndex ?? -1) ?? [];
}
