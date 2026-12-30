<script setup lang="ts">
import { computed, type Component } from "vue";
import type { BlockType, LogBlock } from "~/api/workout/types";
import { BLOCK_KINDS } from "~/pages/gym/blocks/kinds";
import LiftsBreakdown from "~/pages/gym/blocks/lifts/Breakdown.vue";
import MobilityBreakdown from "~/pages/gym/blocks/mobility/Breakdown.vue";

const BREAKDOWNS: Record<BlockType, Component | null> = {
    mobility: MobilityBreakdown,
    lifts: LiftsBreakdown,
    cardio: null,
};

const props = defineProps<{ block: LogBlock }>();

const breakdown = computed(() => (BLOCK_KINDS[props.block.type].hasBreakdown(props.block) ? BREAKDOWNS[props.block.type] : null));
</script>

<template>
    <div v-if="breakdown" class="overflow-hidden rounded-control border border-line">
        <component :is="breakdown" :block="block" />
    </div>
</template>
