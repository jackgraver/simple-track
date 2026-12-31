import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { MoreVertical, Pencil } from "lucide-vue-next";
import { expect, screen, userEvent, waitFor } from "storybook/test";
import DropdownMenu from "./DropdownMenu.vue";
import IconButton from "./IconButton.vue";
import MenuAction from "./MenuAction.vue";
import MenuPages from "./MenuPages.vue";
import MenuSub from "./MenuSub.vue";
import { useIsDesktop } from "./useIsDesktop";

const meta = {
    title: "UI/MenuSub",
    component: MenuSub,
    tags: ["autodocs"],
    args: { label: "Travel", note: "2 plans" },
    parameters: {
        a11y: {
            // Reka hides the page behind the open menu and traps focus in it.
            config: { rules: [{ id: "aria-hidden-focus", enabled: false }] },
        },
    },
    render: (args) => ({
        components: { DropdownMenu, IconButton, MenuAction, MenuPages, MenuSub, MoreVertical },
        setup: () => ({ args, Pencil, isOpen: ref(true), sub: ref(false), isDesktop: useIsDesktop() }),
        template: `<div class="flex h-80 justify-center p-4">
            <DropdownMenu v-model:open="isOpen">
                <template #trigger><IconButton label="Actions"><MoreVertical /></IconButton></template>
                <MenuPages :open="sub && !isDesktop" :label="args.label" @back="sub = false">
                    <MenuAction :icon="Pencil">Edit</MenuAction>
                    <MenuSub v-bind="args" v-model:open="sub">
                        <MenuAction>Hotel gym</MenuAction>
                        <MenuAction>Bodyweight</MenuAction>
                    </MenuSub>
                    <template #page>
                        <MenuAction>Hotel gym</MenuAction>
                        <MenuAction>Bodyweight</MenuAction>
                    </template>
                </MenuPages>
            </DropdownMenu>
        </div>`,
    }),
} satisfies Meta<typeof MenuSub>;
export default meta;
type Story = StoryObj<typeof meta>;

/** The arrow keys go into the rows and back out, beside the menu or on its second page. */
export const Default: Story = {
    play: async () => {
        const row = await screen.findByRole("menuitem", { name: /^Travel/ });
        row.focus();
        await userEvent.keyboard("{ArrowRight}");
        await expect(await screen.findByRole("menuitem", { name: "Hotel gym" })).toBeVisible();
        await waitFor(() => {
            const rows = screen.getAllByRole("menuitem", { name: /^(Hotel gym|Back from Travel)$/ });
            return expect(rows[0]).toHaveFocus();
        });
        await userEvent.keyboard("{ArrowLeft}");
        await waitFor(() => expect(screen.queryByRole("menuitem", { name: "Hotel gym" })).toBeNull());
        await waitFor(() => expect(screen.getByRole("menuitem", { name: /^Travel/ })).toHaveFocus());
    },
};
