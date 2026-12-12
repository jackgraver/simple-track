import type { Meta, StoryObj } from "@storybook/vue3-vite";
import ProgressBar from "./ProgressBar.vue";

const meta = {
    title: "UI/ProgressBar",
    component: ProgressBar,
    tags: ["autodocs"],
    args: { value: 7406, max: 8000, label: "Steps: 7,406 of 8,000 a day" },
    decorators: [() => ({ template: `<div class="w-72"><story /></div>` })],
} satisfies Meta<typeof ProgressBar>;
export default meta;
type Story = StoryObj<typeof meta>;

export const InProgress: Story = {};
export const Empty: Story = { args: { value: 0, label: "Cardio: 0 of 60 minutes" } };
export const Done: Story = { args: { value: 4, max: 4, tone: "success", label: "Sessions: 4 of 4" } };
export const Over: Story = { args: { value: 2700, max: 2500, tone: "warn", label: "Calories: 2,700 of 2,500" } };
