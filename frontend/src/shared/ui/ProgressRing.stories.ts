import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { Check } from "lucide-vue-next";
import ProgressRing from "./ProgressRing.vue";

const meta = {
    title: "UI/ProgressRing",
    component: ProgressRing,
    tags: ["autodocs"],
    args: { value: 2, max: 4, label: "2 of 4 sessions this week" },
} satisfies Meta<typeof ProgressRing>;
export default meta;
type Story = StoryObj<typeof meta>;

export const InProgress: Story = {};
export const Empty: Story = { args: { value: 0, label: "0 of 4 sessions this week" } };
export const Done: Story = {
    args: { value: 4, tone: "success", label: "Week done: 4 of 4 sessions" },
    render: (args) => ({
        components: { ProgressRing, Check },
        setup: () => ({ args }),
        template: `<ProgressRing v-bind="args"><Check aria-hidden="true" class="size-4 text-success" stroke-width="3" /></ProgressRing>`,
    }),
};
