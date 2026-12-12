import type { Meta, StoryObj } from "@storybook/vue3-vite";
import Disclosure from "./Disclosure.vue";

const meta = {
    title: "UI/Disclosure",
    component: Disclosure,
    tags: ["autodocs"],
    args: { summary: "What is e1RM?" },
    render: (args) => ({
        components: { Disclosure },
        setup: () => ({ args }),
        template: `<Disclosure v-bind="args"><p class="m-0">An estimated one-rep max, from the best set of the last 4 weeks.</p></Disclosure>`,
    }),
} satisfies Meta<typeof Disclosure>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Closed: Story = {};
export const Open: Story = {
    render: (args) => ({
        components: { Disclosure },
        setup: () => ({ args }),
        template: `<Disclosure v-bind="args" open><p class="m-0">An estimated one-rep max, from the best set of the last 4 weeks.</p></Disclosure>`,
    }),
};
