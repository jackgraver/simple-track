import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import { Check, ChevronRight, Lock, Plus, Unlock } from "lucide-vue-next";
import Button from "./Button.vue";
import IconButton from "./IconButton.vue";
import IconSwap from "./IconSwap.vue";

const meta = {
    title: "UI/IconSwap",
    component: IconSwap,
    args: { icon: Plus },
} satisfies Meta<typeof IconSwap>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Examples: Story = {
    render: () => ({
        components: { Button, IconButton, IconSwap },
        setup: () => ({ added: ref(false), locked: ref(false), done: ref(false), Check, ChevronRight, Lock, Plus, Unlock }),
        template: `
            <div class="flex flex-wrap items-center gap-4">
                <Button variant="secondary" @click="added = !added">
                    <template #icon-left>
                        <IconSwap :icon="added ? Check : Plus" class="size-4" :class="added ? 'text-success' : ''" />
                    </template>
                    {{ added ? "Added" : "Add" }}
                </Button>
                <IconButton :label="locked ? 'Unlock protein' : 'Lock protein'" :aria-pressed="locked" @click="locked = !locked">
                    <IconSwap :icon="locked ? Lock : Unlock" class="size-4" :class="locked ? 'text-accent' : ''" />
                </IconButton>
                <IconButton :label="done ? 'Mark not done' : 'Mark done'" :aria-pressed="done" @click="done = !done">
                    <IconSwap :icon="done ? Check : ChevronRight" class="size-5" :class="done ? 'text-success' : 'text-fg-subtle'" />
                </IconButton>
            </div>`,
    }),
};
