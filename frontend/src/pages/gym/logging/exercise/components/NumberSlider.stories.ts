import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import NumberSlider from "./NumberSlider.vue";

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
            { value: 10, label: "Last time", color: "orange", labelPosition: "bottom" },
            { value: 12, label: "Rollover" },
        ],
    },
};
export const Weight: Story = {
    args: { label: "Weight (lbs)", integerOnly: false, step: 0.1, min: 155, max: 205, modelValue: 180.4 },
};
export const WithHint: Story = { args: { hint: "More than last time" } };
export const WithError: Story = { args: { error: "Enter at least 1 minute", label: "Time (minutes)", modelValue: 0 } };
