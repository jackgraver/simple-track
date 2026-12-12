<script setup lang="ts">
import { computed } from "vue";
import { ChevronRight } from "lucide-vue-next";
import { Badge, Button, Card } from "~/shared/ui";
import type { MachineSetting } from "~/api/workout/types";
import { formatWeightDelta, type OverloadStatus } from "../domain/liveLogging";
import type { WeightProgression } from "../domain/weightProgression";
import type { PlateCounts } from "~/shared/plates/plates";
import PlateBar from "~/shared/plates/PlateBar.vue";

// Today's weight + how to set the machine up. Open before the first set (that's when you set up),
// one line after it. The whole card opens the weight & setup sheet.
const props = defineProps<{
    expanded: boolean;
    weight: number;
    overload: OverloadStatus;
    machineSettings: MachineSetting[];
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
</script>

<template>
    <!-- The switch can't live inside the card (a button), so it's a sibling laid over the card's top-right
         corner, inset by the card's own padding on both sides. -->
    <div class="grid">
        <Card
            class="col-start-1 row-start-1"
            as="button"
            type="button"
            interactive
            :padding="expanded ? 'md' : 'sm'"
            :aria-label="`Weight ${weight} pounds. Change weight and setup`"
            @click="emit('edit')"
        >
            <span v-if="expanded" class="flex flex-col gap-4">
                <!-- No chevron here: the whole (big) card is the tap target, and the corner belongs to the
                     go-up/stay switch when it shows. -->
                <span class="flex min-w-0 flex-col gap-1">
                    <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Exercise Setup</span>
                    <span class="flex items-baseline gap-2">
                        <span class="text-display font-semibold text-fg tabular-nums">{{ weight }} lb</span>
                        <Badge v-if="badge" tone="success">{{ badge }}</Badge>
                    </span>
                </span>
                <span v-if="plates" class="flex items-center gap-3 rounded-control bg-surface-2 px-3 py-2">
                    <PlateBar v-if="plates.perSide" :plates="plates.plates" size="md" />
                    <span class="flex min-w-0 flex-col">
                        <span class="text-2xs tracking-wide text-fg-muted uppercase">Plates</span>
                        <span class="text-lg font-semibold text-fg tabular-nums">{{ plates.text }}</span>
                    </span>
                </span>
                <span class="grid grid-cols-2 gap-2 sm:grid-cols-3">
                    <span v-for="s in machineSettings" :key="s.label" class="flex flex-col rounded-control bg-surface-2 px-3 py-2">
                        <span class="text-2xs tracking-wide text-fg-muted uppercase">{{ s.label }}</span>
                        <span class="text-lg font-semibold text-fg tabular-nums">{{ s.value.trim() || "—" }}</span>
                    </span>
                    <span
                        v-if="!machineSettings.length"
                        class="col-span-2 flex flex-col gap-1 rounded-control border border-dashed border-line px-3 py-2 sm:col-span-3"
                    >
                        <span class="flex items-center gap-2 text-2xs tracking-wide text-fg-muted uppercase">
                            Machine settings <Badge tone="warn">Preview</Badge>
                        </span>
                        <span class="text-sm text-fg-subtle">Seat, pad and pulley positions will show here.</span>
                    </span>
                </span>
            </span>
            <span v-else class="flex flex-col gap-1">
                <span class="text-xs font-semibold tracking-wide text-fg-muted uppercase">Exercise Setup</span>
                <span class="flex items-center gap-3">
                    <span class="text-xl font-semibold text-fg tabular-nums">{{ weight }} lb</span>
                    <Badge v-if="badge" tone="success">{{ badge }}</Badge>
                    <PlateBar v-if="plates?.perSide" :plates="plates.plates" />
                    <!-- One line: badges that don't fit wrap to a second row, which the fixed height hides whole
                         (clipping one mid-word read as "at 4"). The sheet behind the chevron shows them all. -->
                    <span class="flex h-6 min-w-0 flex-1 flex-wrap items-center justify-end gap-x-1.5 gap-y-2 overflow-hidden">
                        <Badge v-for="s in machineSettings.slice(0, 3)" :key="s.label" variant="outline">
                            {{ s.label }} {{ s.value.trim() || "—" }}
                        </Badge>
                        <Badge v-if="plates" variant="outline">{{ plates.text }}</Badge>
                    </span>
                    <ChevronRight class="size-4 shrink-0 text-fg-subtle" aria-hidden="true" />
                </span>
            </span>
        </Card>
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
