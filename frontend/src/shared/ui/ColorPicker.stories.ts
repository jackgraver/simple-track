import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, within } from "storybook/test";
import { ref } from "vue";
import ColorPicker from "./ColorPicker.vue";

const meta = {
    title: "UI/ColorPicker",
    component: ColorPicker,
    tags: ["autodocs"],
    // eslint-disable-next-line no-restricted-syntax -- the picker's value is user data (#rrggbb), not a style
    args: { modelValue: "#e393f9" },
} satisfies Meta<typeof ColorPicker>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
    render: (args) => ({
        components: { ColorPicker },
        setup: () => ({ color: ref(args.modelValue) }),
        template: `<div class="flex w-64 flex-col gap-2"><ColorPicker v-model="color" /><span data-testid="value" class="text-sm text-fg-muted tabular-nums">{{ color }}</span></div>`,
    }),
};

/** Saturation and brightness change on their own, and the hue survives a trip through grey. */
export const KeepsHueThroughGrey: Story = {
    ...Default,
    // eslint-disable-next-line no-restricted-syntax -- user data (#rrggbb), not a style
    args: { modelValue: "#00ff00" },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const value = () => canvas.getByTestId("value").textContent ?? "";
        const channels = () => [1, 3, 5].map((i) => parseInt(value().slice(i, i + 2), 16));
        const area = canvas.getByRole("slider", { name: /saturation/i });
        const hue = canvas.getByRole("slider", { name: /hue/i });

        area.focus();
        await userEvent.keyboard("{PageDown>5/}");
        const [r, g, b] = channels();
        await expect(r).toBe(0);
        await expect(b).toBe(0);
        await expect(g).toBeGreaterThan(100);
        await expect(g).toBeLessThan(150);

        await userEvent.keyboard("{Home>10/}");
        const grey = channels();
        await expect(new Set(grey).size).toBe(1);

        // Hue has no effect on a grey, but the next colour uses it.
        hue.focus();
        await userEvent.keyboard("{End}{Home}{ArrowRight}");
        area.focus();
        await userEvent.keyboard("{End>10/}");
        const [r2, g2, b2] = channels();
        await expect(r2).toBeGreaterThan(100);
        await expect(g2).toBeLessThan(10);
        await expect(b2).toBe(0);
    },
};
