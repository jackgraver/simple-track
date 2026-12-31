<script setup lang="ts">
import { computed, ref } from "vue";
import { ChevronDown } from "lucide-vue-next";
import { Badge, Button, Card, Collapse, IconButton } from "~/shared/ui";
import type { MachineSetting } from "~/api/workout/types";
import { formatWeightDelta, type OverloadStatus } from "../domain/liveLogging";
import type { WeightProgression } from "../domain/weightProgression";
import type { PlateCounts } from "~/shared/plates/plates";
import PlateBar from "~/shared/plates/PlateBar.vue";
import MachineSettingsList from "../../../machineSettings/MachineSettingsList.vue";

// Today's weight + how to set the machine up. Open before the first set (that's when you set up), then
// just the weight and plates, with a chevron for the rest. The whole card opens the weight sheet.
const props = defineProps<{
    /** Before the first set: everything shows, with nothing to fold. */
    expanded: boolean;
    weight: number;
    overload: OverloadStatus;
    machineSettings: MachineSetting[];
    cues: string;
    /** Plate-loaded lifts only, null otherwise. */
    plates: { plates: PlateCounts; perSide: boolean; text: string } | null;
    /** Earned increase still open to change (before the first set); null hides the choice. */
    progression: WeightProgression | null;
}>();

const emit = defineEmits<{ (e: "edit"): void; (e: "choose", choice: "up" | "stay"): void }>();

// Going up is the default (don't miss progressive overload); the button flips to the other weight and
// stays put, so it can be flipped back until the first set is logged.
const showChoice = computed(() => props.expanded && props.progression != null);
const choice = computed(() => (props.weight === props.progression?.nextWeight ? "up" : "stay"));
const step = computed(() => {
    const p = props.progression;
    return p ? p.nextWeight - p.previousWeight : 0;
});
const toggleChoice = () => emit("choose", choice.value === "up" ? "stay" : "up");

// Only an earned increase gets a badge: a raise you made yourself is already in the number.
const badge = computed(() => {
    const o = props.overload;
    if (o.kind !== "up" || !o.earned || showChoice.value) return null;
    return `↑ ${formatWeightDelta(o.delta)}`;
});

const opened = ref(false);
const full = computed(() => props.expanded || opened.value);
</script>

<template>
    <!-- The switch and chevron can't live inside the card (a button), so they're siblings laid over
         the card's top-right corner. -->
    <div class="grid grid-cols-1">
        <Card
            class="col-start-1 row-start-1"
            as="button"
            type="button"
            interactive
            :aria-label="`Weight ${weight} pounds. Change weight and setup`"
            @click="emit('edit')"
        >
            <span class="flex flex-col gap-1">
                <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Exercise Setup</span>
                <span class="flex items-center gap-3" :class="expanded ? '' : 'pr-9'">
                    <span
                        class="shrink-0 font-semibold text-fg tabular-nums transition-[font-size,line-height] duration-250 ease-out motion-reduce:transition-none"
                        :class="full ? 'text-display' : 'text-xl'"
                    >
                        {{ weight }} lb
                    </span>
                    <Badge v-if="badge" tone="success">{{ badge }}</Badge>
                    <template v-if="plates && !full">
                        <PlateBar v-if="plates.perSide" :plates="plates.plates" />
                        <span class="min-w-0 flex-1 truncate text-sm text-fg-muted">{{ plates.text }}</span>
                    </template>
                </span>
            </span>
            <Collapse :open="full">
                <span class="flex flex-col gap-4 pt-4">
                    <span v-if="plates" class="flex items-center gap-3 rounded-control bg-surface-2 px-3 py-2">
                        <PlateBar v-if="plates.perSide" :plates="plates.plates" size="md" />
                        <span class="flex min-w-0 flex-col">
                            <span class="text-2xs tracking-wide text-fg-muted uppercase">Plates</span>
                            <span class="text-lg font-semibold text-fg tabular-nums">{{ plates.text }}</span>
                        </span>
                    </span>
                    <MachineSettingsList v-if="machineSettings.length" :settings="machineSettings" />
                    <span v-else class="text-sm text-fg-subtle">Add machine settings</span>
                    <span v-if="cues" class="text-sm break-words whitespace-pre-line text-fg-muted">{{ cues }}</span>
                </span>
            </Collapse>
        </Card>
        <!-- The top padding centres it on the folded card, and it stays there when the card opens. -->
        <div v-if="!expanded" class="pointer-events-none col-start-1 row-start-1 flex items-start justify-end p-2 pt-4.5 lg:pt-6">
            <IconButton
                :label="opened ? 'Hide setup' : 'Show setup'"
                :aria-expanded="opened"
                class="pointer-events-auto"
                @click="opened = !opened"
            >
                <ChevronDown
                    class="transition-transform duration-250 ease-out motion-reduce:transition-none"
                    :class="opened ? 'rotate-180' : ''"
                />
            </IconButton>
        </div>
        <div
            v-if="showChoice"
            class="pointer-events-none col-start-1 row-start-1 flex items-start justify-end border border-transparent p-4 lg:p-5"
        >
            <!-- Transparent padding is a grace area: a tap there hits this wrapper (not the card) and counts as a tap on the button. -->
            <span class="pointer-events-auto -m-3 flex p-3" @click.self="toggleChoice">
                <Button variant="secondary" size="sm" class="tabular-nums" @click="toggleChoice">
                    <span v-if="choice === 'up'"><span class="mr-1.5">Undo</span><span class="relative -top-0.5 text-success">+</span>{{ step }}</span>
                    <span v-else><span class="mr-1.5">Redo</span><span class="relative -top-0.5 text-success">+</span>{{ step }}</span>
                </Button>
            </span>
        </div>
    </div>
</template>
