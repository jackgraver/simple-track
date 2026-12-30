<script setup lang="ts">
import { computed } from "vue";
import type { TimeCategory } from "~/api/time/types";
import { Card, List, ListRow, Section } from "~/shared/ui";
import { formatDuration, totals, type Span } from "./domain/timeDay";
import { toneOf } from "./domain/tones";

const props = defineProps<{ planned: Span[]; actual: Span[]; categories: Map<number, TimeCategory> }>();
const rows = computed(() => totals(props.planned, props.actual));
</script>

<template>
    <Section v-if="rows.length" title="Totals">
        <Card padding="none">
            <List>
                <ListRow v-for="r in rows" :key="r.categoryId">
                    <template #leading>
                        <span aria-hidden="true" class="size-3 rounded-full" :class="toneOf(categories.get(r.categoryId)?.color).dot"></span>
                    </template>
                    {{ categories.get(r.categoryId)?.name }}
                    <template #trailing>
                        <span class="text-fg">{{ formatDuration(r.actual) }}</span>
                        <span v-if="r.planned">of {{ formatDuration(r.planned) }} planned</span>
                    </template>
                </ListRow>
            </List>
        </Card>
    </Section>
</template>
