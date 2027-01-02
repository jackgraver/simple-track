import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import type { Ymd } from "~/utils/day";
import RangeCalendar from "./RangeCalendar.vue";

const meta = {
    title: "UI/RangeCalendar",
    component: RangeCalendar,
    tags: ["autodocs"],
    args: {
        label: "Time range",
        min: "2026-03-05",
        max: "2026-04-20",
        minReason: "Before your first log",
        maxReason: "After your latest log",
        modelValue: null,
    },
    render: (args) => ({
        components: { RangeCalendar },
        setup: () => ({ args, v: ref<{ from: Ymd; to: Ymd } | null>(args.modelValue) }),
        template: `<div class="w-fit"><RangeCalendar v-bind="args" v-model="v" /><output class="text-sm text-fg">{{ v ? v.from + " " + v.to : "none" }}</output></div>`,
    }),
} satisfies Meta<typeof RangeCalendar>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Picked: Story = { args: { modelValue: { from: "2026-04-03", to: "2026-04-14" } } };

/** A day outside the limits says why and can't be picked; the ends can be picked in either order. */
export const Limits: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const day = (name: RegExp) => canvas.getByRole("button", { name });
        await expect(day(/April 21, 2026/)).toHaveAttribute("title", "After your latest log");
        await expect(day(/April 21, 2026/)).toHaveAttribute("aria-disabled", "true");
        await expect(canvas.getByRole("button", { name: "Next month" })).toBeDisabled();
        await userEvent.click(day(/April 21, 2026/));
        await userEvent.click(day(/April 10, 2026/));
        await expect(canvas.getByText("none")).toBeVisible();
        await userEvent.click(canvas.getByRole("button", { name: "Previous month" }));
        await expect(day(/March 4, 2026/)).toHaveAttribute("title", "Before your first log");
        await userEvent.click(day(/March 5, 2026/));
        await expect(canvas.getByText("2026-03-05 2026-04-10")).toBeVisible();
    },
};
