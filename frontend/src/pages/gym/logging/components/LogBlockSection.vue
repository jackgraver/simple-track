<script setup lang="ts">
import { computed, ref, type Component } from "vue";
import { ChevronDown, ChevronUp, CircleCheck, SkipForward } from "lucide-vue-next";
import type { BlockType, Exercise, LogBlock } from "~/api/workout/types";
import { Button, List, ListRow } from "~/shared/ui";
import CardioLogBody from "~/pages/gym/blocks/cardio/LogBody.vue";
import { BLOCK_KINDS } from "~/pages/gym/blocks/kinds";
import LiftsLogBody from "~/pages/gym/blocks/lifts/LogBody.vue";
import type { LogBodyAction } from "~/pages/gym/blocks/logBody";
import MobilityLogBody from "~/pages/gym/blocks/mobility/LogBody.vue";
import { blockDetail, blockDone, blockName, blockSkipped, blockStarted, blockWorkDone } from "../domain/blocks";

const LOG_BODIES: Record<BlockType, Component> = {
    mobility: MobilityLogBody,
    lifts: LiftsLogBody,
    cardio: CardioLogBody,
};

const props = defineProps<{
    block: LogBlock;
    open: boolean;
    current: boolean;
    routine?: string;
    single?: boolean;
}>();

const emit = defineEmits<{
    (e: "toggle"): void;
    (e: "open-exercise", exerciseId: number): void;
    (e: "open-cardio"): void;
    (e: "add-exercise", exerciseId: number, exercise?: Exercise): void;
    (e: "remove-exercise", exerciseId: number): void;
    (e: "set-done", done: boolean): void;
    (e: "set-skipped", skipped: boolean): void;
    (e: "set-exercise-skipped", exerciseId: number, skipped: boolean): void;
    (e: "set-mobility", checked: string[]): void;
    (e: "set-mobility-items", items: string[]): void;
}>();

const done = computed(() => blockDone(props.block));
const skipped = computed(() => blockSkipped(props.block));
const name = computed(() => blockName(props.block));
const subtitle = computed(() => {
    const type = BLOCK_KINDS[props.block.type].label;
    return [props.routine, name.value === type ? null : type, blockDetail(props.block)].filter(Boolean).join(" · ");
});
const statusText = computed(() => (done.value ? ", done" : skipped.value ? ", skipped" : props.current ? ", up next" : ""));
const toggleIcon = computed(() => (props.open ? ChevronUp : ChevronDown));

const draft = ref("");
const onAct = (action: LogBodyAction) => {
    switch (action.type) {
        case "open-exercise":
            return emit("open-exercise", action.exerciseId);
        case "add-exercise":
            return emit("add-exercise", action.exerciseId, action.exercise);
        case "remove-exercise":
            return emit("remove-exercise", action.exerciseId);
        case "set-exercise-skipped":
            return emit("set-exercise-skipped", action.exerciseId, action.skipped);
        case "open-cardio":
            return emit("open-cardio");
        case "set-mobility":
            return emit("set-mobility", action.checked);
        case "set-mobility-items":
            return emit("set-mobility-items", action.items);
        case "set-draft":
            draft.value = action.text;
    }
};

const doneVariant = computed(() => (blockWorkDone(props.block) ? "primary" : "secondary"));
const started = computed(() => blockStarted(props.block));
const bodyClass = computed(() => (props.open ? "pt-1 pb-4" : ""));
</script>

<template>
    <section class="mb-0.5 flex flex-col border-b border-line pb-0.5" :aria-label="name">
        <List class="overflow-hidden rounded-control">
            <ListRow flush :aria-expanded="open" @click="emit('toggle')">
                <span class="font-semibold" :class="current ? 'text-accent' : ''">{{ name }}</span>
                <span class="sr-only">{{ statusText }}</span>
                <template v-if="subtitle" #subtitle>
                    <span class="tabular-nums">{{ subtitle }}</span>
                </template>
                <template #trailing>
                    <CircleCheck v-if="done" class="size-5 text-success" aria-hidden="true" />
                    <SkipForward v-else-if="skipped" class="size-5 text-fg-muted" aria-hidden="true" />
                    <component :is="toggleIcon" class="size-5 text-fg-subtle" aria-hidden="true" />
                </template>
            </ListRow>
        </List>

        <div class="flex min-w-0 flex-col gap-4 px-2" :class="bodyClass">
            <template v-if="open">
                <component :is="LOG_BODIES[block.type]" :block="block" :current="current" :draft="draft" @act="onAct" />

                <Button v-if="done" variant="ghost" size="sm" class="self-start" @click="emit('set-done', false)">Not done yet</Button>
                <Button v-else-if="skipped" variant="ghost" size="sm" class="self-start" @click="emit('set-skipped', false)">
                    Don't skip this block
                </Button>
                <div v-else-if="!single" class="flex flex-col gap-2">
                    <Button :variant="doneVariant" block @click="emit('set-done', true)">Done with this block</Button>
                    <Button v-if="!started" variant="ghost" block @click="emit('set-skipped', true)">Skip this block</Button>
                </div>
            </template>
        </div>
    </section>
</template>
