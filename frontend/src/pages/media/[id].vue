<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useQueryClient } from "@tanstack/vue-query";
import {
    type LookupResult,
    MEDIA_STATUSES,
    MEDIA_TYPES,
    type MediaCatalogInput,
    type MediaItem,
    type MediaPersonalInput,
    type MediaStatus,
    type MediaType,
} from "~/api/media/types";
import { LENGTH_UNITS, LOOKUP_SOURCE_LABELS, LOOKUP_TYPES, MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "./labels";
import { mediaQueries, useMediaItem } from "~/api/media/queries";
import {
    useDeleteMedia,
    useQuickUpdateMedia,
    useUpdateCatalogItem,
    useUpdateMedia,
} from "~/api/media/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { useShareAccess } from "~/composables/sharing/owners";
import { useDialog } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    announce,
    Button,
    Card,
    Checkbox,
    CoverImage,
    EmptyState,
    ErrorState,
    Field,
    Input,
    List,
    ListRow,
    Page,
    SavedNote,
    SegmentedControl,
    Select,
    Skeleton,
    Spinner,
    Textarea,
    useDelayedFlag,
    useSavedFlash,
} from "~/shared/ui";

const route = useRoute();
const queryClient = useQueryClient();
const router = useRouter();
const { confirm } = useDialog();

const itemId = computed(() => Number(route.params.id));

// The list cache seeds the detail, so most visits skip the cold load.
const itemQuery = useMediaItem(() => itemId.value);
const updateMut = useUpdateMedia();
const quickMut = useQuickUpdateMedia();
const deleteMut = useDeleteMedia();
const updateCatalogMut = useUpdateCatalogItem();
const saved = useSavedFlash();
const filledFrom = ref("");

// The catalog is shared: an entry is yours to edit only if you added it (or are an admin).
const access = useShareAccess();
const canWrite = computed(() => access.can("media"));
const canEditCatalog = computed(() => canWrite.value && itemQuery.data.value?.can_edit_catalog === true);

const isLoading = computed(() => itemQuery.data.value === undefined && !itemQuery.isError.value);
const hasError = computed(() => itemQuery.isError.value && itemQuery.data.value === undefined);
const loadError = computed(() => itemQuery.error.value);
const isSaving = computed(() => updateMut.isPending.value || updateCatalogMut.isPending.value);
const isDeleting = computed(() => deleteMut.isPending.value);
const showSkeleton = useDelayedFlag(isLoading);

// v-model on <input type="number"> stores a number once edited, "" when cleared.
type NumberField = string | number;

const form = reactive({
    type: "movie" as MediaType,
    title: typeof route.query.title === "string" ? route.query.title : "",
    creator: "",
    release_year: "" as NumberField,
    genres: "",
    cover_url: "",
    synopsis: "",
    status: "planned" as MediaStatus,
    review: "",
    favorite: false,
    progress: "" as NumberField,
    length: "" as NumberField,
    started_at: "",
    finished_at: "",
    times_consumed: "0" as NumberField,
    source: "",
    external_id: "",
});

const typeOptions = MEDIA_TYPES.map((t) => ({ label: MEDIA_TYPE_LABELS[t], value: t }));
const statusOptions = MEDIA_STATUSES.map((s) => ({ label: MEDIA_STATUS_LABELS[s], value: s }));

const unit = computed(() => LENGTH_UNITS[form.type]);

// --- Online lookup: search the title box, pick a match, fill the form ---
const canLookup = computed(() => LOOKUP_TYPES.has(form.type));
const lookupResults = ref<LookupResult[] | null>(null);
const lookupError = ref("");
const isLookingUp = ref(false);
const applyingId = ref<string | null>(null);

function closeLookup() {
    lookupResults.value = null;
    lookupError.value = "";
}

async function runLookup() {
    const q = form.title.trim();
    if (!q || !canLookup.value || isLookingUp.value) return;
    isLookingUp.value = true;
    filledFrom.value = "";
    lookupError.value = "";
    try {
        lookupResults.value = await queryClient.fetchQuery(mediaQueries.lookup(form.type, q));
    } catch (error) {
        lookupResults.value = [];
        lookupError.value = getApiErrorMessage(error, "Lookup failed");
    } finally {
        isLookingUp.value = false;
    }
}

