import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Button from "./Button.vue";
import Reveal from "./Reveal.vue";

const meta = {
    title: "UI/Reveal",
    component: Reveal,
    tags: ["autodocs"],
} satisfies Meta<typeof Reveal>;
export default meta;
type Story = StoryObj<typeof meta>;

export const FollowUp: Story = {
    render: () => ({
        components: { Reveal, Button },
        setup: () => ({ open: ref(false) }),
        template: `<div class="flex flex-col gap-4">
            <p class="m-0 text-sm text-fg">Step one stays where it is.</p>
            <Reveal><p v-if="open" class="m-0 text-sm text-fg">The follow-up fades up below it.</p></Reveal>
            <Button @click="open = !open">{{ open ? "Hide" : "Next" }}</Button>
        </div>`,
    }),
};

export const Swap: Story = {
    render: () => ({
        components: { Reveal, Button },
        setup: () => ({ editing: ref(false) }),
        template: `<div class="flex flex-col gap-4">
            <Reveal swap>
                <p v-if="editing" key="form" class="m-0 text-sm text-fg">The form, in place of the summary.</p>
                <p v-else key="summary" class="m-0 text-sm text-fg">The summary.</p>
            </Reveal>
            <Button @click="editing = !editing">{{ editing ? "Cancel" : "Edit" }}</Button>
        </div>`,
    }),
};
