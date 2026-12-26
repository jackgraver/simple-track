import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import FilterInput from "./FilterInput.vue";

const meta = {
    title: "UI/FilterInput",
    component: FilterInput,
    tags: ["autodocs"],
    args: {
        ariaLabel: "Search",
        placeholder: "Search, or try high:protein",
        modelValue: "",
        filters: [
            { key: "high", label: "High in", values: ["protein", "fiber"], tone: "accent", param: "nutrients" },
            { key: "low", label: "Low in", values: ["carbs", "fat"], tone: "warn", param: "nutrients" },
            { key: "tag", label: "Tag", values: ["cereal", "meal prep"], tone: "success", param: "tags" },
        ],
    },
    render: (args) => ({
        components: { FilterInput },
        setup: () => ({ args, v: ref(args.modelValue) }),
        template: `<div class="w-96"><FilterInput v-bind="args" v-model="v" /></div>`,
    }),
} satisfies Meta<typeof FilterInput>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};
export const WithFilters: Story = { args: { modelValue: 'oats high:protein low:fat tag:"meal prep"' } };
export const UnknownValue: Story = { args: { modelValue: "tag:nope oats" } };
export const Disabled: Story = { args: { disabled: true } };
