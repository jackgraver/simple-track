import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { MoreVertical, Pencil, Plus } from "lucide-vue-next";
import { expect, screen, userEvent, waitFor } from "storybook/test";
import DropdownMenu from "./DropdownMenu.vue";
import IconButton from "./IconButton.vue";
import MenuAction from "./MenuAction.vue";
import MenuDisclosure from "./MenuDisclosure.vue";

const meta = {
    title: "UI/MenuDisclosure",
    component: MenuDisclosure,
    tags: ["autodocs"],
    args: { label: "Other plans", icon: Plus },
    parameters: {
        a11y: {
            // Reka hides the page behind the open menu and traps focus in it.
            config: { rules: [{ id: "aria-hidden-focus", enabled: false }] },
        },
    },
    render: (args) => ({
        components: { DropdownMenu, IconButton, MenuAction, MenuDisclosure, MoreVertical },
        setup: () => ({ args, Pencil, isOpen: ref(true) }),
        template: `<div class="flex h-80 justify-end p-4">
            <DropdownMenu v-model:open="isOpen">
                <template #trigger><IconButton label="Actions"><MoreVertical /></IconButton></template>
                <MenuAction :icon="Pencil">Edit</MenuAction>
                <MenuDisclosure v-bind="args">
                    <MenuAction>Hotel gym</MenuAction>
                    <MenuAction>Upper body</MenuAction>
                </MenuDisclosure>
            </DropdownMenu>
        </div>`,
    }),
} satisfies Meta<typeof MenuDisclosure>;
export default meta;
type Story = StoryObj<typeof meta>;

/** Opening it keeps the menu open, and the arrow keys carry on into the new rows. */
export const Default: Story = {
    play: async () => {
        const row = await screen.findByRole("menuitem", { name: "Other plans" });
        await expect(row).toHaveAttribute("aria-expanded", "false");
        await userEvent.click(row);
        await expect(row).toHaveAttribute("aria-expanded", "true");
        const first = await screen.findByRole("menuitem", { name: "Hotel gym" });
        row.focus();
        await userEvent.keyboard("{ArrowDown}");
        await waitFor(() => expect(first).toHaveFocus());
    },
};

export const Loading: Story = { args: { open: true, loading: true } };
