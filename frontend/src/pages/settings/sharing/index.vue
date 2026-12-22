<script setup lang="ts">
import { ChevronRight, UsersRound } from "lucide-vue-next";
import { computed, ref } from "vue";
import type { SharingNode, SharingPart } from "~/api/sharing/parts.gen";
import { useGrants, usePeople } from "~/api/sharing/queries";
import type { Access, Person } from "~/api/sharing/types";
import { hasFeature } from "~/composables/auth/features";
import {
    Avatar,
    Badge,
    Card,
    EmptyState,
    ErrorState,
    List,
    ListRow,
    Page,
    Section,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import GroceryListSharing from "./GroceryListSharing.vue";
import PersonSharingOverlay from "./PersonSharingOverlay.vue";
import { ACCESS_LABELS, describe, MODULES, partsOf } from "./grants";

const people = usePeople();
const grants = useGrants();
const loading = computed(() => people.isPending.value || grants.isPending.value);
const showSkeleton = useDelayedFlag(loading);
// Only a first load that failed: a failed refetch keeps what is on screen (the query client toasts it).
const loadError = computed(() => (people.isLoadingError.value && people.error.value) || (grants.isLoadingError.value && grants.error.value));
const everyone = computed(() => people.data.value ?? []);

function retry() {
    void people.refetch();
    void grants.refetch();
}

const given = computed(() => {
    const out = new Map<number, Map<SharingNode, Access>>();
    for (const g of grants.data.value?.outgoing ?? []) {
        if (!out.has(g.grantee_id)) out.set(g.grantee_id, new Map());
        out.get(g.grantee_id)!.set(g.node, g.access);
    }
    return out;
});
const noGrants: ReadonlyMap<SharingNode, Access> = new Map();
const givenTo = (p: Person) => given.value.get(p.id) ?? noGrants;
// A grant does nothing while either of us has its module off; the overlay says which.
const givenSummary = (p: Person) =>
    describe(givenTo(p), (m) => !hasFeature(m.feature) || (!!m.feature && !p.features.includes(m.feature))).join(" · ") ||
    "Nothing shared";

const editingId = ref<number | null>(null);
const editOpen = ref(false);
const editing = computed(() => everyone.value.find((p) => p.id === editingId.value) ?? null);
const editingGrants = computed(() => (editing.value ? givenTo(editing.value) : noGrants));

function edit(p: Person) {
    editingId.value = p.id;
    editOpen.value = true;
}

/** What each person shares with me, by module, with the parts they narrowed. */
const received = computed(() => {
    const incoming = grants.data.value?.incoming ?? [];
    return everyone.value
        .map((owner) => {
            const theirs = new Map(incoming.filter((g) => g.owner_id === owner.id).map((g) => [g.node, g]));
            const modules = MODULES.flatMap((m) => {
                const grant = theirs.get(m.node);
                if (!grant) return [];
                const parts = partsOf(m.node).flatMap((p) => {
                    const narrowed = theirs.get(p.node);
                    return narrowed ? [{ part: p, access: narrowed.access }] : [];
                });
                return [{ module: m, access: grant.access, paused: grant.active ? undefined : pausedReason(m, owner), parts }];
            });
            return { owner, modules };
        })
        .filter((r) => r.modules.length);
});

function pausedReason(m: SharingPart, owner: Person): string {
    return hasFeature(m.feature) ? `Off for ${owner.username}` : "Off for you";
}
</script>

<template>
    <Page title="Sharing" class="max-w-xl pb-8">
        <template #meta>Choose what each person can see or change</template>
        <Section title="What you share">
            <Card padding="none">
                <SkeletonList v-if="showSkeleton" :rows="2" />
                <ErrorState v-else-if="loadError" :error="loadError" compact @retry="retry" />
                <EmptyState
                    v-else-if="!loading && !everyone.length"
                    :icon="UsersRound"
                    title="No one to share with yet"
                    description="An admin adds family accounts under Users."
                />
                <List v-else-if="!loading">
                    <ListRow v-for="p in everyone" :key="p.id" @click="edit(p)">
                        <template #leading><Avatar :name="p.username" :color="p.profile_color" size="sm" /></template>
                        {{ p.username }}
                        <template #subtitle>{{ givenSummary(p) }}</template>
                        <template #trailing><ChevronRight aria-hidden="true" class="size-4" /></template>
                    </ListRow>
                </List>
            </Card>
        </Section>

        <Section title="Shared with you">
            <Card padding="none">
                <SkeletonList v-if="showSkeleton" :rows="1" />
                <ErrorState v-else-if="loadError" :error="loadError" compact @retry="retry" />
                <EmptyState v-else-if="!loading && !received.length" title="Nothing shared with you yet" />
                <List v-else-if="!loading">
                    <ListRow v-for="r in received" :key="r.owner.id">
                        <template #leading><Avatar :name="r.owner.username" :color="r.owner.profile_color" size="sm" /></template>
                        {{ r.owner.username }}
                        <template #below>
                            <ul class="m-0 flex list-none flex-col gap-1 pr-1 pl-11 text-sm text-fg-muted lg:pr-2 lg:pl-12">
                                <template v-for="m in r.modules" :key="m.module.node">
                                    <li class="flex items-center justify-between gap-3">
                                        <span :class="m.paused ? '' : 'text-fg'">{{ m.module.label }}</span>
                                        <span v-if="m.paused" class="flex items-center gap-2">
                                            <span class="text-xs">{{ m.paused }}</span>
                                            <Badge>Paused</Badge>
                                        </span>
                                        <span v-else>{{ ACCESS_LABELS[m.access] }}</span>
                                    </li>
                                    <template v-if="!m.paused">
                                        <li v-for="p in m.parts" :key="p.part.node" class="flex items-center justify-between gap-3 pl-3">
                                            <span>{{ p.part.label }}</span>
                                            <span>{{ ACCESS_LABELS[p.access] }}</span>
                                        </li>
                                    </template>
                                </template>
                            </ul>
                        </template>
                    </ListRow>
                </List>
            </Card>
        </Section>

        <Section v-if="hasFeature('diet')" title="Grocery list">
            <GroceryListSharing :people="everyone" />
        </Section>

        <PersonSharingOverlay v-model:open="editOpen" :person="editing" :grants="editingGrants" />
    </Page>
</template>
