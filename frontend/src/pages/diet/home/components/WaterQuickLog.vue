<script setup lang="ts">
import { computed } from "vue";
import { useShareAccess } from "~/composables/sharing/owners";
import { useRouter } from "vue-router";
import { Check, List as ListIcon, Pencil, Plus } from "lucide-vue-next";
import { newClientId } from "~/api/ids";
import { useDrinkSizePresets } from "~/api/tracking/queries";
import { useSaveWater } from "~/api/tracking/mutations";
import type { DrinkSizePreset } from "~/api/tracking/types";
import { dialogManager } from "~/composables/dialog/useDialog";
import { useWaterPrefs } from "~/composables/water/useWaterPrefs";
import { Button, IconButton, SavedNote, Skeleton, useDelayedFlag, useSavedFlash } from "~/shared/ui";
import LogWaterDialog from "../../components/dialog/LogWaterDialog.vue";
import WaterLogsDialog from "../../components/dialog/WaterLogsDialog.vue";
import type { Ymd } from "~/utils/day";

/** compact: two presets and icon buttons for Other and the entries (the desktop water tile). */
const props = defineProps<{ date: Ymd; dayLabel: string; compact?: boolean }>();

const router = useRouter();
const { formatVolumeFromOz, isPending: unitPending } = useWaterPrefs();
const vol = (oz: number) => {
    const v = formatVolumeFromOz(oz);
    return `${v.value} ${v.unit}`;
};
const { data: presets, isPending: presetsPending, isError } = useDrinkSizePresets();
const isPending = computed(() => presetsPending.value || unitPending.value);
const showSkeleton = useDelayedFlag(isPending);
const save = useSaveWater();

const saved = useSavedFlash();
const CUSTOM = "custom";

/** Optimistic: the entry is in the cache before the request returns; a failure rolls back with a Retry toast. */
function logPreset(p: DrinkSizePreset) {
    save.mutate({ client_id: newClientId(), date: props.date, amountOz: p.amount_oz, presetId: p.ID, preset: p });
    saved.flash(`Logged ${vol(p.amount_oz)} of water`, p.ID);
}

async function openCustom() {
    const logged = await dialogManager.custom<boolean>({
        title: "Log water",
        component: LogWaterDialog,
        componentProps: { date: props.date },
    });
    if (logged) saved.flash("Water logged", CUSTOM);
}

function openEntries() {
    void dialogManager.custom<void>({
        title: "Water log",
        component: WaterLogsDialog,
        componentProps: { date: props.date, dayLabel: props.dayLabel },
    });
}
const access = useShareAccess();
const canLog = computed(() => access.can("diet"));
const canPlan = computed(() => access.can("diet.plans"));
const otherLabel = computed(() => ((presets.value ?? []).length ? "Other amount" : "Log water"));
</script>

<template>
    <div v-if="compact" class="flex flex-wrap items-center gap-1">
        <template v-if="canLog">
            <template v-if="isPending">
                <Skeleton v-for="n in showSkeleton ? 2 : 0" :key="n" shape="block" width="3rem" height="2rem" />
            </template>
            <template v-else-if="!isError && (presets ?? []).length">
                <Button
                    v-for="p in (presets ?? []).slice(0, 2)"
                    :key="p.ID"
                    variant="secondary"
                    size="sm"
                    :aria-label="`Log ${p.name}, ${vol(p.amount_oz)} of water`"
                    @click="logPreset(p)"
                >
                    <span class="inline-flex items-center">
                        <Check v-if="saved.isSaved(p.ID)" class="size-3 text-success" aria-hidden="true" />
                        <template v-else>+</template>{{ formatVolumeFromOz(p.amount_oz).value }}
                    </span>
                </Button>
            </template>
            <Button v-else-if="!isError && canPlan" variant="ghost" size="sm" @click="router.push({ name: 'diet-water-presets' })">
                Add drink sizes
            </Button>
            <IconButton size="sm" :label="otherLabel" @click="openCustom"><Pencil /></IconButton>
        </template>
        <SavedNote :show="saved.isSaved(CUSTOM)">Logged</SavedNote>
        <IconButton size="sm" :label="`Water entries for ${dayLabel}`" @click="openEntries"><ListIcon /></IconButton>
    </div>
    <div v-else class="flex flex-wrap items-center gap-2">
        <template v-if="canLog">
            <template v-if="isPending">
                <Skeleton v-for="n in showSkeleton ? 3 : 0" :key="n" shape="block" width="5rem" height="2.75rem" />
            </template>
            <template v-else-if="!isError && (presets ?? []).length">
                <Button
                    v-for="p in presets"
                    :key="p.ID"
                    variant="secondary"
                    size="sm"
                    :aria-label="`Log ${p.name}, ${vol(p.amount_oz)} of water`"
                    @click="logPreset(p)"
                >
                    <template #icon-left>
                        <Check v-if="saved.isSaved(p.ID)" class="size-4 text-success" aria-hidden="true" />
                        <Plus v-else class="size-4" />
                    </template>
                    {{ vol(p.amount_oz) }}
                </Button>
                <Button variant="ghost" size="sm" @click="openCustom">Other</Button>
            </template>
            <template v-else>
                <Button variant="secondary" size="sm" @click="openCustom">
                    <template #icon-left><Plus class="size-4" /></template>
                    Log water
                </Button>
                <Button v-if="!isError && canPlan" variant="ghost" size="sm" @click="router.push({ name: 'diet-water-presets' })">
                    Add drink sizes
                </Button>
            </template>
        </template>
        <SavedNote :show="saved.isSaved(CUSTOM)">Logged</SavedNote>
        <IconButton class="ml-auto" size="sm" :label="`Water entries for ${dayLabel}`" @click="openEntries">
            <ListIcon />
        </IconButton>
    </div>
</template>
