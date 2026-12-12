<script setup lang="ts">
import { useOnline } from "~/api/online";
import type { SetRowStatus } from "~/api/workout/cache/sets";
import { ListRow } from "~/shared/ui";

defineOptions({ inheritAttrs: false });
defineProps<{ status: SetRowStatus; selected?: boolean; quietPending?: boolean }>();

const online = useOnline();
</script>

<template>
    <ListRow v-bind="$attrs" :pending="!quietPending && status === 'pending'" :error="status === 'error'" :selected="selected">
        <slot />
        <template v-if="$slots.subtitle" #subtitle><slot name="subtitle" /></template>
        <template #trailing>
            <span v-if="status === 'error'" class="text-xs text-danger">Didn't save</span>
            <span v-else-if="!quietPending && status === 'pending' && !online" class="text-xs text-fg-muted">Waiting for connection</span>
            <slot v-else name="detail" />
            <slot name="trailing" />
        </template>
        <template v-if="$slots.end" #end><slot name="end" /></template>
    </ListRow>
</template>
