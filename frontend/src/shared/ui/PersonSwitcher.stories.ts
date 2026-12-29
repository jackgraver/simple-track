import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import PersonSwitcher from "./PersonSwitcher.vue";

const people = [
    // eslint-disable-next-line no-restricted-syntax -- profile colours are user data (#rrggbb), not a style
    { id: null, name: "dev", color: "#7c3aed" },
    // eslint-disable-next-line no-restricted-syntax -- profile colours are user data (#rrggbb), not a style
    { id: 2, name: "alice", color: "#0e7490" },
    { id: 3, name: "bartholomew-the-long-named", color: null },
];

const meta = {
    title: "UI/PersonSwitcher",
    component: PersonSwitcher,
    tags: ["autodocs"],
    args: { people, subject: "diet", modelValue: null },
    render: (args) => ({
        components: { PersonSwitcher },
        setup: () => {
            const picked = ref(args.modelValue);
            return { args, picked };
        },
        template: `<div class="flex justify-end p-4"><PersonSwitcher v-bind="args" v-model="picked" /></div>`,
    }),
} satisfies Meta<typeof PersonSwitcher>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Own: Story = {};
export const Someone: Story = { args: { modelValue: 2 } };
export const LongName: Story = { args: { modelValue: 3 } };
