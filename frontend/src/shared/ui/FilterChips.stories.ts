import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import FilterChips from "./FilterChips.vue";

const meta = {
    title: "UI/FilterChips",
    component: FilterChips,
    tags: ["autodocs"],
    args: {
        label: "Filters",
        modelValue: [],
        options: [
            { label: "High protein", value: "high-protein" },
            { label: "High fiber", value: "high-fiber" },
            { label: "Low carb", value: "low-carb" },
            { label: "Low fat", value: "low-fat" },
        ],
    },
    render: (args) => ({
        components: { FilterChips },
        setup: () => ({ args, v: ref(args.modelValue) }),
        template: `<div class="w-80"><FilterChips v-bind="args" v-model="v" /></div>`,
    }),
} satisfies Meta<typeof FilterChips>;
export default meta;
type Story = StoryObj<typeof meta>;

export const NoneOn: Story = {};
export const SomeOn: Story = { args: { modelValue: ["high-protein", "low-carb"] } };
