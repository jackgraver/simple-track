import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { Plus, X } from "lucide-vue-next";
import { ref, type Component } from "vue";
import Button from "./Button.vue";
import Card from "./Card.vue";
import ListRow from "./ListRow.vue";
import ReorderList from "./ReorderList.vue";

// The component is generic, which Meta<typeof X> can't infer: the stories take no args.
type Args = Record<string, never>;
const meta = {
    title: "UI/ReorderList",
    component: ReorderList as unknown as Meta<Args>["component"],
    tags: ["autodocs"],
    parameters: { layout: "padded" },
} satisfies Meta<Args>;
export default meta;
type Story = StoryObj<Args>;

type Lift = { id: number; name: string; goal: string; note?: string };
const lifts: Lift[] = [
    { id: 1, name: "Bench press", goal: "225 × 5" },
    { id: 2, name: "Incline dumbbell press", goal: "80 × 8" },
    { id: 3, name: "Cable fly", goal: "40 × 12", note: "Every other session" },
    { id: 4, name: "Triceps pushdown", goal: "60 × 10" },
];

const move = <T>(list: T[], from: number, to: number) => {
    const next = [...list];
    next.splice(to, 0, ...next.splice(from, 1));
    return next;
};

const story = (initialOpen: number | null, pendingId: number | null = null, seams = false): Story => ({
    parameters: pendingId ? { a11y: { context: { exclude: ['[aria-busy="true"]'] } } } : {},
    render: () => ({
        components: { ReorderList: ReorderList as unknown as Component, Card, Button, ListRow, Plus, X },
        setup() {
            const items = ref(lifts);
            const open = ref<number | null>(initialOpen);
            return {
                items,
                open,
                key: (l: Lift) => l.id,
                label: (l: Lift) => l.name,
                pending: (l: Lift) => l.id === pendingId,
                seams,
                onReorder: (from: number, to: number) => (items.value = move(items.value, from, to)),
                removeItem: (l: Lift) => (items.value = items.value.filter((x) => x.id !== l.id)),
            };
        },
        template: `<Card padding="none" class="w-96">
            <ReorderList v-model:open="open" :items :item-key="key" :item-label="label" :pending numbered @reorder="onReorder">
                <template #default="{ item }">{{ item.name }}</template>
                <template #subtitle="{ item }">{{ item.note }}</template>
                <template #trailing="{ item }">{{ item.goal }}</template>
                <template v-if="seams" #seam>
                    <span class="flex items-center gap-2 py-1 text-2xs text-fg-muted"><span class="h-px flex-1 bg-line"></span>Rest 2 min<span class="h-px flex-1 bg-line"></span></span>
                </template>
                <template #actions="{ item }">
                    <Button variant="danger" @click="removeItem(item)"><template #icon-left><X class="size-4" /></template>Remove</Button>
                </template>
                <template #append>
                    <ListRow @click="() => {}"><template #leading><Plus class="size-4" aria-hidden="true" /></template><span class="text-fg-muted">Add exercise</span></ListRow>
                </template>
            </ReorderList>
        </Card>`,
    }),
});

/** Tap a row to open it; drag (or long-press on touch) to reorder. */
export const Collapsed = story(null);
/** An open row: Move up / Move down for keyboard and screen readers, then the caller's actions. */
export const Open = story(2);
/** A row waiting on the server dims like any pending ListRow. */
export const Pending = story(null, 3);
/** `seam` puts the caller's content between rows instead of the divider (e.g. a running total). */
export const Seams = story(null, null, true);
