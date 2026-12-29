<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { formatYmd, weekdayOf, type Ymd } from "~/utils/day";
import { todayYmd } from "~/utils/today";
import { Button, Checkbox, Overlay } from "~/shared/ui";
import { copyTargets } from "./domain/copyPlan";
import { useCopyPlan } from "./useCopyPlan";

const props = defineProps<{ day: Ymd }>();
const open = defineModel<boolean>("open", { required: true });

const weeks = computed(() => copyTargets(props.day, todayYmd()));
const picked = ref<ReadonlySet<Ymd>>(new Set());
watch(open, () => (picked.value = new Set()));

const long = (day: Ymd) => formatYmd(day, { weekday: "long", month: "short", day: "numeric" });
const isWeekday = (day: Ymd) => weekdayOf(day) % 6 !== 0;

function set(day: Ymd, on: boolean) {
    const next = new Set(picked.value);
    if (on) next.add(day);
    else next.delete(day);
    picked.value = next;
}
const pickWeekdays = () => (picked.value = new Set([...picked.value, ...weeks.value[0]!.filter(isWeekday)]));

const { copy, copying } = useCopyPlan();
async function submit() {
    if (await copy([...picked.value].sort().map((to) => ({ from: props.day, to })))) open.value = false;
}
</script>

<template>
    <Overlay v-model:open="open" :title="`Copy ${long(day)}`" description="Copies the plan. What's already planned on those days stays.">
        <div class="flex flex-col gap-3">
            <div class="grid grid-cols-2 gap-x-6">
                <div v-for="week in weeks" :key="week[0]" class="flex flex-col">
                    <Checkbox v-for="d in week" :key="d" :label="formatYmd(d, { weekday: 'short', month: 'short', day: 'numeric' })" :model-value="picked.has(d)" @update:model-value="set(d, $event === true)" />
                </div>
            </div>
            <Button v-if="weeks[0]?.some(isWeekday)" size="sm" class="self-start" @click="pickWeekdays">Weekdays</Button>
        </div>
        <template #footer>
            <Button variant="ghost" @click="open = false">Cancel</Button>
            <Button variant="primary" :disabled="!picked.size" :loading="copying" @click="submit">Copy</Button>
        </template>
    </Overlay>
</template>
