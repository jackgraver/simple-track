<script setup lang="ts">
import { computed } from "vue";
import type { Food } from "~/api/diet/types";
import SimpleMacros from "~/shared/SimpleMacros.vue";
import { Badge } from "~/shared/ui";

const props = defineProps<{
    item: Food & { entry_kind?: string };
    /** The filters these results are for, as sent to the server. */
    filters?: Readonly<Record<string, string>>;
}>();

const isComposite = computed(() => props.item.entry_kind === "composite");
const isMine = computed(() => !isComposite.value && props.item.is_global === false && props.item.can_edit === true);

const matchedMacros = computed(() => (props.filters?.nutrients?.split(",") ?? []).map((n) => n.replace(/^(high|low)-/, "")));
const matchedTags = computed(() => props.filters?.tags?.split(",") ?? []);
</script>

<template>
    <div class="flex min-w-0 flex-col items-start gap-1 whitespace-normal text-fg">
        <h3 class="m-0 flex items-center gap-2 text-base font-semibold">
            {{ item.name }}
            <Badge v-if="isComposite" tone="info">Recipe</Badge>
            <Badge v-else-if="isMine" tone="neutral">Mine</Badge>
        </h3>
        <SimpleMacros
            class="flex-wrap gap-x-3"
            :calories="item.calories"
            :protein="item.protein"
            :fat="item.fat"
            :carbs="item.carbs"
            :fiber="item.fiber"
            :highlight="matchedMacros"
        />
        <span v-if="item.tags?.length" class="flex flex-wrap gap-1">
            <Badge v-for="tag in item.tags" :key="tag" tone="success" :class="matchedTags.includes(tag) ? 'text-glow' : ''">{{ tag }}</Badge>
        </span>
    </div>
</template>
