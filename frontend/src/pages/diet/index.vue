<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { ChevronLeft, ChevronRight, Plus, Zap } from "lucide-vue-next";
import DietDayView from "./home/components/DietDayView.vue";
import { useDietLogActions } from "./home/composables/useDietLogActions";
import { useDayOffset } from "~/composables/useDayOffset";
import { dietDayOptions, useAdjacentDayPrefetch } from "~/api/prefetchDays";
import { ymdForDayOffset } from "~/utils/dateUtil";
import { useShareAccess, useSwitcherShown } from "~/composables/sharing/owners";
import ModuleOwnerSwitcher from "~/shared/sharing/ModuleOwnerSwitcher.vue";
import { Button, IconButton, Page, type PageLink, useIsDesktop } from "~/shared/ui";

const route = useRoute();
const isDietHome = computed(() => route.name === "diet");
const isDesktop = useIsDesktop();

const dateOffset = useDayOffset();
useAdjacentDayPrefetch(dateOffset, dietDayOptions, isDietHome);

const date = computed(() => new Date(`${ymdForDayOffset(dateOffset.value)}T12:00:00`));
const longDate = computed(() =>
    date.value.toLocaleDateString(undefined, { weekday: "long", month: "long", day: "numeric" }),
);
const title = computed(() => {
    if (dateOffset.value === 0) return "Today";
    if (isDesktop.value) return longDate.value;
    return date.value.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });
});

const { logMealTo, openQuickLog } = useDietLogActions(() => dateOffset.value);

const access = useShareAccess();
const canLog = computed(() => access.can("diet"));
const switcherShown = useSwitcherShown();
const hasActions = computed(() => switcherShown.value || (isDesktop.value && canLog.value));
// Targets come from the body profile, which is never shared.
const dietNavLinks = computed<PageLink[]>(() => [
    ...(access.can("diet.plans") ? [{ name: "Plan meals", to: { name: "diet-edit-planned", query: { offset: String(dateOffset.value) } } }] : []),
    ...(access.isOwn ? [{ name: "Targets", to: { name: "diet-targets" } }] : []),
    { name: "Saved meals", to: { name: "diet-saved-meals" } },
    ...(access.isOwn ? [{ name: "My foods", to: { name: "diet-foods" } }] : []),
    { name: "Restaurants", to: { name: "diet-restaurants" } },
]);
</script>

<template>
    <Page
        v-if="isDietHome"
        :title="title"
        :links="dietNavLinks"
        :links-menu="!isDesktop"
        :pinned-links="1"
        class="lg:min-h-0 lg:flex-1 lg:pb-6"
    >
        <template #heading="{ titleClass }">
            <IconButton class="max-lg:hidden" label="Previous day" @click="dateOffset = dateOffset + 1"><ChevronLeft /></IconButton>
            <IconButton class="max-lg:hidden" label="Next day" @click="dateOffset = dateOffset - 1"><ChevronRight /></IconButton>
            <h1 :class="titleClass" class="lg:ml-1">
                {{ title }}<span v-if="dateOffset === 0" class="font-medium text-fg-muted max-lg:hidden"> · {{ longDate }}</span>
            </h1>
            <Button v-if="dateOffset !== 0" class="max-lg:hidden" variant="ghost" size="sm" @click="dateOffset = 0">Today</Button>
        </template>
        <template v-if="hasActions" #actions>
            <ModuleOwnerSwitcher />
            <template v-if="isDesktop && canLog">
                <Button variant="secondary" @click="openQuickLog">
                    <template #icon-left><Zap class="size-4" /></template>
                    Quick log
                </Button>
                <Button variant="primary" :to="logMealTo">
                    <template #icon-left><Plus class="size-4" /></template>
                    Log meal
                </Button>
            </template>
        </template>
        <DietDayView :date-offset="dateOffset" />
    </Page>
    <router-view v-else />
</template>
