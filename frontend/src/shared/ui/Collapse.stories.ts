import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Button from "./Button.vue";
import Collapse from "./Collapse.vue";

const meta = {
    title: "UI/Collapse",
    component: Collapse,
    tags: ["autodocs"],
    args: { open: false },
} satisfies Meta<typeof Collapse>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Toggle: Story = {
    render: () => ({
        components: { Collapse, Button },
        setup: () => ({ open: ref(false) }),
        template: `<div class="flex flex-col gap-3">
            <Button block :aria-expanded="open" @click="open = !open">{{ open ? "Hide details" : "Show details" }}</Button>
            <Collapse :open="open">
                <div class="flex h-48 items-center justify-center rounded-card border border-line bg-surface text-sm text-fg">Tall content</div>
            </Collapse>
            <p class="m-0 text-sm text-fg-muted">This line slides down instead of jumping.</p>
        </div>`,
    }),
};

export const Open: Story = {
    args: { open: true },
    render: (args) => ({
        components: { Collapse },
        setup: () => ({ args }),
        template: `<Collapse v-bind="args"><p class="m-0 text-sm text-fg">Shown from the start.</p></Collapse>`,
    }),
};
