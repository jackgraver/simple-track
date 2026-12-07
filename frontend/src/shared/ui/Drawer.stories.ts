import type { Meta, StoryObj } from "@storybook/vue3-vite";
import Button from "./Button.vue";
import Drawer from "./Drawer.vue";
import { drawer } from "./motion";
import { createSlideOver } from "./slideOver";

const meta = {
    title: "UI/Drawer",
    component: Drawer,
    tags: ["autodocs"],
    parameters: { layout: "fullscreen", viewport: { defaultViewport: "phone" } },
} satisfies Meta<typeof Drawer>;
export default meta;
type Story = StoryObj<typeof meta>;

const render =
    (startOpen: boolean): Story["render"] =>
    () => ({
        components: { Button, Drawer },
        setup() {
            const panel = createSlideOver(() => 288, drawer);
            if (startOpen) panel.settle(true);
            return { panel };
        },
        template: `<div class="p-4">
            <Button @click="panel.settle(true)">Open</Button>
            <Drawer title="Navigation" :panel="panel">
                <ul class="m-0 flex list-none flex-col gap-1 p-4">
                    <li class="text-base text-fg">Gym</li>
                    <li class="text-base text-fg-muted">Diet</li>
                    <li class="text-base text-fg-muted">Finances</li>
                </ul>
            </Drawer>
        </div>`,
    });

export const Closed: Story = { args: { title: "Navigation", panel: createSlideOver(() => 288, drawer) }, render: render(false) };
export const Open: Story = {
    args: { title: "Navigation", panel: createSlideOver(() => 288, drawer) },
    parameters: { a11y: { config: { rules: [{ id: "aria-hidden-focus", enabled: false }] } } },
    render: render(true),
};
