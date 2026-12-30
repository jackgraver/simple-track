import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { ref } from "vue";
import Button from "./Button.vue";
import Input from "./Input.vue";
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

/** The row's own button opens the form, so the swap removes the focused control. */
const editableRow: Story["render"] = () => ({
    components: { Reveal, Button, Input },
    setup: () => ({ editing: ref(false) }),
    template: `<Reveal swap>
        <div v-if="editing" key="form" class="flex gap-2"><Input model-value="Large bottle" aria-label="Label" /><Button @click="editing = false">Cancel</Button></div>
        <div v-else key="row"><Button @click="editing = true">Edit</Button></div>
    </Reveal>`,
});

export const SwapFocusDesktop: Story = {
    globals: { viewport: { value: "desktop" } },
    render: editableRow,
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await userEvent.click(canvas.getByRole("button", { name: "Edit" }));
        await waitFor(() => expect(canvas.getByLabelText("Label")).toHaveFocus());
        await userEvent.click(canvas.getByRole("button", { name: "Cancel" }));
        await waitFor(() => expect(canvas.getByRole("button", { name: "Edit" })).toHaveFocus());
    },
};

export const SwapFocusPhone: Story = {
    globals: { viewport: { value: "phone" } },
    render: editableRow,
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await userEvent.click(canvas.getByRole("button", { name: "Edit" }));
        const input = await canvas.findByLabelText("Label");
        await waitFor(() => expect(input).toBeVisible());
        await expect(input).not.toHaveFocus();
    },
};
