import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { expect, within } from "storybook/test";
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
            { key: "high", label: "High in", values: ["protein", "fiber"], valueClass: { protein: "text-macro-protein", fiber: "text-macro-fiber" }, tone: "accent", param: "nutrients" },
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

export const SwitchingFilters: Story = {
    play: async ({ canvas, canvasElement, userEvent }) => {
        const body = within(canvasElement.ownerDocument.body);
        const input = canvas.getByRole("combobox");
        await userEvent.click(canvas.getByRole("button", { name: "Show filters" }));
        await userEvent.click(await body.findByRole("option", { name: "Low in" }));
        await expect(body.getByRole("option", { name: "Low in" })).toHaveAttribute("aria-selected", "true");
        await expect(body.getByRole("option", { name: "carbs" })).toBeVisible();
        await expect(input).toHaveValue("low:");

        await userEvent.keyboard("{ArrowLeft}{ArrowUp}{ArrowRight}{ArrowDown}{Enter}");
        await expect(input).toHaveValue("high:fiber ");

        await userEvent.click(canvas.getByRole("button", { name: "Show filters" }));
        await userEvent.click(await body.findByRole("option", { name: "Low in" }));
        await userEvent.click(body.getByRole("option", { name: "High in" }));
        await expect(body.queryByRole("option", { name: "fiber" })).toBeNull();
        await expect(input).toHaveValue("high:fiber high:");
        await userEvent.keyboard("{Escape}");
        await expect(input).toHaveValue("");
        await expect(body.queryByRole("option")).toBeNull();

        await userEvent.type(input, "low:");
        await userEvent.click(await body.findByRole("option", { name: "Tag" }));
        await expect(body.getByRole("option", { name: "cereal" })).toBeVisible();
        await expect(input).toHaveValue("tag:");
    },
};
