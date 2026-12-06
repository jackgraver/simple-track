import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import SlidingHighlight from "./SlidingHighlight.vue";

const meta = {
    title: "UI/SlidingHighlight",
    component: SlidingHighlight,
    tags: ["autodocs"],
} satisfies Meta<typeof SlidingHighlight>;
export default meta;
type Story = StoryObj<typeof meta>;

export const NavList: Story = {
    render: () => ({
        components: { SlidingHighlight },
        setup: () => ({ items: ["Gym", "Plans", "Progression", "Weight"], current: ref("Plans") }),
        template: `<SlidingHighlight as="nav" aria-label="Example" class="w-56">
            <a
                v-for="item in items"
                :key="item"
                href="#"
                data-highlight
                class="relative flex min-h-row items-center rounded-control px-2 text-sm"
                :class="item === current ? 'font-medium text-fg' : 'text-fg-muted'"
                :aria-current="item === current ? 'page' : undefined"
                @click.prevent="current = item"
            >{{ item }}</a>
        </SlidingHighlight>`,
    }),
};
