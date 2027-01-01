import type { Meta, StoryObj } from "@storybook/vue3-vite";
import Avatar from "./Avatar.vue";

const meta = {
    title: "UI/Avatar",
    component: Avatar,
    tags: ["autodocs"],
    args: { name: "dev", size: "md" },
} satisfies Meta<typeof Avatar>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Sizes: Story = {
    render: (args) => ({
        components: { Avatar },
        setup: () => ({ args }),
        template: `<div class="flex items-center gap-3 p-4"><Avatar v-bind="args" size="xs" /><Avatar v-bind="args" size="sm" /><Avatar v-bind="args" size="md" /><Avatar v-bind="args" size="lg" /></div>`,
    }),
};
export const BrokenImage: Story = { args: { src: "/does-not-exist.png", size: "lg" } };
/** Near-white fills are shaded in black, since a white highlight wouldn't show. */
export const NearWhite: Story = {
    render: (args) => ({
        components: { Avatar },
        // eslint-disable-next-line no-restricted-syntax -- user data (#rrggbb), not styles
        setup: () => ({ args, colors: ["#ffffff", "#dddddd", "#c7c7c7", "#facc15"] }),
        template: `<div class="flex items-center gap-3 p-4"><Avatar v-for="c in colors" :key="c" v-bind="args" :color="c" size="lg" /><Avatar v-bind="args" :color="colors[0]" size="sm" /></div>`,
    }),
};
