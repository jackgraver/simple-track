<script setup lang="ts">
import { computed, ref } from "vue";
import { getApiErrorMessage } from "~/api/httpError";
import { useApplyProgressAction } from "~/api/progress/mutations";
import { useCaloriePreview } from "~/api/progress/queries";
import { isClientError } from "~/api/queryClient";
import type { SignalAction, WeekSummary } from "~/api/progress/types";
import { toast } from "~/composables/toast/useToast";
import { Button, ErrorState, Field, Skeleton, Textarea, useDelayedFlag } from "~/shared/ui";
import { actionPreview, calorieDelta, calorieLines } from "./domain/home";
import type { Ymd } from "~/utils/day";

const props = defineProps<{
    action: SignalAction;
    summary: Pick<WeekSummary, "steps_target" | "cardio_target">;
    weekStart: Ymd;
    onResolve?: (v?: unknown) => void;
    onCancel?: () => void;
}>();

const apply = useApplyProgressAction();
const reason = ref(props.action.reason);
const error = ref("");

const delta = calorieDelta(props.action);
const calories = useCaloriePreview(delta);
const waiting = computed(() => delta != null && calories.isPending.value);
const showSkeleton = useDelayedFlag(waiting);
const refusal = computed(() => {
    const e = calories.error.value;
    return e && isClientError(e) ? getApiErrorMessage(e, "That change can't be applied") : "";
});
const lines = computed(() => (calories.data.value ? calorieLines(calories.data.value) : actionPreview(props.action, props.summary)));
const blocked = computed(() => delta != null && !calories.isSuccess.value);

async function confirm() {
    if (blocked.value) return;
    error.value = "";
    try {
        const res = await apply.mutateAsync({ kind: props.action.kind, params: props.action.params, reason: reason.value.trim(), week_start: props.weekStart });
        toast.push(res.change.text, "success");
        props.onResolve?.(true);
    } catch (e) {
        error.value = getApiErrorMessage(e, "Couldn't apply that change");
    }
}
</script>

<template>
    <form class="flex flex-col gap-4 text-left" @submit.prevent="confirm">
        <div v-if="waiting" class="h-24"><Skeleton v-if="showSkeleton" shape="block" height="6rem" /></div>
        <p v-else-if="refusal" role="alert" class="m-0 text-sm text-danger">{{ refusal }}</p>
        <ErrorState v-else-if="calories.isError.value" compact title="Couldn't work out the new targets" @retry="calories.refetch()" />
        <ul v-else class="m-0 flex list-none flex-col gap-1 p-0">
            <li v-for="l in lines" :key="l" class="text-base font-medium text-fg tabular-nums">{{ l }}</li>
        </ul>
        <Field label="Reason" hint="Saved with the change so you can see why later.">
            <Textarea v-model="reason" :rows="2" :disabled="apply.isPending.value" />
        </Field>
        <p v-if="error" role="alert" class="m-0 text-sm text-danger">{{ error }}</p>
        <div class="flex justify-end gap-2">
            <Button variant="ghost" :disabled="apply.isPending.value" @click="props.onCancel?.()">Cancel</Button>
            <Button type="submit" variant="primary" :loading="apply.isPending.value" :disabled="blocked">{{ action.label }}</Button>
        </div>
    </form>
</template>
