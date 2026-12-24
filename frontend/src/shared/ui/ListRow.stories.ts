import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ChevronRight, Circle, CircleCheck, Dumbbell, MoreVertical, Pencil, Trash2 } from "lucide-vue-next";
import Badge from "./Badge.vue";
import Menu from "./Menu.vue";
import Card from "./Card.vue";
import IconButton from "./IconButton.vue";
import List from "./List.vue";
import ListRow from "./ListRow.vue";

const meta = {
    title: "UI/List",
    component: ListRow,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
} satisfies Meta<typeof ListRow>;
export default meta;
type Story = StoryObj<typeof meta>;

const components = { Menu, List, ListRow, Card, Badge, IconButton, ChevronRight, Dumbbell, MoreVertical, Pencil, Trash2 };

/**
 * One list, every state. Rows with a click handler are buttons. Desktop (lg+): Edit/Delete show on
 * hover or focus-within. Mobile: an IconButton in `#end` is the way in (never hover-only). `#end` sits beside the row's main element, so a clickable row never nests buttons.
 */
export const Showcase: Story = {
    // Pending rows dim to opacity-60 until the server confirms (docs/design/PRINCIPLES.md §6), which
    // takes muted text below 4.5:1 (3.2:1 dark, 2.8:1 light). Kept on purpose.
    parameters: { a11y: { context: { exclude: ['[aria-busy="true"]'] } } },
    render: () => ({
        components,
        setup: () => ({ ping: () => {} }),
        template: `
        <div class="max-w-xl"><Card padding="none"><List>
            <ListRow @click="ping">
                <template #leading><Dumbbell class="size-5" /></template>
                Bench press
                <template #subtitle>3 × 8 · 80 kg</template>
                <template #trailing><ChevronRight class="size-4" /></template>
            </ListRow>
            <ListRow selected @click="ping">
                <template #leading><Dumbbell class="size-5" /></template>
                Overhead press (selected)
                <template #subtitle>3 × 10 · 40 kg</template>
                <template #trailing><Badge tone="success">+2.5</Badge></template>
            </ListRow>
            <ListRow pending>
                <template #leading><Dumbbell class="size-5" /></template>
                Squat (pending)
                <template #subtitle>Saving…</template>
            </ListRow>
            <ListRow error>
                <template #leading><Dumbbell class="size-5" /></template>
                Romanian deadlift (failed to save)
                <template #subtitle>Red ring until retried</template>
            </ListRow>
            <ListRow disabled>
                <template #leading><Dumbbell class="size-5" /></template>
                Deadlift (disabled)
            </ListRow>
            <ListRow @click="ping">
                Row with actions
                <template #subtitle>Hover or focus on desktop</template>
                <template #end>
                    <IconButton label="More actions" size="sm" class="lg:hidden"><MoreVertical /></IconButton>
                </template>
                <template #actions>
                    <IconButton label="Edit" size="sm"><Pencil /></IconButton>
                    <IconButton label="Delete" size="sm" variant="danger"><Trash2 /></IconButton>
                </template>
            </ListRow>
            <ListRow>A static row with a very long title that should truncate instead of wrapping onto a second line at any width
                <template #trailing>12:30</template>
            </ListRow>
        </List></Card></div>`,
    }),
};

/** Clickable row plus an always-visible `#end` action (an IconButton, or a Menu trigger). Check at 390 and 1280. */
export const ClickableWithEnd: Story = {
    render: () => ({
        components,
        setup: () => ({ ping: () => {}, items: [{ key: "edit", label: "Edit", icon: Pencil }, { key: "delete", label: "Delete", icon: Trash2, tone: "danger" }] }),
        template: `
        <div class="max-w-xl"><Card padding="none"><List>
            <ListRow @click="ping">
                Back squat
                <template #subtitle>Prev 225lbs</template>
                <template #trailing><Badge tone="success">Done</Badge></template>
                <template #end><IconButton label="Remove exercise" variant="danger"><Trash2 /></IconButton></template>
            </ListRow>
            <ListRow @click="ping">
                Romanian deadlift
                <template #subtitle>Prev 185lbs</template>
                <template #end>
                    <Menu :items="items"><IconButton label="More actions"><MoreVertical /></IconButton></Menu>
                </template>
            </ListRow>
        </List></Card></div>`,
    }),
};

export const ClickableWithStart: Story = {
    render: () => ({
        components: { ...components, Circle, CircleCheck },
        setup: () => ({ ping: () => {} }),
        template: `
        <div class="max-w-xl"><Card padding="none"><List>
            <ListRow @click="ping">
                <template #start><IconButton label="Log Chicken rice bowl"><Circle /></IconButton></template>
                Chicken rice bowl
                <template #subtitle>680 kcal · P 55</template>
            </ListRow>
            <ListRow @click="ping">
                <template #start><IconButton label="Un-log Oats"><CircleCheck class="text-success" /></IconButton></template>
                Oats
                <template #subtitle>520 kcal · P 42</template>
            </ListRow>
        </List></Card></div>`,
    }),
};

/** `square`: under a card header the rows don't touch the card's top corners, so they stay square. */
export const SquareUnderHeader: Story = {
    render: () => ({
        components,
        setup: () => ({ ping: () => {} }),
        template: `
        <div class="max-w-xl"><Card padding="none" class="overflow-hidden"><template #header><h2 class="m-0 text-sm font-semibold">Meals</h2></template><List>
            <ListRow square selected @click="ping">Chicken rice bowl</ListRow>
            <ListRow square @click="ping">Oats</ListRow>
        </List></Card></div>`,
    }),
};
