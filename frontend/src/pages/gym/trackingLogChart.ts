import type { ChartData, ChartOptions } from "chart.js";
import { chartTheme, type ChartTheme } from "~/shared/chart/theme";
import { addDays, daysBetween, formatYmd, type Ymd } from "~/utils/day";

const formatShortLabel = (day: Ymd) => formatYmd(day, { month: "short", day: "numeric" }, "en-US");

const formatLabelWithYear = (day: Ymd) => formatYmd(day, { month: "short", day: "numeric", year: "numeric" }, "en-US");

/**
 * One point per calendar day through `selectedYmd` (inclusive); latest row wins if duplicates.
 * Labels carry the year once the same day could appear twice.
 */
export function seriesThroughSelectedDay(
    rows: readonly { date: Ymd; value: number }[],
    selectedYmd: Ymd,
): { labels: string[]; values: number[] } {
    const byDay = new Map<Ymd, number>();
    for (const r of rows) {
        if (r.date <= selectedYmd) byDay.set(r.date, r.value);
    }
    const keys = [...byDay.keys()].sort();
    const overAYear = keys.length > 0 && daysBetween(keys[0]!, keys[keys.length - 1]!) >= 365;
    return {
        labels: keys.map(overAYear ? formatLabelWithYear : formatShortLabel),
        values: keys.map((k) => byDay.get(k)!),
    };
}

/** Fixed window of `dayCount` calendar days ending on `selectedYmd`; missing days are 0. */
export function seriesLastDaysThroughSelectedDay(
    rows: readonly { date: Ymd; value: number }[],
    selectedYmd: Ymd,
    dayCount = 14,
): { labels: string[]; values: number[] } {
    const byDay = new Map<Ymd, number>();
    for (const r of rows) {
        byDay.set(r.date, r.value);
    }
    const keys: Ymd[] = [];
    for (let i = dayCount - 1; i >= 0; i--) {
        keys.push(addDays(selectedYmd, -i));
    }
    return {
        labels: keys.map(formatShortLabel),
        values: keys.map((k) => byDay.get(k) ?? 0),
    };
}

export function trackingChartLabel(
    title: string,
    series: { labels: string[]; values: number[] },
    maxPoints = 14,
): string {
    const n = series.values.length;
    if (n === 0) return `${title}: no entries`;
    const from = Math.max(0, n - maxPoints);
    const points = series.labels
        .slice(from)
        .map((label, i) => `${label} ${series.values[from + i]!.toLocaleString()}`)
        .join(", ");
    return from > 0 ? `${title}, last ${n - from} of ${n} entries: ${points}` : `${title}: ${points}`;
}

const Y_AXIS_PADDING = 5;

function buildTrackingScaleOptions(
    datasetLabel: string,
    t: ChartTheme,
    values: number[],
    yMinFixed?: number,
) {
    let yMin: number | undefined = yMinFixed;
    let yMax: number | undefined;
    if (values.length > 0) {
        const dataMin = Math.min(...values);
        const dataMax = Math.max(...values);
        yMin = yMinFixed ?? dataMin - Y_AXIS_PADDING;
        yMax = dataMax + Y_AXIS_PADDING;
    }
    return {
        x: {
            ticks: { color: t.muted, maxRotation: 45 },
            grid: { color: t.grid },
        },
        y: {
            ticks: { color: t.muted },
            grid: { color: t.grid },
            ...(yMin != null ? { min: yMin } : {}),
            ...(yMax != null ? { max: yMax } : {}),
            title: {
                display: true,
                text: datasetLabel,
                color: t.muted,
            },
        },
    };
}

export function buildTrackingLineChart(
    labels: string[],
    values: number[],
    datasetLabel: string,
    lineColor?: string,
): { data: ChartData<"line">; options: ChartOptions<"line"> } {
    const t = chartTheme();
    const lineColor_ = lineColor ?? t.series[0];
    const data: ChartData<"line"> = {
        labels,
        datasets: [
            {
                label: datasetLabel,
                data: values,
                borderColor: lineColor_,
                backgroundColor: lineColor_,
                tension: 0.2,
                fill: false,
                pointRadius: 3,
                pointHoverRadius: 5,
                borderWidth: 2,
            },
        ],
    };
    const options: ChartOptions<"line"> = {
        responsive: true,
        maintainAspectRatio: false,
        interaction: { mode: "index", intersect: false },
        plugins: {
            legend: { labels: { color: t.muted } },
        },
        scales: buildTrackingScaleOptions(datasetLabel, t, values),
    };
    return { data, options };
}

export function buildTrackingBarChart(
    labels: string[],
    values: number[],
    datasetLabel: string,
    barColor?: string,
): { data: ChartData<"bar">; options: ChartOptions<"bar"> } {
    const t = chartTheme();
    const barColor_ = barColor ?? t.series[1];
    const data: ChartData<"bar"> = {
        labels,
        datasets: [
            {
                label: datasetLabel,
                data: values,
                backgroundColor: barColor_,
                borderColor: barColor_,
                borderWidth: 0,
                borderRadius: 4,
            },
        ],
    };
    const options: ChartOptions<"bar"> = {
        responsive: true,
        maintainAspectRatio: false,
        interaction: { mode: "index", intersect: false },
        plugins: {
            legend: { labels: { color: t.muted } },
        },
        scales: buildTrackingScaleOptions(datasetLabel, t, values, 0),
    };
    return { data, options };
}
