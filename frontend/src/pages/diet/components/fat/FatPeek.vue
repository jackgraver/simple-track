<script setup lang="ts">
import { computed } from "vue";
import { type FatPart, fatPartValue } from "~/utils/fatBreakdown";
import { Peek } from "~/shared/ui";
import { fatColours } from "./fatColours";
import FatSegments from "./FatSegments.vue";

const props = defineProps<{ split: FatPart[] | null; hoverOnly?: boolean }>();
const label = computed(() => `Fat by kind: ${(props.split ?? []).map((p) => `${p.label} ${fatPartValue(p)}`).join(", ")}`);
</script>

<template>
    <Peek v-if="split" :label="label" :hover-only="hoverOnly">
        <template #default="{ open }"><slot :open="open" /></template>
        <template #panel>
            <div class="mb-2.5 h-2.5 overflow-hidden rounded-full"><FatSegments :split="split" /></div>
            <dl class="m-0 flex min-w-44 flex-col gap-1.5 text-xs">
                <div v-for="p in split" :key="p.key" class="flex items-center gap-2">
                    <dt class="flex flex-1 items-center gap-2 text-fg-muted">
                        <span aria-hidden="true" class="size-2 rounded-full " :class="fatColours[p.key]"></span>
                        {{ p.label }}
                    </dt>
                    <dd class="m-0 text-fg tabular-nums">{{ fatPartValue(p) }}</dd>
                </div>
            </dl>
        </template>
    </Peek>
    <slot v-else :open="false" />
</template>
