import type { Meta, StoryObj } from "@storybook/vue3-vite";
// The component is generic, which Meta<typeof X> can't infer: type the story args by hand.
type Args = { label: string; modelValue: string; options: { label: string; value: string }[]; size?: "md" | "sm" };
import { ref } from "vue";
import SegmentedControl from "./SegmentedControl.vue";

const meta = {
    title: "UI/SegmentedControl",
    component: SegmentedControl as unknown as Meta<Args>["component"],
    tags: ["autodocs"],
    args: {
        label: "Theme",
        modelValue: "dark",
        options: [
            { label: "Dark", value: "dark" },
            { label: "Light", value: "light" },
            { label: "System", value: "system" },
        ],
    },
    render: (args: Args) => ({
        components: { SegmentedControl },
        setup: () => ({ args, v: ref(args.modelValue) }),
        template: `<div class="w-80"><SegmentedControl v-bind="args" v-model="v" /></div>`,
    }),
} satisfies Meta<Args>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const TwoOptions: Story = {
    args: { modelValue: "a", options: [{ label: "Metric", value: "a" }, { label: "Imperial", value: "b" }] },
};
/** The most it takes: the labels still fit a phone on one line. */
export const SixOptions: Story = {
    args: {
        label: "Time range",
        modelValue: "3m",
        options: ["1 mo", "3 mo", "6 mo", "1 yr", "All", "Custom"].map((label) => ({ label, value: label.replace(" mo", "m") })),
    },
};
/** Slim inline switch beside a value. Looks 30px tall; each item's hit area still reaches 44px. */
export const Small: Story = {
    args: { modelValue: "b", size: "sm", options: [{ label: "135", value: "a" }, { label: "140", value: "b" }] } as Args,
};
