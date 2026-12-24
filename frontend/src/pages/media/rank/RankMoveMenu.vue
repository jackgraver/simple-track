<script setup lang="ts">
import { computed } from "vue";
import { ArrowUpDown } from "lucide-vue-next";
import type { MediaType, RankedMediaItem } from "~/api/media/types";
import { useClearRankMove, useMoveInRanking } from "~/api/media/mutations";
import { IconButton, Menu, type MenuItem } from "~/shared/ui";

const props = defineProps<{ item: RankedMediaItem; items: RankedMediaItem[]; type: MediaType }>();
const emit = defineEmits<{ pending: [boolean] }>();

const move = useMoveInRanking();
const clear = useClearRankMove();
const at = computed(() => props.items.findIndex((i) => i.ID === props.item.ID));
const last = computed(() => props.items.length - 1);

const menu = computed<MenuItem[]>(() => [
    { key: "up", label: "Move up", disabled: at.value <= 0 },
    { key: "down", label: "Move down", disabled: at.value >= last.value },
    { key: "top", label: "Move to the top", disabled: at.value <= 0 },
    { key: "bottom", label: "Move to the bottom", disabled: at.value >= last.value },
    ...(props.item.moved ? [{ key: "clear", label: "Use my answers again" }] : []),
]);

// The neighbours it lands between, as indexes into the list without it.
function target(key: string): [number, number] {
    const k = at.value;
    switch (key) {
        case "up":
            return [k - 2, k - 1];
        case "down":
            return [k, k + 1];
        case "top":
            return [-1, 0];
        default:
            return [last.value - 1, last.value];
    }
}

async function onSelect(key: string) {
    emit("pending", true);
    try {
        if (key === "clear") {
            await clear.mutateAsync(props.item.ID);
            return;
        }
        const others = props.items.filter((i) => i.ID !== props.item.ID);
        const [above, below] = target(key);
        await move.mutateAsync({ type: props.type, id: props.item.ID, above_id: others[above]?.ID ?? null, below_id: others[below]?.ID ?? null });
    } catch {
        // The mutation's toast reports it.
    } finally {
        emit("pending", false);
    }
}
</script>

<template>
    <Menu :items="menu" @select="onSelect">
        <IconButton :label="`Move ${item.title} in the ranking`" variant="ghost"><ArrowUpDown /></IconButton>
    </Menu>
</template>
