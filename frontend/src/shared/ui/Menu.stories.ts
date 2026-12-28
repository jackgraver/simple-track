import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ArrowDown, ArrowUp, Copy, FolderInput, MoreVertical, Pencil, Trash2 } from "lucide-vue-next";
import { expect, fn, screen, userEvent } from "storybook/test";
import IconButton from "./IconButton.vue";
import Menu from "./Menu.vue";

const meta = {
    title: "UI/Menu",
    component: Menu,
    tags: ["autodocs"],
    args: {
        items: [
            { key: "edit", label: "Edit", icon: Pencil },
            { key: "copy", label: "Duplicate", icon: Copy },
            { key: "archive", label: "Archive (unavailable)", disabled: true },
            { key: "delete", label: "Delete", icon: Trash2, tone: "danger" },
        ],
    },
    render: (args) => ({
        components: { Menu, IconButton, MoreVertical },
        setup: () => ({ args }),
        template: `<div class="flex justify-end p-4"><Menu v-bind="args"><IconButton label="Actions"><MoreVertical /></IconButton></Menu></div>`,
    }),
} satisfies Meta<typeof Menu>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const AlignStart: Story = { args: { align: "start" } };

/** Groups with and without a label. "Archive to" has no items, so it doesn't show. */
export const Grouped: Story = {
    args: {
        onSelect: fn(),
        items: [
            { items: [{ key: "rename", label: "Rename", icon: Pencil }] },
            {
                label: "Order",
                items: [
                    { key: "up", label: "Move up", icon: ArrowUp, disabled: true },
                    { key: "down", label: "Move down", icon: ArrowDown },
                ],
            },
            {
                label: "Move to",
                items: [
                    { key: "move:clothes", label: "Clothes", icon: FolderInput },
                    { key: "move:toiletries", label: "Toiletries", icon: FolderInput },
                ],
            },
            { label: "Archive to", items: [] },
            { items: [{ key: "delete", label: "Delete", icon: Trash2, tone: "danger" }] },
        ],
    },
    parameters: {
        a11y: {
            // Reka hides the page behind the open menu and traps focus in it.
            config: { rules: [{ id: "aria-hidden-focus", enabled: false }] },
        },
    },
    play: async ({ args, canvas }) => {
        const trigger = canvas.getByRole("button", { name: "Actions" });
        await userEvent.click(trigger);
        await userEvent.click(await screen.findByRole("menuitem", { name: "Toiletries" }));
        await expect(args.onSelect).toHaveBeenCalledOnce();
        await expect(args.onSelect).toHaveBeenCalledWith("move:toiletries");

        trigger.focus();
        await userEvent.keyboard("{Enter}");
        await screen.findByRole("menu");
        await expect(screen.getAllByRole("group")).toHaveLength(2);
        await expect(screen.getByRole("group", { name: "Order" })).toBeVisible();
        await expect(screen.getByRole("group", { name: "Move to" })).toBeVisible();
        await expect(screen.getAllByRole("separator")).toHaveLength(3);
        await expect(screen.queryByText("Archive to")).toBeNull();
    },
};
