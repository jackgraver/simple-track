import type { Meta, StoryObj } from "@storybook/vue3-vite";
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
        template: `<div class="flex w-64 flex-col gap-2"><ColorPicker v-model="color" /><span class="text-sm text-fg-muted tabular-nums">{{ color }}</span></div>`,
    }),
};
