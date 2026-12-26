import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { expect, within } from "storybook/test";
import Combobox from "./Combobox.vue";

const options = ["Bench press", "Back squat", "Deadlift", "Overhead press", "Barbell row", "Pull-up", "Dip"].map((label, i) => ({
    label,
    value: i + 1,
}));

const meta = {
    title: "UI/Combobox",
    component: Combobox,
    tags: ["autodocs"],
    args: { options, placeholder: "Add exercise…" },
    render: (args) => ({
        components: { Combobox },
        setup: () => ({ args, picked: ref("nothing yet") }),
        template: `<div class="w-80"><Combobox v-bind="args" @select="(o) => (picked = o.label)" /><p class="mt-3 text-sm text-fg-muted">Picked: {{ picked }}</p></div>`,
    }),
} satisfies Meta<typeof Combobox>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Loading: Story = { args: { loading: true, hasMore: true } };
export const Empty: Story = { args: { options: [], emptyText: "No exercises yet" } };
export const Disabled: Story = { args: { disabled: true } };
export const Stale: Story = { args: { stale: true, filter: false } };

export const Creatable: Story = {
    args: { creatable: true, placeholder: "Search or create" },
    render: (args) => ({
        components: { Combobox },
        setup: () => ({ args, picked: ref("nothing yet") }),
        template: `<div class="w-80"><Combobox v-bind="args" @select="(o) => (picked = o.label)" @create="(t) => (picked = 'new ' + t)" /><p class="mt-3 text-sm text-fg-muted">Picked: {{ picked }}</p></div>`,
    }),
    play: async ({ canvas, canvasElement, userEvent }) => {
        const body = within(canvasElement.ownerDocument.body);
        const input = canvas.getByRole("combobox");
        await userEvent.type(input, "dip");
        await expect(await body.findByRole("option", { name: "Dip" })).toBeVisible();
        await expect(body.queryByRole("option", { name: /Create/ })).toBeNull();
        await userEvent.type(input, "s{Enter}");
        await expect(await canvas.findByText("Picked: new dips")).toBeVisible();
        await expect(input).toHaveValue("");
    },
};
