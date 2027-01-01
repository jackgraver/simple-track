import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import Disclosure from "./Disclosure.vue";

const meta = {
    title: "UI/Disclosure",
    component: Disclosure,
    tags: ["autodocs"],
    args: { summary: "What is e1RM?" },
    render: (args) => ({
        components: { Disclosure },
        setup: () => ({ args }),
        template: `<Disclosure v-bind="args"><p class="m-0">An estimated one-rep max, from the best set of the last 4 weeks.</p></Disclosure>`,
    }),
} satisfies Meta<typeof Disclosure>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Closed: Story = {};
export const Toggle: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const summary = canvas.getByRole("button", { name: "What is e1RM?" });
        await expect(summary).toHaveAttribute("aria-expanded", "false");
        await userEvent.click(summary);
        await expect(summary).toHaveAttribute("aria-expanded", "true");
        await waitFor(() => expect(canvas.getByText(/estimated one-rep max/)).toBeVisible());
        await userEvent.click(summary);
        await expect(summary).toHaveAttribute("aria-expanded", "false");
    },
};
export const Open: Story = {
    render: (args) => ({
        components: { Disclosure },
        setup: () => ({ args }),
        template: `<Disclosure v-bind="args" open><p class="m-0">An estimated one-rep max, from the best set of the last 4 weeks.</p></Disclosure>`,
    }),
};