async function applyLookup(result: LookupResult) {
    if (applyingId.value) return;
    applyingId.value = result.external_id;
    try {
        const d = await queryClient.fetchQuery(mediaQueries.lookupDetails(result.source, result.external_id));
        // Overwrite descriptive fields only; status, thoughts and dates are yours. Nothing is saved until you press Save.
        Object.assign(form, {
            title: d.title || form.title,
            creator: d.creator || form.creator,
            release_year: d.release_year?.toString() ?? form.release_year,
            genres: d.genres || form.genres,
            cover_url: d.cover_url || form.cover_url,
            synopsis: d.synopsis || form.synopsis,
            length: d.length?.toString() ?? form.length,
            source: d.source,
            external_id: d.external_id,
        });
        closeLookup();
        filledFrom.value = `Filled in from ${LOOKUP_SOURCE_LABELS[d.source] ?? d.source}. Review and save.`;
        announce(filledFrom.value);
    } catch (error) {
        toast.push(getApiErrorMessage(error, "Failed to load details"), "error");
    } finally {
        applyingId.value = null;
    }
}

let savedStatus: MediaStatus = "planned";

function toForm(item: MediaItem) {
    savedStatus = item.status;
    Object.assign(form, {
        type: item.type,
        title: item.title,
        creator: item.creator,
        release_year: item.release_year?.toString() ?? "",
        genres: item.genres,
        cover_url: item.cover_url,
        synopsis: item.synopsis,
        status: item.status,
        review: item.review,
        favorite: item.favorite,
        progress: item.progress?.toString() ?? "",
        length: item.length?.toString() ?? "",
        started_at: item.started_at?.slice(0, 10) ?? "",
        finished_at: item.finished_at?.slice(0, 10) ?? "",
        times_consumed: item.times_consumed.toString(),
        source: item.source,
        external_id: item.external_id,
    });
    catalogBaseline = JSON.stringify(catalogPayload());
}

function intOrNull(v: NumberField) {
    if (typeof v === "number") return Number.isFinite(v) ? v : null;
    return v.trim() === "" ? null : Number(v);
}

function catalogPayload(): MediaCatalogInput {
    return {
        type: form.type,
        title: form.title.trim(),
        creator: form.creator,
        release_year: intOrNull(form.release_year),
        genres: form.genres,
        cover_url: form.cover_url.trim(),
        synopsis: form.synopsis,
        length: intOrNull(form.length),
        source: form.source,
        external_id: form.external_id,
    };
}

// What the catalog fields held when the form was filled from the server. Saving sends only the ones
// that changed: a rating edit must never rewrite the shared entry (and a cover the API hid would
// otherwise be blanked for everyone).
let catalogBaseline = "{}";
function changedCatalogFields(): MediaCatalogInput {
    const before = JSON.parse(catalogBaseline) as Record<string, unknown>;
    return Object.fromEntries(
        Object.entries(catalogPayload()).filter(([key, value]) => before[key] !== value),
    ) as MediaCatalogInput;
}

function personalPayload(): MediaPersonalInput {
    return {
        status: form.status,
        review: form.review,
        favorite: form.favorite,
        progress: intOrNull(form.progress),
        started_at: form.started_at || null,
        finished_at: form.finished_at || null,
        times_consumed: intOrNull(form.times_consumed) ?? 0,
    };
}

// The form is a draft: fill it once per item, so a background refetch never clobbers unsaved edits.
let filledId: number | null = null;
watch(
    () => itemQuery.data.value,
    (item) => {
        if (!item || item.ID === filledId) return;
        filledId = item.ID;
        toForm(item);
    },
    { immediate: true },
);

function load() {
    void itemQuery.refetch();
}

async function save() {
    if (!canWrite.value || !form.title.trim() || isSaving.value || saved.isSaved()) return;
    try {
        const current = itemQuery.data.value;
        const changed = changedCatalogFields();
        if (canEditCatalog.value && current && Object.keys(changed).length) {
            await updateCatalogMut.mutateAsync({ id: current.media_item_id, payload: changed });
        }
        await updateMut.mutateAsync({ id: itemId.value, payload: personalPayload() });
        if (await saved.hold("Saved")) await leave();
    } catch {
        // The mutation helper already toasted the error; the form keeps its inputs.
    }
}

