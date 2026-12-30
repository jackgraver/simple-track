import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { expect, fn, within } from "storybook/test";
import FilterInput from "./FilterInput.vue";
import type { QueryFilter } from "./filterQuery";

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

const manyTags = [
    { key: "low", label: "Low in", values: ["carbs", "fat"], tone: "warn", param: "nutrients" },
    { key: "tag", label: "Tag", values: ["breakfast", "cereal", "dinner", "snack"], tone: "success", param: "tags" },
] satisfies QueryFilter[];

export const StaysOpenWhileClicking: Story = {
    args: { filters: manyTags },
    play: async ({ canvas, canvasElement, userEvent }) => {
        const body = within(canvasElement.ownerDocument.body);
        const input = canvas.getByRole<HTMLInputElement>("combobox");
        const values = () => within(body.getByRole("listbox", { name: "Suggestions" })).getAllByRole("option").map((o) => o.textContent.trim());

        await userEvent.click(canvas.getByRole("button", { name: "Show filters" }));
        await userEvent.click(await body.findByRole("option", { name: "Low in" }));
        await expect(values()).toEqual(["carbs", "fat"]);
        await userEvent.click(body.getByRole("listbox", { name: "Suggestions" })); // the empty space under the values
        await userEvent.click(body.getByRole("option", { name: "Tag" }));
        await expect(values()).toEqual(["breakfast", "cereal", "dinner"]);
        await expect(input).toHaveFocus();

        await userEvent.click(input.parentElement!.parentElement!); // the field's own padding
        await userEvent.click(input);
        await expect(input).toHaveFocus();
        await expect(values()).toEqual(["breakfast", "cereal", "dinner"]);

        await userEvent.keyboard("sna");
        await expect(values()).toEqual(["snack"]);
        await userEvent.click(body.getByRole("option", { name: "snack" }));
        await expect(input).toHaveValue("tag:snack ");
        await expect(input).toHaveFocus();

        await userEvent.clear(input);
        await userEvent.type(input, "rice low:");
        await expect(values()).toEqual(["carbs", "fat"]);
        await userEvent.pointer({ keys: "[MouseLeft]", target: input, offset: 2 }); // on "rice"
        await expect(input.selectionStart).toBe(2);
        await expect(values()).toEqual(["carbs", "fat"]);
    },
};

const onParentEnter = fn();

/** The parent picks a search result on Enter, so Enter on the field's buttons must not reach it. */
export const EnterOnButtons: Story = {
    args: { modelValue: "oats" },
    render: (args) => ({
        components: { FilterInput },
        setup: () => ({ args, v: ref(args.modelValue), onParentEnter }),
        template: `<div class="w-96" @keydown.enter="onParentEnter"><FilterInput v-bind="args" v-model="v" /></div>`,
    }),
    play: async ({ canvas, canvasElement, userEvent }) => {
        onParentEnter.mockClear();
        const body = within(canvasElement.ownerDocument.body);
        canvas.getByRole("button", { name: "Clear search" }).focus();
        await userEvent.keyboard("{Enter}");
        await expect(canvas.getByRole("combobox")).toHaveValue("");
        canvas.getByRole("button", { name: "Show filters" }).focus();
        await userEvent.keyboard("{Enter}");
        await expect(await body.findByRole("option", { name: "High in" })).toBeVisible();
        await expect(onParentEnter).not.toHaveBeenCalled();
    },
};
