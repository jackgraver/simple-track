<script setup lang="ts">
import { computed, ref } from "vue";
import { Ellipsis } from "lucide-vue-next";
import type { ComparisonOutcome, MediaComparison, MediaType } from "~/api/media/types";
import { useDeleteComparison, useUpdateComparison } from "~/api/media/mutations";
import { useMediaComparisons } from "~/api/media/queries";
import { Button, Card, EmptyState, ErrorState, IconButton, List, ListRow, Menu, type MenuItem, SkeletonList, useDelayedFlag } from "~/shared/ui";
import { formatDate } from "~/utils/dateUtil";

const props = defineProps<{ type: MediaType; canWrite: boolean }>();
const emit = defineEmits<{ compare: [] }>();

const query = useMediaComparisons(() => props.type);
const items = computed(() => query.data.value ?? []);
const showSkeleton = useDelayedFlag(computed(() => query.isPending.value));
const update = useUpdateComparison();
const remove = useDeleteComparison();
const pendingId = ref<number | null>(null);

function menu(c: MediaComparison): MenuItem[] {
    return [
        { key: "left", label: `Prefer ${c.left.title}`, disabled: c.outcome === "left" },
        { key: "right", label: `Prefer ${c.right.title}`, disabled: c.outcome === "right" },
        { key: "tie", label: "About the same", disabled: c.outcome === "tie" },
        { key: "delete", label: "Delete answer", tone: "danger" },
    ];
}

async function onMenu(c: MediaComparison, key: string) {
    pendingId.value = c.id;
    try {
        if (key === "delete") await remove.mutateAsync(c.id);
        else await update.mutateAsync({ id: c.id, outcome: key as ComparisonOutcome });
    } catch {
        // The mutation's toast reports it.
    } finally {
        pendingId.value = null;
    }
}

function winner(c: MediaComparison) {
    return c.outcome === "right" ? c.right : c.left;
}
function loser(c: MediaComparison) {
    return c.outcome === "right" ? c.left : c.right;
}
</script>

<template>
    <ErrorState v-if="query.isError.value && !query.data.value" :error="query.error.value" title="Couldn't load your answers" @retry="query.refetch()" />
    <SkeletonList v-else-if="showSkeleton" :rows="6" />
    <EmptyState v-else-if="!query.isPending.value && !items.length" title="No answers yet" :description="canWrite ? 'Every answer you give shows up here, to change or delete.' : undefined">
        <template v-if="canWrite" #action>
            <Button variant="primary" @click="emit('compare')">Start comparing</Button>
        </template>
    </EmptyState>
    <Card v-else-if="items.length" padding="none">
        <List>
            <ListRow v-for="c in items" :key="c.id" :pending="pendingId === c.id">
                <template v-if="c.outcome === 'tie'">
                    {{ c.left.title }} <span class="text-fg-muted">≈</span> {{ c.right.title }}
                </template>
                <template v-else>
                    {{ winner(c).title }} <span class="text-fg-muted">over</span> {{ loser(c).title }}
                </template>
                <template #subtitle>
                    {{ c.outcome === "tie" ? "About the same" : "Preferred" }} · {{ formatDate(c.created_at) }}
                </template>
                <template v-if="canWrite" #end>
                    <Menu :items="menu(c)" @select="onMenu(c, $event)">
                        <IconButton :label="`Change answer: ${c.left.title} vs ${c.right.title}`" variant="ghost"><Ellipsis /></IconButton>
                    </Menu>
                </template>
            </ListRow>
        </List>
    </Card>
</template>
