import type { Meta, StoryObj } from "@storybook/vue3-vite";
import Button from "./Button.vue";
import Card from "./Card.vue";
import Page from "./Page.vue";

const meta = {
    title: "UI/Page",
    component: Page,
    tags: ["autodocs"],
    parameters: { layout: "fullscreen" },
    args: { title: "Gym", links: [{ name: "Schedule", to: "/gym/plans" }, { name: "Progression", to: "/gym/progression" }] },
} satisfies Meta<typeof Page>;
export default meta;
type Story = StoryObj<typeof meta>;

const content = `<Card><p class="m-0 text-sm text-fg-muted">Page content</p></Card>`;

export const WithLinks: Story = {
    render: (args) => ({
        components: { Card, Page },
        setup: () => ({ args }),
        template: `<Page v-bind="args">${content}</Page>`,
    }),
};

export const WithActions: Story = {
    args: { title: "Water sizes", links: [] },
    render: (args) => ({
        components: { Button, Card, Page },
        setup: () => ({ args }),
        template: `<Page v-bind="args"><template #meta>Updated today</template><template #actions><Button size="sm">Add size</Button></template>${content}</Page>`,
    }),
};

export const NoHeader: Story = {
    args: { title: undefined, links: [] },
    render: (args) => ({
        components: { Card, Page },
        setup: () => ({ args }),
        template: `<Page v-bind="args">${content}</Page>`,
    }),
};
