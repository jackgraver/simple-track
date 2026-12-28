import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Sortable from "./Sortable.vue";
import ListGroup from "./List.vue";
import ListRow from "./ListRow.vue";
import SortableItem from "./SortableItem.vue";

const meta = {
    title: "UI/Sortable",
    component: Sortable,
    tags: ["autodocs"],
} satisfies Meta<typeof Sortable>;
export default meta;
type Story = StoryObj<typeof meta>;

const move = (list: string[], from: number, to: number) => {
    const next = [...list];
    next.splice(to, 0, ...next.splice(from, 1));
    return next;
};

export const List: Story = {
    render: () => ({
        components: { Sortable, SortableItem },
        setup() {
            const items = ref(["Squat", "Romanian deadlift", "Walking lunge", "Leg curl", "Calf raise"]);
            return { items, onReorder: (from: number, to: number) => (items.value = move(items.value, from, to)) };
        },
        template: `<Sortable @reorder="onReorder">
            <ol class="flex w-72 flex-col gap-2">
                <SortableItem v-for="(item, index) in items" :id="item" :key="item" :index tag="li">
                    <div class="flex min-h-row items-center gap-3 rounded-card border border-line bg-surface px-3 text-sm">
                        <span class="w-4 text-right text-fg-muted tabular-nums">{{ index + 1 }}</span>{{ item }}
                    </div>
                </SortableItem>
            </ol>
        </Sortable>`,
    }),
};

export const ListRows: Story = {
    render: () => ({
        components: { Sortable, SortableItem, ListGroup, ListRow },
        setup() {
            const items = ref(["Bench press", "Incline dumbbell press", "Cable fly", "Triceps pushdown"]);
            const opened = ref("");
            return { items, opened, onReorder: (from: number, to: number) => (items.value = move(items.value, from, to)) };
        },
        template: `<div class="w-80">
            <ListGroup>
                <Sortable @reorder="onReorder">
                    <SortableItem v-for="(item, index) in items" :id="item" :key="item" :index as-child variant="row">
                        <ListRow @click="opened = item">
                            <template #leading><span class="w-4 text-right tabular-nums">{{ index + 1 }}</span></template>
                            {{ item }}
                        </ListRow>
                    </SortableItem>
                </Sortable>
            </ListGroup>
            <p class="mt-2 text-sm text-fg-muted">Opened: {{ opened || "none" }}</p>
        </div>`,
    }),
};

export const Grid: Story = {
    render: () => ({
        components: { Sortable, SortableItem },
        setup() {
            const items = ref(Array.from({ length: 10 }, (_, i) => `Item ${i + 1}`));
            return { items, onReorder: (from: number, to: number) => (items.value = move(items.value, from, to)) };
        },
        template: `<Sortable @reorder="onReorder">
            <div class="grid w-96 grid-cols-3 gap-3">
                <SortableItem v-for="(item, index) in items" :id="item" :key="item" :index>
                    <a href="#" class="flex aspect-[2/3] items-end rounded-card border border-line bg-surface-2 p-2 text-sm text-fg no-underline" @click.prevent>
                        #{{ index + 1 }} {{ item }}
                    </a>
                </SortableItem>
            </div>
        </Sortable>`,
    }),
};

/** Sections of different heights, picked up by their heading only; the rows inside sort on their own. */
export const Nested: Story = {
    render: () => ({
        components: { Sortable, SortableItem },
        setup() {
            const sections = ref([
                { name: "Lifts", rows: ["Squat", "Leg press", "Leg curl", "Calf raise"] },
                { name: "Mobility", rows: ["Cat cow"] },
                { name: "Core", rows: ["Plank", "Dead bug"] },
            ]);
            const onSection = (from: number, to: number) => sections.value.splice(to, 0, ...sections.value.splice(from, 1));
            const onRow = (section: { rows: string[] }, from: number, to: number) => (section.rows = move(section.rows, from, to));
            return { sections, onSection, onRow };
        },
        template: `<Sortable @reorder="onSection">
            <div class="flex w-72 flex-col">
                <SortableItem v-for="(section, index) in sections" :id="section.name" :key="section.name" :index uneven handle="[data-heading]" class="bg-canvas pb-4">
                    <h3 data-heading class="cursor-grab py-2 text-sm font-semibold text-fg select-none">{{ section.name }}</h3>
                    <Sortable @reorder="(from, to) => onRow(section, from, to)">
                        <ol class="flex flex-col gap-2">
                            <SortableItem v-for="(row, i) in section.rows" :id="row" :key="row" :index="i" tag="li">
                                <div class="flex min-h-row items-center rounded-card border border-line bg-surface px-3 text-sm">{{ row }}</div>
                            </SortableItem>
                        </ol>
                    </Sortable>
                </SortableItem>
            </div>
        </Sortable>`,
    }),
};

export const Disabled: Story = {
    render: () => ({
        components: { Sortable, SortableItem },
        setup: () => ({ items: ["First", "Second", "Third"] }),
        template: `<Sortable>
            <ul class="flex w-72 flex-col gap-2">
                <SortableItem v-for="(item, index) in items" :id="item" :key="item" :index disabled tag="li">
                    <div class="flex min-h-row items-center rounded-card border border-line bg-surface px-3 text-sm">{{ item }}</div>
                </SortableItem>
            </ul>
        </Sortable>`,
    }),
};
