<script setup lang="ts">
import { ChevronRight, UsersRound } from "lucide-vue-next";
import { computed, ref } from "vue";
import type { SharingNode } from "~/api/sharing/parts.gen";
import { useGrants, usePeople } from "~/api/sharing/queries";
import type { Access, IncomingGrant, Person } from "~/api/sharing/types";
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
import { describe, isModule, labelOf, moduleOf, partsOf } from "./grants";

const people = usePeople();
const grants = useGrants();
const loading = computed(() => people.isPending.value || grants.isPending.value);
const showSkeleton = useDelayedFlag(loading);
const loadError = computed(() => people.error.value ?? grants.error.value);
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
const givenSummary = (p: Person) => describe(givenTo(p)).join(" · ") || "Nothing shared";

const editingId = ref<number | null>(null);
const editOpen = ref(false);
const editing = computed(() => everyone.value.find((p) => p.id === editingId.value) ?? null);
const editingGrants = computed(() => (editing.value ? givenTo(editing.value) : noGrants));

function edit(p: Person) {
    editingId.value = p.id;
    editOpen.value = true;
}

interface IncomingLine {
    node: SharingNode;
    text: string;
    paused?: string;
}

/** What each person shares with me, one line per module with its narrowed parts. */
const received = computed(() => {
    const byOwner = new Map<number, IncomingGrant[]>();
    for (const g of grants.data.value?.incoming ?? []) {
        byOwner.set(g.owner_id, [...(byOwner.get(g.owner_id) ?? []), g]);
    }
    return everyone.value
        .filter((p) => byOwner.has(p.id))
        .map((owner) => {
            const mine = byOwner.get(owner.id)!;
            const lines: IncomingLine[] = mine
                .filter((g) => isModule(g.node))
                .map((g) => {
                    const narrowed = partsOf(g.node)
                        .filter((part) => mine.some((x) => x.node === part.node))
                        .map((part) => `${labelOf(part.node)}: ${mine.find((x) => x.node === part.node)!.access}`);
                    const text = `${labelOf(g.node)}: ${g.access}` + (narrowed.length ? ` (${narrowed.join(", ")})` : "");
                    return { node: g.node, text, paused: g.active ? undefined : pausedReason(g, owner) };
                });
            return { owner, lines };
        });
});

function pausedReason(g: IncomingGrant, owner: Person): string {
    const m = moduleOf(g.node);
    return hasFeature(m.feature) ? `${m.label} is off for ${owner.username}` : `${m.label} is off for you`;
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
                            <ul class="m-0 flex list-none flex-col gap-1 pr-2 pb-1 pl-11 text-sm text-fg-muted">
                                <li v-for="l in r.lines" :key="l.node" class="flex flex-wrap items-center gap-x-2">
                                    <span :class="l.paused ? '' : 'text-fg'">{{ l.text }}</span>
                                    <template v-if="l.paused">
                                        <Badge>Paused</Badge>
                                        <span class="text-xs">{{ l.paused }}</span>
                                    </template>
                                </li>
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
