import type { Meta, StoryObj } from "@storybook/vue3-vite";
// The component is generic, which Meta<typeof X> can't infer: type the story args by hand.
type Args = { label: string; modelValue: string | null; options: { label: string; value: string }[] };
import { ref } from "vue";
import TilePicker from "./TilePicker.vue";

const meta = {
    title: "UI/TilePicker",
    component: TilePicker as unknown as Meta<Args>["component"],
    tags: ["autodocs"],
    args: {
        label: "Cover",
        modelValue: "a",
        options: ["a", "b", "c", "d", "e"].map((value) => ({ value, label: `Image ${value.toUpperCase()}` })),
    },
    render: (args: Args) => ({
        components: { TilePicker },
        setup: () => ({ args, v: ref(args.modelValue) }),
        template: `<div class="w-80"><TilePicker v-bind="args" v-model="v" v-slot="{ option }">
            <span class="flex h-full items-center justify-center bg-surface-2 text-fg">{{ option.value }}</span>
        </TilePicker></div>`,
    }),
} satisfies Meta<Args>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const NothingPicked: Story = { args: { modelValue: null } };
