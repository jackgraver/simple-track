import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, fireEvent, waitFor, within } from "storybook/test";
import { ref } from "vue";
import NumberSlider, { type NumberSliderMarker } from "./NumberSlider.vue";
import { TICK_WIDTH_PX } from "./NumberSliderRuler.vue";

const meta = {
    title: "Gym/NumberSlider",
    component: NumberSlider,
    tags: ["autodocs"],
    args: { label: "Reps", integerOnly: true, max: 50, modelValue: 8 },
    render: (args) => ({
        components: { NumberSlider },
        setup: () => ({ args, value: ref(args.modelValue) }),
        template: `<div class="w-80"><NumberSlider v-bind="args" v-model="value" /></div>`,
    }),
} satisfies Meta<typeof NumberSlider>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Reps: Story = {};
export const HiddenLabel: Story = { args: { hideLabel: true } };
export const WithMarkers: Story = {
    args: {
        markers: [
            { value: 10, label: "Last time", color: "orange" },
            { value: 12, label: "Rollover" },
        ],
    },
};
const sharedMarkers: NumberSliderMarker[] = [
    { value: 10, label: "Last time", color: "orange" },
    { value: 10, label: "Rollover" },
];
export const SharedMarker: Story = {
    args: { markers: sharedMarkers },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await expect(canvas.queryByText("Rollover")).toBeNull();
        await expect(getComputedStyle(canvas.getByText("10"), "::before").backgroundImage).toContain("linear-gradient");
        await expect(canvas.getByRole("slider")).toHaveAccessibleDescription("Last time 10, Rollover 10");
    },
};
export const SharedMarkerSelected: Story = {
    args: { modelValue: 10, markers: sharedMarkers },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await expect(canvas.getByText("Last time")).toBeVisible();
        await expect(canvas.getByText("Rollover")).toBeVisible();
    },
};
export const MarkerSelected: Story = { args: { ...WithMarkers.args, modelValue: 12 } };
export const Weight: Story = {
    args: { label: "Weight (lbs)", integerOnly: false, step: 0.1, min: 155, max: 205, modelValue: 180.4 },
};
export const WithHint: Story = { args: { hint: "More than last time" } };
export const WithError: Story = { args: { error: "Enter at least 1 minute", label: "Time (minutes)", modelValue: 0 } };

/** Click whatever is at a point, as a finger would: the scroll strip covers the whole slider. */
const clickAt = (x: number, y: number) => {
    const target = document.elementFromPoint(x, y);
    if (!target) throw new Error("nothing to click there");
    return fireEvent.click(target, { clientX: x, clientY: y });
};

export const TapBesideTheNumber: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const slider = canvas.getByRole("slider");
        const box = canvasElement.querySelector("[data-no-drawer-swipe]")!.getBoundingClientRect();
        const centre = box.x + box.width / 2;
        const besideNumber = canvas.getByText("8", { selector: "p span" }).getBoundingClientRect().y + 8;
        for (const ticks of [-3, 3]) await clickAt(centre + ticks * TICK_WIDTH_PX, besideNumber);
        await expect(slider).toHaveValue("8");
        // The same distance from the centre on the ruler itself does pick a tick.
        await clickAt(centre + 3 * TICK_WIDTH_PX, box.bottom - 8);
        await expect(slider).toHaveValue("11");
    },
};

export const OffscreenMarker: Story = {
    args: { modelValue: 40, markers: [{ value: 12, label: "Rollover" }] },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const pill = (await canvas.findByText("‹ Rollover 12")).getBoundingClientRect();
        await clickAt(pill.x + pill.width / 2, pill.y + pill.height / 2);
        await expect(canvas.getByRole("slider")).toHaveValue("12");
        await waitFor(() => expect(canvas.queryByText("‹ Rollover 12")).toBeNull());
    },
};

export const OffscreenSharedMarker: Story = {
    args: { modelValue: 40, markers: sharedMarkers },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const pill = (await canvas.findByText("‹ Last time · Rollover 10")).getBoundingClientRect();
        await clickAt(pill.x + pill.width / 2, pill.y + pill.height / 2);
        await expect(canvas.getByRole("slider")).toHaveValue("10");
    },
};
