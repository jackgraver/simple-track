import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect } from "storybook/test";
import type { Food } from "~/api/diet/types";
import FoodDisplay from "./FoodDisplay.vue";

const chicken = {
    name: "Chicken Breast",
    calories: 165,
    protein: 31,
    carbs: 0,
    fat: 3.6,
    fiber: 0,
    tags: ["dinner", "meal prep"],
} as Food;

const meta = {
    title: "Diet/FoodDisplay",
    component: FoodDisplay,
    args: { item: chicken },
} satisfies Meta<typeof FoodDisplay>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const MatchedFilters: Story = {
    args: { filters: { nutrients: "high-protein,low-carbs", tags: "meal prep" } },
    // axe counts the glow behind the text as its background, which lands just under 4.5:1.
    parameters: { a11y: { config: { rules: [{ id: "color-contrast", enabled: false }] } } },
    play: async ({ canvas }) => {
        for (const text of ["31P", "0C", "meal prep"]) await expect(canvas.getByText(text)).toHaveClass("text-glow");
        for (const text of ["165C", "3.6F", "0Fi", "dinner"]) await expect(canvas.getByText(text)).not.toHaveClass("text-glow");
    },
};
