<script setup lang="ts">
import { Check } from "lucide-vue-next";
import { computed, ref } from "vue";
import { Button, Card, Reveal } from "~/shared/ui";
import GoalsSection from "./GoalsSection.vue";
import PhaseSection from "./PhaseSection.vue";
import WeekSettingsSection from "./WeekSettingsSection.vue";

// First-run flow: start a phase, add goal lifts, set the week. Every step can be skipped.
// It keeps its own step, so it survives the data it creates (the caller latches it open).
const emit = defineEmits<{ done: [] }>();

const steps = ["Phase", "Goal lifts", "Week"] as const;
const step = ref(0);
const last = computed(() => step.value === steps.length - 1);

function next() {
    if (last.value) emit("done");
    else step.value += 1;
}
</script>

<template>
    <div class="flex flex-col gap-6">
        <Card class="flex flex-col gap-1">
            <h2 class="m-0 text-lg font-semibold text-fg">Set up your progress</h2>
            <p class="m-0 text-sm text-fg-muted">
                Three quick steps, so each week can be measured against what you are aiming for. You can change everything later.
            </p>
            <ol class="m-0 mt-3 flex list-none gap-4 p-0" aria-label="Setup steps">
                <li
                    v-for="(label, i) in steps"
                    :key="label"
                    class="flex items-center gap-2 text-sm"
                    :class="i === step ? 'font-semibold text-fg' : 'text-fg-muted'"
                    :aria-current="i === step ? 'step' : undefined"
                >
                    <span
                        class="flex size-6 shrink-0 items-center justify-center rounded-full text-xs"
                        :class="i < step ? 'bg-success-soft text-success' : i === step ? 'bg-primary text-on-primary' : 'bg-surface-3 text-fg-muted'"
                    >
                        <Check v-if="i < step" aria-hidden="true" class="size-3.5" />
                        <template v-else>{{ i + 1 }}</template>
                    </span>
                    <span class="max-lg:sr-only">{{ label }}</span>
                </li>
            </ol>
        </Card>

        <Reveal swap>
            <PhaseSection v-if="step === 0" key="phase" @started="next" />
            <GoalsSection v-else-if="step === 1" key="goals" />
            <WeekSettingsSection v-else key="week" @saved="emit('done')" />
        </Reveal>

        <div class="flex items-center justify-between gap-3">
            <Button v-if="step > 0" variant="ghost" @click="step -= 1">Back</Button>
            <span v-else></span>
            <Button :variant="step === 1 ? 'secondary' : 'ghost'" @click="next">
                {{ last ? "Finish" : step === 1 ? "Continue" : "Skip for now" }}
            </Button>
        </div>
    </div>
</template>
