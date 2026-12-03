<script setup lang="ts">
import { computed } from "vue";
import { Check, Moon, Plus } from "lucide-vue-next";
import type { WorkoutPlan } from "~/types/workout";
import { Badge, Button, List, ListRow, Overlay } from "~/shared/ui";
import { type DaySlot, DAY_SHORT, assignedDays, isPlanSetUp, planMeta } from "../domain/week";

// Pick what a weekday trains: any of the program's routines, or rest. The tap-friendly twin of drag-and-drop.
const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ day: DaySlot | null; plans: WorkoutPlan[]; programId: number | null }>();
const emit = defineEmits<{ toggle: [plan: WorkoutPlan]; rest: []; create: [] }>();

const current = computed(() => props.day?.plans ?? []);
const isOn = (p: WorkoutPlan) => current.value.some((c) => c.ID === p.ID);
const only = computed(() => (current.value.length === 1 ? current.value[0]! : null));

/** "Also Mon, Wed" for routines already on other days, so picking one twice is a choice, not a surprise. */
const otherDays = (p: WorkoutPlan) => {
    const days = assignedDays(p).filter((d) => d !== props.day?.dow);
    return days.length ? `also ${days.map((d) => DAY_SHORT[d]).join(", ")}` : "";
};
const subtitle = (p: WorkoutPlan) => [...planMeta(p), otherDays(p)].filter(Boolean).join(" · ");
</script>

<template>
    <Overlay v-model:open="open" :title="day?.name ?? 'Day'" description="Choose one or more routines, or make it a rest day." size="sm">
        <List v-if="day" class="-mx-4 lg:-mx-5">
            <ListRow
                v-for="p in plans"
                :key="p.ID"
                :selected="isOn(p)"
                @click="emit('toggle', p)"
            >
                {{ p.name }}
                <template #subtitle>
                    <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                        <Badge v-if="!isPlanSetUp(p)" tone="warn">Not set up</Badge>
                        <span v-if="subtitle(p)">{{ subtitle(p) }}</span>
                    </span>
                </template>
                <template v-if="isOn(p)" #trailing>
                    <Check class="size-4 text-accent" aria-hidden="true" />
                    <span class="sr-only">On this day</span>
                </template>
            </ListRow>
            <ListRow :selected="!current.length" @click="emit('rest')">
                <template #leading><Moon class="size-4" aria-hidden="true" /></template>
                Rest day
                <template v-if="!current.length" #trailing>
                    <Check class="size-4 text-accent" aria-hidden="true" />
                    <span class="sr-only">Current</span>
                </template>
            </ListRow>
            <ListRow @click="emit('create')">
                <template #leading><Plus class="size-4" aria-hidden="true" /></template>
                <span class="text-fg-muted">New routine for {{ day.name }}</span>
            </ListRow>
        </List>
        <template v-if="only && programId !== null" #footer>
            <Button :to="{ name: 'gym-program-day-detail', params: { programId: String(programId), id: String(only.ID) } }">
                Open {{ only.name }}
            </Button>
        </template>
    </Overlay>
</template>
