import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Button from "./Button.vue";
import PendingSave from "./PendingSave.vue";

const meta = {
    title: "UI/PendingSave",
    component: PendingSave,
    tags: ["autodocs"],
} satisfies Meta<typeof PendingSave>;
export default meta;
type Story = StoryObj<typeof meta>;

const row = `<div class="relative w-72 overflow-hidden rounded-card border border-line bg-surface px-4 py-3">
    <PendingSave :pending="pending" :failed="failed" v-slot="{ saving }">
        <span class="text-sm text-fg" :class="saving ? 'opacity-60' : ''">Greek yogurt, 200 g</span>
    </PendingSave>
</div>`;

export const Idle: Story = {
    render: () => ({ components: { PendingSave }, setup: () => ({ pending: false, failed: false }), template: row }),
};

export const Saving: Story = {
    parameters: { a11y: { context: { exclude: [".opacity-60"] } } },
    render: () => ({ components: { PendingSave }, setup: () => ({ pending: true, failed: false }), template: row }),
};

export const Interactive: Story = {
    render: () => ({
        components: { Button, PendingSave },
        setup() {
            const pending = ref(false);
            const failed = ref(false);
            const save = (fail: boolean) => {
                pending.value = true;
                failed.value = false;
                setTimeout(() => {
                    failed.value = fail;
                    pending.value = false;
                }, 1200);
            };
            return { pending, failed, save };
        },
        template: `<div class="flex flex-col gap-3">${row}<div class="flex gap-2"><Button size="sm" @click="save(false)">Save</Button><Button size="sm" variant="danger" @click="save(true)">Save and fail</Button></div></div>`,
    }),
};
