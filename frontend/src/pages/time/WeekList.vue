<script setup lang="ts">
// Phone: the week as a list of days.
import { MoreVertical, Plus } from "lucide-vue-next";
import { computed } from "vue";
import type { TimeBlock, TimeCategory } from "~/api/time/types";
import { Button, Card, IconButton, List, Menu, Section, type MenuItem } from "~/shared/ui";
import BlockRow from "./BlockRow.vue";
import { spansOf, type Lane } from "./domain/timeDay";

const props = defineProps<{ lanes: (Lane & { title: string })[]; blocks: TimeBlock[]; categories: Map<number, TimeCategory>; menuFor: (lane: Lane) => MenuItem[] }>();
const emit = defineEmits<{ edit: [block: TimeBlock, lane: Lane]; add: [lane: Lane]; menu: [key: string, lane: Lane] }>();

const days = computed(() => props.lanes.map((lane) => ({ lane, spans: spansOf(props.blocks, lane.kind, lane.day) })));
const done = computed(() => new Set(props.blocks.map((b) => b.planned_block_id)));
</script>

<template>
    <div class="flex flex-col gap-6">
        <Section v-for="{ lane, spans } in days" :key="lane.key" :title="lane.title">
            <template #actions>
                <Button size="sm" variant="ghost" :aria-label="`Add to ${lane.title}`" @click="emit('add', lane)"><Plus aria-hidden="true" class="size-4" />Add</Button>
                <Menu :items="menuFor(lane)" @select="emit('menu', $event, lane)">
                    <IconButton :label="`Options for ${lane.title}`" size="sm"><MoreVertical class="size-5" /></IconButton>
                </Menu>
            </template>
            <Card v-if="spans.length" padding="none">
                <List>
                    <BlockRow
                        v-for="s in spans"
                        :key="s.block.id"
                        :span="s"
                        :category="categories.get(s.block.category_id)"
                        :done="done.has(s.block.id)"
                        @click="emit('edit', s.block, lane)"
                    />
                </List>
            </Card>
            <p v-else class="m-0 text-sm text-fg-muted">{{ lane.kind === "planned" ? "Nothing planned" : "Nothing logged" }}</p>
        </Section>
    </div>
</template>
