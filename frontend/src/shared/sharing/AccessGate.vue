<script setup lang="ts">
import { computed, provide, ref } from "vue";
import { Lock } from "lucide-vue-next";
import { SHARING_PARTS } from "~/api/sharing/parts.gen";
import { switcherCountKey, useOwnerScope, useShareAccess, useSharers } from "~/composables/sharing/owners";
import { selectOwner, type RouteAccess } from "~/composables/sharing/selection";
import { Avatar, Button, Card, EmptyState } from "~/shared/ui";

/**
 * Stands in for a page that is only for changing data (logging, planning) when the person it shows
 * hasn't given you write access there. `needs` is the route's `meta.shareNeeds`. On a page without a
 * person switcher it also says whose data this is, so nobody logs into the wrong one.
 */
const props = defineProps<{ needs?: RouteAccess }>();

const scope = useOwnerScope();
const access = useShareAccess();
const sharers = useSharers(() => scope.module);

const allowed = computed(() => {
    if (access.isOwn || !props.needs) return true;
    return props.needs !== "own" && access.can(props.needs);
});
const person = computed(() => sharers.value.find((p) => p.id === scope.owner));
const name = computed(() => person.value?.username ?? "They");
const moduleLabel = computed(() => (SHARING_PARTS.find((p) => p.node === scope.module)?.label ?? "data").toLowerCase());
const switchers = ref(0);
provide(switcherCountKey, switchers);
const label = computed(() => (SHARING_PARTS.find((p) => p.node === props.needs)?.label ?? "this page").toLowerCase());
const description = computed(() =>
    props.needs === "own" ? "This page only works with your own data." : `${name.value} lets you see ${label.value}, not change it.`,
);

function showMine() {
    if (scope.module) selectOwner(scope.module, null);
}
</script>

<template>
    <p v-if="person && allowed && switchers === 0" class="m-0 flex shrink-0 items-center gap-2 py-2 text-sm text-fg-muted">
        <Avatar :name="person.username" :color="person.profile_color" size="sm" />
        <span class="min-w-0 truncate"><span class="font-medium text-fg">{{ person.username }}</span>’s {{ moduleLabel }}</span>
    </p>
    <slot v-if="allowed" />
    <Card v-else-if="!access.pending.value" padding="none" class="mx-auto mt-4 w-full max-w-xl">
        <EmptyState :icon="Lock" title="You can't change this" :description="description">
            <template #action><Button @click="showMine">Switch to yours</Button></template>
        </EmptyState>
    </Card>
</template>
