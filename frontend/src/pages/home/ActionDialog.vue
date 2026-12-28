<script setup lang="ts">
import { computed, ref } from "vue";
import { getApiErrorMessage } from "~/api/httpError";
import { useApplyProgressAction } from "~/api/progress/mutations";
import type { SignalAction, WeekSummary } from "~/api/progress/types";
import { toast } from "~/composables/toast/useToast";
import { Button, Field, Textarea } from "~/shared/ui";
import { actionPreview } from "./domain/home";
import type { Ymd } from "~/utils/day";

const props = defineProps<{
    action: SignalAction;
    summary: Pick<WeekSummary, "steps_target" | "cardio_target" | "diet">;
    weekStart: Ymd;
    onResolve?: (v?: unknown) => void;
    onCancel?: () => void;
}>();

const apply = useApplyProgressAction();
const reason = ref(props.action.reason);
const error = ref("");
const lines = computed(() => actionPreview(props.action, props.summary));

async function confirm() {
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
        <ul class="m-0 flex list-none flex-col gap-1 p-0">
            <li v-for="l in lines" :key="l" class="text-base font-medium text-fg tabular-nums">{{ l }}</li>
        </ul>
        <Field label="Reason" hint="Saved with the change so you can see why later.">
            <Textarea v-model="reason" :rows="2" :disabled="apply.isPending.value" />
        </Field>
        <p v-if="error" role="alert" class="m-0 text-sm text-danger">{{ error }}</p>
        <div class="flex justify-end gap-2">
            <Button variant="ghost" :disabled="apply.isPending.value" @click="props.onCancel?.()">Cancel</Button>
            <Button type="submit" variant="primary" :loading="apply.isPending.value">{{ action.label }}</Button>
        </div>
    </form>
</template>
