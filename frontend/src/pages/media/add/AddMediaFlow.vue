<script setup lang="ts">
import { Search, X } from "lucide-vue-next";
import { computed, onBeforeUnmount, ref, watch } from "vue";
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { MEDIA_STATUSES, MEDIA_TYPES, type MediaInput, type MediaItem, type MediaPersonalInput, type MediaStatus, type MediaType } from "~/api/media/types";
import { mediaQueries, useCatalogSearch, useLookupSearch, useMediaStats } from "~/api/media/queries";
import { useCreateMedia, useSaveCatalogItem, useUpdateMedia } from "~/api/media/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { SLOW_RESULTS_CLASS } from "~/composables/useServerSearch";
import { ymdForDayOffset } from "~/utils/dateUtil";
import { Button, Card, CoverImage, EmptyState, Field, Input, List, ListRow, Reveal, useIsDesktop } from "~/shared/ui";
import { LOOKUP_TYPES, LENGTH_UNITS, MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "../labels";
import StarRating from "../StarRating.vue";
import {
    type AddDraft,
    addLabel,
    type Candidate,
    type CandidateGroup,
    candidateView,
    clearDraft,
    type DraftStep,
    failedLabel,
    GROUP_PREVIEW,
    groupCandidates,
    groupLabel,
    lengthLabel,
    loadDraft,
    saveDraft,
    sourceLabel,
    subtitle,
    typeOrder,
} from "./addFlow";

const props = defineProps<{ status?: MediaStatus; type?: MediaType; q?: string }>();
const emit = defineEmits<{ added: [item: MediaItem] }>();

const queryClient = useQueryClient();
const isDesktop = useIsDesktop();

const HOLD_MS = 650;
// A search handed in (from the find box) is a fresh start, not a reopen.
const draft = props.q ? null : loadDraft(sessionStorage);
const stats = useMediaStats();
const order = computed(() => typeOrder(stats.data.value?.by_type));

// The filter narrows the search to one type; "all" groups the results by type instead.
const filter = ref<MediaType | "all">(props.type ?? draft?.filter ?? "all");
const type = ref<MediaType>(props.type ?? draft?.type ?? order.value[0]);
watch(filter, (f) => f !== "all" && (type.value = f));

const q = ref(props.q ?? draft?.q ?? "");
const canLookup = computed(() => filter.value === "all" || LOOKUP_TYPES.has(filter.value));
const catalog = useCatalogSearch(q, () => (filter.value === "all" ? undefined : filter.value));
const online = useLookupSearch(q, filter, canLookup);
const groups = computed(() => groupCandidates(catalog.data.value, online.data.value?.results, order.value));
const expanded = ref(new Set<string>());
watch([q, filter], () => (expanded.value = new Set()));
const shown = (g: CandidateGroup) =>
    filter.value !== "all" || expanded.value.has(g.id) ? g.items : g.items.slice(0, GROUP_PREVIEW);
function expand(id: string) {
    expanded.value = new Set([...expanded.value, id]);
}
const failedSources = computed(() => failedLabel(online.data.value?.failed ?? []));
const searched = computed(() => catalog.q.value.length >= 2);
const searching = computed(() => catalog.isSearching.value || (canLookup.value && online.isSearching.value));
const slow = computed(() => catalog.isSlow.value || online.isSlow.value);

const step = ref<DraftStep>(draft?.step ?? { kind: "search" });
const status = ref<MediaStatus>(props.status ?? draft?.status ?? "planned");
const rating = ref<number | null>(draft?.rating ?? null);
const progress = ref<string | number>(draft?.progress ?? "");
const finishedAt = ref(draft?.finishedAt ?? ymdForDayOffset(0));
const manual = ref(draft?.manual ?? { title: "", creator: "", year: "" as string | number });

const done = ref(false);
const current = (): AddDraft => ({
    filter: filter.value,
    type: type.value,
    q: q.value,
    step: step.value,
    status: status.value,
    rating: rating.value,
    progress: progress.value,
    finishedAt: finishedAt.value,
    manual: manual.value,
});
watch([filter, type, q, step, status, rating, progress, finishedAt, manual], () => !done.value && saveDraft(sessionStorage, current()), { deep: true });

const picked = computed(() => (step.value.kind === "picked" ? step.value.candidate : null));
const pickedOnline = computed(() => (picked.value?.kind === "online" ? picked.value.result : null));
const details = useQuery(
    computed(() => ({
        ...mediaQueries.lookupDetails(pickedOnline.value?.source ?? "", pickedOnline.value?.external_id ?? ""),
        enabled: pickedOnline.value !== null,
    })),
);
const pickedView = computed(() => {
    if (!picked.value) return null;
    const base = candidateView(picked.value);
    const d = pickedOnline.value ? details.data.value : undefined;
    return d ? { ...base, length: d.length ?? base.length, genres: d.genres || base.genres, cover: d.cover_url || base.cover } : base;
});
const pickedFrom = computed(() => {
    const c = picked.value;
    if (!c) return "";
    if (c.kind === "online") return `Found on ${sourceLabel(c.result.source)}`;
    return c.kind === "catalog" ? "From the shared catalog" : "";
});

function pick(candidate: Candidate) {
    step.value = { kind: "picked", candidate };
}

function backToSearch() {
    step.value = { kind: "search" };
}

function addByHand() {
    manual.value = { title: q.value.trim(), creator: "", year: "" };
    step.value = { kind: "manual" };
}

function forget() {
    clearDraft(sessionStorage);
}

const intOrNull = (v: string | number) => (v === "" || v === null ? null : Number(v));

function personal(): MediaPersonalInput {
    return {
        status: status.value,
        rating: status.value === "completed" ? rating.value : null,
        progress: status.value === "in_progress" ? intOrNull(progress.value) : null,
        finished_at: status.value === "completed" && finishedAt.value ? finishedAt.value : undefined,
    };
}

const createMut = useCreateMedia();
const saveCatalogMut = useSaveCatalogItem();
const updateMut = useUpdateMedia();
const saving = ref(false);
let hold: ReturnType<typeof setTimeout> | undefined;
onBeforeUnmount(() => clearTimeout(hold));

async function add() {
    if (saving.value || done.value) return;
    saving.value = true;
    try {
        const item = await save();
        if (!item) return;
        done.value = true;
        clearDraft(sessionStorage);
        hold = setTimeout(() => emit("added", item), HOLD_MS);
    } catch {
        // The mutation helpers toast their own errors; the form keeps what you entered.
    } finally {
        saving.value = false;
    }
}

async function save() {
    const c = picked.value;
    if (step.value.kind === "manual") {
        const title = manual.value.title.trim();
        if (!title) return null;
        return createMut.mutateAsync({ type: type.value, title, creator: manual.value.creator.trim(), release_year: intOrNull(manual.value.year), ...personal() });
    }
    if (!c || c.kind === "saved") return null;
    if (c.kind === "catalog") {
        const item = await saveCatalogMut.mutateAsync(c.entry.ID);
        return status.value === "planned" ? item : updateMut.mutateAsync({ id: item.ID, payload: personal() });
    }
    let d;
    try {
        d = await queryClient.fetchQuery(mediaQueries.lookupDetails(c.result.source, c.result.external_id));
    } catch {
        d = c.result;
    }
    const input: MediaInput = {
        type: c.type,
        title: d.title,
        creator: d.creator,
        release_year: d.release_year,
        genres: d.genres,
        cover_url: d.cover_url,
        synopsis: d.synopsis,
        length: d.length,
        source: d.source,
        external_id: d.external_id,
        ...personal(),
    };
    return createMut.mutateAsync(input);
}

const typeOptions = MEDIA_TYPES.map((t) => ({ value: t, label: MEDIA_TYPE_LABELS[t] }));
const filterOptions = [{ value: "all" as const, label: "All" }, ...typeOptions];
const statusOptions = MEDIA_STATUSES.map((s) => ({ value: s, label: MEDIA_STATUS_LABELS[s] }));
const activeType = computed(() => picked.value?.type ?? type.value);
const unit = computed(() => LENGTH_UNITS[activeType.value]);
const placeholder = computed(() => (filter.value === "all" ? "Search movies, shows, books…" : `Search ${groupLabel(filter.value).toLowerCase()}`));
const lookupError = computed(() => (online.isError.value ? getApiErrorMessage(online.error.value, "Online search failed") : ""));
const chip =
    "flex min-h-touch shrink-0 cursor-pointer items-center rounded-control border border-line bg-surface-2 px-3 text-sm text-fg-muted transition-colors duration-100 hover:bg-surface-3 has-checked:border-accent has-checked:bg-accent-soft has-checked:font-medium has-checked:text-fg has-focus-visible:ring-2 has-focus-visible:ring-accent lg:min-h-row";
</script>

<template>
    <Reveal swap>
        <div v-if="step.kind === 'search'" key="search" class="flex flex-col gap-4">
            <fieldset class="m-0 -mx-4 flex gap-2 overflow-x-auto border-0 px-4 pb-1 lg:mx-0 lg:flex-wrap lg:px-0">
                <legend class="sr-only">Search in</legend>
                <label v-for="t in filterOptions" :key="t.value" :class="chip">
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled chip label (radio-card pattern, PRIMITIVES.md) -->
                    <input v-model="filter" type="radio" name="media-filter" :value="t.value" class="sr-only" />
                    {{ t.label }}
                </label>
            </fieldset>

            <Input
                v-model="q"
                type="search"
                inputmode="search"
                enterkeyhint="search"
                autocomplete="off"
                :placeholder="placeholder"
                aria-label="Search by title"
                :data-autofocus="isDesktop || undefined"
            >
                <template #prefix><Search class="size-4" aria-hidden="true" /></template>
            </Input>

            <p v-if="!searched" class="m-0 text-sm text-fg-muted">
                Searches your list, the shared catalog{{ canLookup ? " and online" : "" }}.
                <template v-if="!canLookup && filter !== 'all'"> There's no online source for {{ groupLabel(filter).toLowerCase() }} yet.</template>
            </p>

            <div v-else class="flex flex-col gap-4 transition-opacity duration-150" :class="slow ? SLOW_RESULTS_CLASS : ''">
                <section v-for="g in groups" :key="g.id" class="flex flex-col gap-1.5">
                    <h2 class="m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase">{{ g.label }}</h2>
                    <Card padding="none">
                        <List>
                            <ListRow v-for="c in shown(g)" :key="c.key" @click="pick(c)">
                                <template #leading>
                                    <span class="block aspect-[2/3] w-10 overflow-hidden rounded-control bg-surface-3">
                                        <CoverImage :src="candidateView(c).cover" />
                                    </span>
                                </template>
                                {{ candidateView(c).title }}
                                <template #subtitle>{{ subtitle(candidateView(c)) || "\u00a0" }}</template>
                                <template v-if="c.kind === 'saved'" #trailing>
                                    <span class="text-sm text-fg-muted">{{ MEDIA_TYPE_LABELS[c.type] }}</span>
                                </template>
                            </ListRow>
                        </List>
                    </Card>
                    <Button v-if="shown(g).length < g.items.length" size="sm" variant="ghost" class="self-start" @click="expand(g.id)">
                        Show all {{ g.items.length }}
                    </Button>
                </section>

                <p v-if="failedSources" class="m-0 flex items-center justify-between gap-2 text-sm text-fg-muted">
                    Couldn't search online for {{ failedSources }}.
                    <Button size="sm" variant="ghost" @click="online.refetch()">Retry</Button>
                </p>

                <p v-if="lookupError" class="m-0 flex items-center justify-between gap-2 text-sm text-fg-muted">
                    Online search failed: {{ lookupError }}
                    <Button size="sm" variant="ghost" @click="online.refetch()">Retry</Button>
                </p>

                <EmptyState
                    v-if="!groups.length && !searching"
                    :title="`No matches for “${q.trim()}”`"
                    description="Try another spelling, or add it by hand."
                />
            </div>

            <Button variant="ghost" block @click="addByHand">Can't find it? Add by hand</Button>
        </div>

        <div v-else :key="step.kind" class="flex flex-col gap-4">
            <div v-if="pickedView" class="flex gap-4">
                <span class="block aspect-[2/3] w-18 shrink-0 overflow-hidden rounded-control bg-surface-3 lg:w-24">
                    <CoverImage :src="pickedView.cover" :alt="pickedView.title" eager />
                </span>
                <div class="flex min-w-0 flex-1 flex-col gap-1">
                    <h2 class="m-0 text-lg font-semibold text-fg">{{ pickedView.title }}</h2>
                    <p class="m-0 text-sm text-fg-muted">{{ [MEDIA_TYPE_LABELS[activeType], subtitle(pickedView)].filter(Boolean).join(" · ") }}</p>
                    <p v-if="pickedView.length || pickedView.genres" class="m-0 text-sm text-fg-muted">
                        {{ [lengthLabel(activeType, pickedView.length), pickedView.genres].filter(Boolean).join(" · ") }}
                    </p>
                    <p v-if="pickedFrom" class="m-0 mt-1 text-xs text-fg-subtle">{{ pickedFrom }}</p>
                </div>
                <Button size="sm" variant="ghost" aria-label="Change" class="self-start" @click="backToSearch">
                    Change <X class="size-4" aria-hidden="true" />
                </Button>
            </div>

            <template v-else>
                <div class="flex items-center justify-between gap-2">
                    <h2 class="m-0 text-base font-semibold text-fg">Add by hand</h2>
                    <Button size="sm" variant="ghost" @click="backToSearch">Back to search</Button>
                </div>
                <Field label="Title" required><Input v-model="manual.title" required /></Field>
                <fieldset class="m-0 flex flex-wrap gap-2 border-0 p-0">
                    <legend class="mb-1.5 text-sm text-fg-muted">Type</legend>
                    <label v-for="t in typeOptions" :key="t.value" :class="chip">
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled chip label (radio-card pattern, PRIMITIVES.md) -->
                        <input v-model="type" type="radio" name="manual-type" :value="t.value" class="sr-only" />
                        {{ t.label }}
                    </label>
                </fieldset>
                <div class="grid grid-cols-[minmax(0,1fr)_6rem] gap-3">
                    <Field label="Creator"><Input v-model="manual.creator" placeholder="Director, author…" /></Field>
                    <Field label="Year"><Input v-model="manual.year" type="number" inputmode="numeric" /></Field>
                </div>
                <p class="m-0 text-xs text-fg-subtle">Cover, genres and synopsis can be added on its page.</p>
            </template>

            <div v-if="picked?.kind === 'saved'" class="flex flex-col gap-3 border-t border-line pt-4">
                <p class="m-0 text-sm text-fg-muted">Already on your list.</p>
                <Button variant="primary" block :to="{ name: 'media-detail', params: { id: picked.entry.saved_id } }" @click="forget">
                    Open it
                </Button>
            </div>

            <form v-else class="flex flex-col gap-4 border-t border-line pt-4" @submit.prevent="add">
                <fieldset class="m-0 flex flex-wrap gap-2 border-0 p-0">
                    <legend class="sr-only">Status</legend>
                    <label v-for="s in statusOptions" :key="s.value" :class="chip">
                        <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio behind a styled chip label (radio-card pattern, PRIMITIVES.md) -->
                        <input v-model="status" type="radio" name="media-status" :value="s.value" class="sr-only" />
                        {{ s.label }}
                    </label>
                </fieldset>

                <Reveal>
                    <Field v-if="status === 'in_progress'" :label="`Progress (${unit})`">
                        <div class="flex items-center gap-2">
                            <div class="w-28"><Input v-model="progress" type="number" inputmode="numeric" aria-label="Progress" /></div>
                            <span v-if="pickedView?.length" class="text-sm text-fg-muted">of {{ pickedView.length }}</span>
                        </div>
                    </Field>
                </Reveal>
                <Reveal>
                    <div v-if="status === 'completed'" class="flex flex-col gap-4">
                        <Field label="Your rating">
                            <div class="flex items-center gap-3">
                                <StarRating v-model="rating" />
                                <span class="text-sm text-fg-muted">{{ rating != null ? rating.toFixed(1) : "Unrated" }}</span>
                            </div>
                        </Field>
                        <Field label="Finished"><Input v-model="finishedAt" type="date" /></Field>
                    </div>
                </Reveal>

                <Button
                    type="submit"
                    variant="primary"
                    :block="!isDesktop"
                    class="lg:self-end"
                    :loading="saving"
                    :done="done"
                    :disabled="step.kind === 'manual' && !manual.title.trim()"
                >
                    {{ done ? "Added" : addLabel(status) }}
                </Button>
            </form>
        </div>
    </Reveal>
</template>