/** Quick status change: the form and caches update now, the server fills in dates and we adopt them. */
async function quickStatus(status: MediaStatus) {
    const id = itemId.value;
    form.status = status;
    try {
        // Not mutate's callbacks: after two quick changes those only run for the second.
        const item = await quickMut.mutateAsync({ id, fields: { status } });
        if (id !== itemId.value) return;
        savedStatus = item.status;
        // Adopt server-filled dates (and only those) so unsaved edits elsewhere survive.
        if (form.status === item.status) {
            form.started_at = item.started_at?.slice(0, 10) ?? "";
            form.finished_at = item.finished_at?.slice(0, 10) ?? "";
            form.progress = item.progress?.toString() ?? "";
        }
    } catch {
        // Toasted by the mutation helper.
        if (id === itemId.value && form.status === status) form.status = savedStatus;
    }
}

/** Back to where the item was opened from (the dashboard or the Library), or the dashboard. */
async function leave() {
    const back: unknown = window.history.state?.back;
    if (typeof back === "string" && back.startsWith("/media")) router.back();
    else await router.push({ name: "media" });
}

async function remove() {
    const ok = await confirm({
        title: "Remove from your list?",
        tone: "danger",
        message: `"${form.title}" and your review will be removed from your list. It stays in the shared catalog.`,
        confirmText: "Remove",
    });
    if (!ok) return;
    try {
        await deleteMut.mutateAsync(itemId.value);
        toast.push("Removed", "success");
        await leave();
    } catch {
        // Toasted by the mutation helper.
    }
}
</script>

