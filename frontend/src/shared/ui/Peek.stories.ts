import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, screen, userEvent, within } from "storybook/test";
import Peek from "./Peek.vue";

const meta = {
    title: "UI/Peek",
    component: Peek,
    tags: ["autodocs"],
    args: { label: "Fat by kind" },
    render: (args) => ({
        components: { Peek },
        setup: () => ({ args }),
        template: `<div class="w-48 p-10"><Peek v-bind="args">
            <div class="h-1.5 rounded-full bg-macro-fat"></div>
            <template #panel><p class="m-0 text-xs text-fg">Saturated 1.9 g</p></template>
        </Peek></div>`,
    }),
} satisfies Meta<typeof Peek>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Closed: Story = {};
export const HoverOnly: Story = { args: { hoverOnly: true } };
export const Keyboard: Story = {
    play: async ({ canvasElement }) => {
        const trigger = within(canvasElement).getByRole("button", { name: "Fat by kind" });
        trigger.focus();
        await userEvent.keyboard("{Enter}");
        await expect(await screen.findByText("Saturated 1.9 g")).toBeVisible();
        await expect(trigger).toHaveFocus();
    },
};
