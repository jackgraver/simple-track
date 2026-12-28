<script setup lang="ts">
import { ChevronDown, ChevronRight, Copy, MoreVertical, Plus, Search, SquarePen, Trash2 } from "lucide-vue-next";
import { computed, ref, useId } from "vue";
import { useRouter } from "vue-router";
import { useShareAccess } from "~/composables/sharing/owners";
import { useSavedMeals } from "~/api/diet/queries";
import type { SavedMeal } from "~/api/diet/types";
import { macroLine } from "~/pages/diet/home/domain/dietDay";
import CreateMealDialog from "~/pages/diet/edit-planned/CreateMealDialog.vue";
import SavedMealPeek from "~/pages/diet/logmeal/components/SavedMealPeek.vue";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    IconButton,
    Input,
    List,
    ListRow,
    Menu,
    type MenuItem,
    Page,
    SegmentedControl,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";
import { libraryRows, type LibrarySort } from "./domain/savedMeals";
import { editSavedMealTo, useSavedMealActions } from "./useSavedMealActions";

const router = useRouter();
const { data, isPending, error, refetch } = useSavedMeals();
const showSkeleton = useDelayedFlag(isPending);
const all = computed(() => data.value ?? []);

const query = ref("");
const sort = ref<LibrarySort>("name");
const sorts: { label: string; value: LibrarySort }[] = [
    { label: "A–Z", value: "name" },
    { label: "Most planned", value: "planned" },
];
const rows = computed(() => libraryRows(all.value, query.value, sort.value));

const openId = ref<number | null>(null);
const panelId = useId();

const { busy, isSaved, duplicate, remove } = useSavedMealActions();
const menuItems: MenuItem[] = [
    { key: "edit", label: "Edit", icon: SquarePen },
    { key: "duplicate", label: "Duplicate", icon: Copy },
    { key: "delete", label: "Delete", icon: Trash2, tone: "danger" },
];
function onMenu(sm: SavedMeal, key: string) {
    if (key === "edit") void router.push(editSavedMealTo(sm));
    if (key === "duplicate") void duplicate(sm, all.value);
    if (key === "delete") void remove(sm);
}

const plannedNote = (sm: SavedMeal) => (sm.planned_count ? ` · planned ${sm.planned_count}×` : "");

const access = useShareAccess();
const canPlan = computed(() => access.can("diet.plans"));
const createOpen = ref(false);
</script>

<template>
    <Page title="Saved meals">
        <template v-if="canPlan" #actions>
            <Button variant="primary" size="sm" @click="createOpen = true">
                <template #icon-left><Plus class="size-4" /></template>
                New meal
            </Button>
        </template>
        <div class="flex flex-col gap-4">
            <div class="flex flex-col gap-2 lg:flex-row lg:items-center">
                <Input
                    v-model="query"
                    type="search"
                    class="lg:flex-1"
                    placeholder="Search saved meals"
                    aria-label="Search saved meals"
                    enterkeyhint="search"
                >
                    <template #prefix><Search class="size-4" aria-hidden="true" /></template>
                </Input>
                <SegmentedControl v-model="sort" :options="sorts" label="Sort saved meals" size="sm" />
            </div>
            <Card padding="none">
                <ErrorState v-if="error" title="Couldn't load your saved meals" :error="error" @retry="refetch()" />
                <SkeletonList v-else-if="isPending" :rows="showSkeleton ? 6 : 0" :leading="true" />
                <EmptyState
                    v-else-if="!all.length"
                    title="No saved meals yet"
                    description="Save a meal once to plan it on any day, or save one you logged from its menu on Diet."
                >
                    <template v-if="canPlan" #action><Button @click="createOpen = true">New meal</Button></template>
                </EmptyState>
                <p v-else-if="!rows.length" class="m-0 px-4 py-8 text-center text-sm text-fg-muted">
                    No saved meals match “{{ query.trim() }}”.
                </p>
                <List v-else>
                    <template v-for="r in rows" :key="r.sm.ID">
                        <ListRow
                            :pending="busy.has(r.sm.ID)"
                            :saved="isSaved(r.sm.ID)"
                            :aria-expanded="openId === r.sm.ID"
                            :aria-controls="openId === r.sm.ID ? panelId : undefined"
                            @click="openId = openId === r.sm.ID ? null : r.sm.ID"
                        >
                            <template #leading>
                                <ChevronDown v-if="openId === r.sm.ID" class="size-4" aria-hidden="true" />
                                <ChevronRight v-else class="size-4" aria-hidden="true" />
                            </template>
                            <span class="font-medium">{{ r.sm.name }}</span>
                            <template #subtitle>{{ macroLine(r.macros) }}{{ plannedNote(r.sm) }}</template>
                            <template v-if="canPlan" #end>
                                <Menu :items="menuItems" @select="(key) => onMenu(r.sm, key)">
                                    <IconButton :label="`More actions for ${r.sm.name}`" :disabled="busy.has(r.sm.ID)">
                                        <MoreVertical />
                                    </IconButton>
                                </Menu>
                            </template>
                        </ListRow>
                        <li v-if="openId === r.sm.ID" :id="panelId" class="bg-surface-2 px-4 py-3 lg:pl-11">
                            <SavedMealPeek :item="r.sm" />
                        </li>
                    </template>
                </List>
            </Card>
        </div>
        <CreateMealDialog v-model:open="createOpen" :target="null" />
    </Page>
</template>
