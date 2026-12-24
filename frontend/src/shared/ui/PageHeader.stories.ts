import type { Meta, StoryObj } from "@storybook/vue3-vite";
import Button from "./Button.vue";
import Card from "./Card.vue";
import IconButton from "./IconButton.vue";
import PageHeader from "./PageHeader.vue";
import Section from "./Section.vue";

const meta = {
    title: "UI/PageHeader and Section",
    component: PageHeader,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
    args: { title: "Water sizes & goal" },
} satisfies Meta<typeof PageHeader>;
export default meta;
type Story = StoryObj<typeof meta>;

export const TitleOnly: Story = {};
export const Borderless: Story = { args: { borderless: true } };
export const WithActionsAndMeta: Story = {
    render: (args) => ({
        components: { PageHeader, Button },
        setup: () => ({ args }),
        template: `<PageHeader v-bind="args"><template #meta>Updated today</template><template #actions><Button variant="ghost" size="sm">Back</Button><Button variant="primary" size="sm">Add size</Button></template></PageHeader>`,
    }),
};

/** A page: header, then `gap-6` between sections. Below lg the title moves to the mobile top bar and actions wrap under the meta. */
export const PageWithSections: Story = {
    render: (args) => ({
        components: { PageHeader, Section, Card, Button },
        setup: () => ({ args }),
        template: `
        <div class="mx-auto flex max-w-3xl flex-col gap-6">
            <PageHeader v-bind="args"><template #actions><Button variant="ghost" size="sm">Back to diet</Button></template></PageHeader>
            <Section title="Display"><Card><p class="m-0 text-sm text-fg-muted">Section content goes in a Card, a List or a form.</p></Card></Section>
            <Section title="Saved sizes"><template #actions><Button size="sm" variant="secondary">Add</Button></template><Card><p class="m-0 text-sm text-fg-muted">A section with an action.</p></Card></Section>
        </div>`,
    }),
};

/** Quick links: ghost buttons that collapse into a ⋯ menu when they don't fit. */
export const WithLinks: Story = {
    args: {
        title: "Diet",
        links: [
            { name: "Plan meals", onClick: () => {} },
            { name: "Targets", onClick: () => {} },
            { name: "New saved meal", onClick: () => {} },
        ],
    },
};

/** A heading with controls beside it (a day with ‹ › arrows); the first link stays out, the rest go in the ⋯ menu. */
export const HeadingSlotLinksMenu: Story = {
    args: {
        title: "Today",
        linksMenu: true,
        pinnedLinks: 1,
        links: [
            { name: "Plan meals", onClick: () => {} },
            { name: "Targets", onClick: () => {} },
            { name: "Saved meals", onClick: () => {} },
        ],
    },
    render: (args) => ({
        components: { PageHeader, IconButton },
        setup: () => ({ args }),
        template: `<PageHeader v-bind="args"><template #heading="{ titleClass }"><IconButton label="Previous day">‹</IconButton><h1 :class="titleClass">Today <span class="font-medium text-fg-muted">· Sunday, December 13</span></h1><IconButton label="Next day">›</IconButton></template></PageHeader>`,
    }),
};
