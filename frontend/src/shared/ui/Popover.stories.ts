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

export const Shared: Story = {
    render: (args) => ({
        components: { Popover },
        setup: () => {
            const open = ref(false);
            const el = ref<HTMLElement | null>(null);
            const name = ref("Oats bowl");
            const show = (e: MouseEvent, n: string) => {
                el.value = e.currentTarget as HTMLElement;
                name.value = n;
                open.value = true;
            };
            return { args, open, el, name, show };
        },
        template: `<div class="flex gap-3">
            <button v-for="n in ['Oats bowl', 'Banana']" :key="n" type="button" data-peek class="rounded-control border border-line px-3 py-1 text-sm text-fg" @click="show($event, n)">{{ n }}</button>
            <Popover v-bind="args" :label="name" :reference="el" keep-open-on="[data-peek]" v-model:open="open">
                <p class="m-0 text-sm text-fg">{{ name }}</p>
            </Popover>
        </div>`,
    }),
};
