import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Avatar from "./Avatar.vue";
import Popover from "./Popover.vue";

const meta = {
    title: "UI/Popover",
    component: Popover,
    tags: ["autodocs"],
    args: { triggerLabel: "Account" },
} satisfies Meta<typeof Popover>;
export default meta;
type Story = StoryObj<typeof meta>;

const render =
    (startOpen: boolean): Story["render"] =>
    (args) => ({
        components: { Avatar, Popover },
        setup: () => ({ args, open: ref(startOpen) }),
        template: `<Popover v-bind="args" v-model:open="open">
            <template #trigger><Avatar name="Jack" /></template>
            <p class="m-0 text-sm text-fg">Signed in as jack</p>
        </Popover>`,
    });

export const Closed: Story = { render: render(false) };
export const Open: Story = { render: render(true) };

export const Anchored: Story = {
    render: (args) => ({
        components: { Popover },
        setup: () => ({ args, open: ref(true) }),
        template: `<Popover v-bind="args" label="Oats bowl" v-model:open="open">
            <template #anchor><button type="button" class="rounded-control border border-line px-3 py-1 text-sm text-fg" :aria-expanded="open" @click="open = !open">Oats bowl</button></template>
            <p class="m-0 text-sm text-fg">150 kcal</p>
        </Popover>`,
    }),
};
