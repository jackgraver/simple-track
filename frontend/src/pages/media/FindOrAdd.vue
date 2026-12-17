<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { useRouter, type RouteLocationRaw } from "vue-router";
import type { MediaItem } from "~/api/media/types";
import { useCatalogSearch, useMediaList } from "~/api/media/queries";
import { useSaveCatalogItem } from "~/api/media/mutations";
import { toast } from "~/composables/toast/useToast";
import { Combobox, type ComboboxOption } from "~/shared/ui";
import { MEDIA_STATUS_LABELS, MEDIA_TYPE_LABELS } from "./labels";

const props = defineProps<{ linkTo: (item: MediaItem) => RouteLocationRaw }>();

const router = useRouter();
const saveCatalog = useSaveCatalogItem();
const SHOWN = 5;

const term = ref("");
const ownTerm = ref("");
let timer: ReturnType<typeof setTimeout> | undefined;
watch(term, (q) => {
    clearTimeout(timer);
    timer = setTimeout(() => (ownTerm.value = q.trim()), 200);
});

const own = useMediaList(() => ({ q: ownTerm.value || undefined, sort: "updated" }));
const catalog = useCatalogSearch(term, undefined);

const ownMatches = computed(() => (ownTerm.value.length >= 2 ? (own.data.value ?? []).slice(0, SHOWN) : []));
const catalogMatches = computed(() => (catalog.data.value ?? []).filter((e) => e.saved_id === null).slice(0, SHOWN));

const options = computed<ComboboxOption[]>(() => {
    const q = term.value.trim();
    if (q.length < 2) return [];
    return [
        ...ownMatches.value.map((it) => ({ value: `own:${it.ID}`, label: it.title, note: `${MEDIA_TYPE_LABELS[it.type]} · ${MEDIA_STATUS_LABELS[it.status]}` })),
        ...catalogMatches.value.map((e) => ({
            value: `cat:${e.ID}`,
            label: [e.title, e.release_year].filter(Boolean).join(" · "),
            note: `${MEDIA_TYPE_LABELS[e.type]} · Add to Want to`,
        })),
        { value: "new", label: `Add “${q}”…`, note: "Look it up online" },
    ];
});
const loading = computed(() => term.value.trim().length >= 2 && (catalog.isSearching.value || own.isFetching.value) && options.value.length <= 1);

async function pick(option: ComboboxOption) {
    const [kind, raw] = String(option.value).split(":");
    const id = Number(raw);
    if (kind === "own") {
        const item = ownMatches.value.find((it) => it.ID === id);
        if (item) await router.push(props.linkTo(item));
    } else if (kind === "cat") {
        const entry = catalogMatches.value.find((e) => e.ID === id);
        try {
            const item = await saveCatalog.mutateAsync(id);
            toast.push(`Added ${entry?.title ?? item.title} to Want to`, "success", {
                action: { label: "Open", onClick: () => void router.push(props.linkTo(item)) },
            });
        } catch {
            // Toasted by the mutation helper.
        }
    } else {
        await router.push({ name: "media-new", query: { title: term.value.trim(), status: "planned" } });
    }
}

const root = useTemplateRef<HTMLElement>("root");
function onSlash(e: KeyboardEvent) {
    if (e.key !== "/" || e.metaKey || e.ctrlKey || e.altKey) return;
    const t = e.target as HTMLElement | null;
    if (t?.closest("input, textarea, select, [contenteditable='true']")) return;
    e.preventDefault();
    root.value?.querySelector("input")?.focus();
}
onMounted(() => document.addEventListener("keydown", onSlash));
onBeforeUnmount(() => {
    document.removeEventListener("keydown", onSlash);
    clearTimeout(timer);
});
</script>

<template>
    <div ref="root" class="w-full lg:w-96">
        <Combobox
            :options
            :filter="false"
            :loading
            :stale="catalog.isSlow.value"
            placeholder="Find in your list, or add something new…"
            aria-label="Find or add media"
            empty-text="Type two letters or more"
            @search="term = $event"
            @select="pick"
        />
    </div>
</template>
