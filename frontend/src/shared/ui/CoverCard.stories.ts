import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { Ellipsis, Heart } from "lucide-vue-next";
import Badge from "./Badge.vue";
import Button from "./Button.vue";
import CoverCard from "./CoverCard.vue";
import CoverImage from "./CoverImage.vue";
import IconButton from "./IconButton.vue";
import ProgressBar from "./ProgressBar.vue";

const cover =
    "data:image/svg+xml;utf8," +
    encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2 3"><rect width="2" height="3" fill="slateblue"/></svg>');

const meta = {
    title: "UI/CoverCard",
    component: CoverCard,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
    args: { title: "The Left Hand of Darkness", subtitle: "Ursula K. Le Guin · 1969", to: "/media/1" },
    render: (args) => ({
        components: { CoverCard, CoverImage },
        setup: () => ({ args, cover }),
        template: `<div class="w-40"><CoverCard v-bind="args"><template #cover><CoverImage :src="cover" /></template></CoverCard></div>`,
    }),
} satisfies Meta<typeof CoverCard>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Poster: Story = {};
export const Square: Story = { args: { aspect: "square", title: "Pizzeria Libretto", subtitle: "Italian · Ossington" } };
export const Selected: Story = { args: { selected: true } };
export const Lifted: Story = { args: { lifted: true } };
/** No `to`: the same card as plain content, for a live preview in a form. */
export const Preview: Story = { args: { to: undefined } };
/** The title truncates, and the blank subtitle keeps its line. */
export const LongTitleBlankSubtitle: Story = {
    args: { title: "The Hitchhiker's Guide to the Galaxy: The Complete Trilogy of Five", subtitle: "" },
};

export const AllSlots: Story = {
    args: { actionsAt: "bottom" },
    render: (args) => ({
        components: { Badge, Button, CoverCard, CoverImage, Ellipsis, Heart, IconButton, ProgressBar },
        setup: () => ({ args, cover }),
        template: `
        <div class="w-40">
            <CoverCard v-bind="args">
                <template #cover><CoverImage :src="cover" /></template>
                <template #badges>
                    <span class="absolute top-1.5 right-1.5 text-danger"><Heart aria-hidden="true" class="size-4 fill-current" /><span class="sr-only">Favourite</span></span>
                    <Badge tone="accent" size="md" class="absolute bottom-1.5 left-1.5 tabular-nums">#1</Badge>
                </template>
                <template #details><ProgressBar :value="40" :max="100" label="40% read" class="mt-1.5" /></template>
                <template #footer><Button size="sm" block>Finish</Button></template>
                <template #actions><IconButton label="Reorder" size="sm" variant="secondary"><Ellipsis /></IconButton></template>
            </CoverCard>
        </div>`,
    }),
};