<template>
    <Page :title="form.title || 'Media'" class="max-w-4xl">

        <ErrorState v-if="hasError" :error="loadError" title="Couldn't load this item" @retry="load" />
        <div v-else-if="isLoading" class="grid grid-cols-1 gap-6 lg:grid-cols-[200px_1fr]">
            <template v-if="showSkeleton">
                <div class="aspect-[2/3] w-full max-w-50"><Skeleton shape="block" width="100%" height="100%" /></div>
                <div class="flex flex-col gap-4">
                    <Skeleton shape="block" height="2.75rem" />
                    <Skeleton shape="block" height="2.75rem" />
                    <Skeleton shape="block" height="8rem" />
                </div>
            </template>
        </div>
        <form v-else class="grid grid-cols-1 gap-6 lg:grid-cols-[200px_1fr]" @submit.prevent="save">
            <!-- Someone else's list you can only see: the fieldset turns every field off at once. -->
            <fieldset class="contents" :disabled="!canWrite">
            <aside class="flex flex-col gap-3">
                <div class="aspect-[2/3] w-full max-w-50 overflow-hidden rounded-card border border-line bg-surface-2">
                    <CoverImage :src="form.cover_url.trim()" :alt="form.title" eager>
                        <template #fallback>
                            <span class="flex h-full items-center justify-center p-3 text-center text-sm text-fg-muted">
                                {{ form.cover_url ? "Couldn't load cover" : "No cover" }}
                            </span>
                        </template>
                    </CoverImage>
                </div>
                <Input v-if="canEditCatalog" v-model="form.cover_url" type="url" inputmode="url" placeholder="Cover image URL" aria-label="Cover image URL" />
                <Checkbox v-model="form.favorite" label="Favourite" />
            </aside>

            <div class="flex min-w-0 flex-col gap-6">
                <div class="grid grid-cols-1 gap-3 lg:grid-cols-[1fr_auto_auto]">
                    <Field label="Title" required>
                        <Input v-model="form.title" required placeholder="Title" :disabled="!canEditCatalog" />
                    </Field>
                    <Field label="Type">
                        <Select v-model="form.type" :options="typeOptions" :disabled="!canEditCatalog" @update:model-value="closeLookup" />
                    </Field>
                    <div v-if="canEditCatalog" class="flex items-end">
                        <Button
                            block
                            :loading="isLookingUp"
                            :disabled="!form.title.trim() || !canLookup"
                            :title="canLookup ? 'Search online for this title and fill in the details' : `No lookup source for ${MEDIA_TYPE_LABELS[form.type]} yet`"
                            @click="runLookup"
                        >
                            Look up
                        </Button>
                    </div>
                </div>

                <SavedNote :show="!!filledFrom">{{ filledFrom }}</SavedNote>

                <Card v-if="lookupResults" padding="none">
                    <div class="flex items-center justify-between gap-2 px-3 py-2 lg:px-4">
                        <h2 class="m-0 text-sm font-medium text-fg-muted">
                            {{ lookupError ? "Lookup failed" : lookupResults.length ? "Pick a match" : "No matches found" }}
                        </h2>
                        <Button variant="ghost" size="sm" @click="closeLookup">Close</Button>
                    </div>
                    <ErrorState v-if="lookupError" compact :error="lookupError" title="Lookup failed" @retry="runLookup" />
                    <EmptyState v-else-if="!lookupResults.length" title="No matches" description="Try a different title, or fill the details in by hand." />
                    <List v-else>
                        <ListRow
                            v-for="r in lookupResults"
                            :key="r.source + r.external_id"
                            :disabled="applyingId !== null"
                            :pending="applyingId === r.external_id"
                            @click="applyLookup(r)"
                        >
                            <template #leading>
                                <span class="block aspect-[2/3] w-10 overflow-hidden rounded-control bg-surface-3">
                                    <CoverImage :src="r.cover_url" />
                                </span>
                            </template>
                            {{ r.title }}
                            <template #subtitle>{{ [r.release_year, r.creator].filter(Boolean).join(" · ") || "\u00a0" }}</template>
                            <template v-if="applyingId === r.external_id" #trailing><Spinner size="sm" label="Applying" /></template>
                        </ListRow>
                    </List>
                </Card>

                <div class="grid grid-cols-1 gap-3 lg:grid-cols-[1fr_7rem_1fr]">
                    <Field label="Creator"><Input v-model="form.creator" placeholder="Director, author…" :disabled="!canEditCatalog" /></Field>
                    <Field label="Year"><Input v-model="form.release_year" type="number" inputmode="numeric" placeholder="Year" :disabled="!canEditCatalog" /></Field>
                    <Field label="Genres"><Input v-model="form.genres" placeholder="Comma separated" :disabled="!canEditCatalog" /></Field>
                </div>

                <Field label="Status">
                    <!-- Six options don't fit a segmented control at phone width: native picker below lg. -->
                    <div class="lg:hidden">
                        <Select :model-value="form.status" :options="statusOptions" @update:model-value="(v) => quickStatus(v as MediaStatus)" />
                    </div>
                    <div class="hidden lg:block">
                        <SegmentedControl :model-value="form.status" :options="statusOptions" label="Status" @update:model-value="quickStatus" />
                    </div>
                </Field>


                <Field label="Thoughts">
                    <Textarea v-model="form.review" :rows="5" placeholder="What did you think?" />
                </Field>

                <div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
                    <Field :label="`Progress (${unit})`">
                        <div class="flex items-center gap-2">
                            <div class="min-w-0 flex-1"><Input v-model="form.progress" type="number" inputmode="numeric" aria-label="Progress" /></div>
                            <span class="text-fg-muted">/</span>
                            <div class="min-w-0 flex-1"><Input v-model="form.length" type="number" inputmode="numeric" placeholder="total" aria-label="Total" :disabled="!canEditCatalog" /></div>
                        </div>
                    </Field>
                    <Field label="Times finished"><Input v-model="form.times_consumed" type="number" inputmode="numeric" /></Field>
                    <Field label="Started"><Input v-model="form.started_at" type="date" /></Field>
                    <Field label="Finished"><Input v-model="form.finished_at" type="date" /></Field>
                </div>

                <p v-if="canWrite && !canEditCatalog" class="m-0 text-sm text-fg-muted">
                    Title, details and cover are shared with everyone, and only the person who added this entry (or an admin) can change them.
                </p>

                <Field label="Synopsis">
                    <Textarea v-model="form.synopsis" :rows="3" placeholder="What's it about?" :disabled="!canEditCatalog" />
                </Field>

                <div v-if="canWrite" class="flex flex-col-reverse gap-2 lg:flex-row lg:justify-between">
                    <Button variant="danger" :loading="isDeleting" @click="remove">Remove from my list</Button>
                    <div class="flex flex-col gap-2 lg:flex-row">
                        <Button @click="leave">Back</Button>
                        <Button type="submit" variant="primary" :loading="isSaving" :done="saved.isSaved()" done-label="Saved" :disabled="!form.title.trim()">
                            Save
                        </Button>
                    </div>
                </div>
            </div>
            </fieldset>
        </form>
    </Page>
</template>
