<script setup lang="ts">
import { computed } from "vue";
import { Lock } from "lucide-vue-next";
import { SHARING_PARTS } from "~/api/sharing/parts.gen";
import { useOwnerScope, useShareAccess, useSharers } from "~/composables/sharing/owners";
import { selectOwner, type RouteAccess } from "~/composables/sharing/selection";
import { Button, Card, EmptyState } from "~/shared/ui";

/**
 * Stands in for a page that is only for changing data (logging, planning) when the person it shows
 * hasn't given you write access there. `needs` is the route's `meta.shareNeeds`.
 */
const props = defineProps<{ needs?: RouteAccess }>();

const scope = useOwnerScope();
const access = useShareAccess();
const sharers = useSharers(() => scope.module);

const allowed = computed(() => {
    if (access.isOwn || !props.needs) return true;
    return props.needs !== "own" && access.can(props.needs);
});
const name = computed(() => sharers.value.find((p) => p.id === scope.owner)?.username ?? "They");
const label = computed(() => (SHARING_PARTS.find((p) => p.node === props.needs)?.label ?? "this page").toLowerCase());
const description = computed(() =>
    props.needs === "own" ? "This page only works with your own data." : `${name.value} lets you see ${label.value}, not change it.`,
);

function showMine() {
    if (scope.module) selectOwner(scope.module, null);
}
</script>

<template>
    <slot v-if="allowed" />
    <Card v-else-if="!access.pending.value" padding="none" class="mx-auto mt-4 w-full max-w-xl">
        <EmptyState :icon="Lock" title="You can't change this" :description="description">
            <template #action><Button @click="showMine">Switch to yours</Button></template>
        </EmptyState>
    </Card>
</template>
