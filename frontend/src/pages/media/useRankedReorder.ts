import { onBeforeUnmount, ref, watch, type Ref } from "vue";
import { ArrowDown, ArrowDownToLine, ArrowUp, ArrowUpToLine } from "lucide-vue-next";
import type { MediaItem, MediaListParams } from "~/api/media/api";
import { useReorderPlannedMedia } from "~/api/media/queries";
import type { MenuItem } from "~/shared/ui";

type RankMenuKey = "top" | "up" | "down" | "bottom";

/**
 * Reordering the ranked "Want to" list by card menu or drag. Feedback stays on the moved card: it's
 * outlined while saving, its rank badge shows a check once saved, and the page scrolls to it if it
 * lands off screen. A failed save snaps back with the mutation's error toast.
 */
export function useRankedReorder(items: Ref<MediaItem[]>, params: Ref<MediaListParams>) {
    const reorder = useReorderPlannedMedia();
    const moved = ref<{ id: number; phase: "saving" | "saved" } | null>(null);
    const announcement = ref("");
    let followId: number | null = null;
    let movedTimer: ReturnType<typeof setTimeout> | undefined;
    onBeforeUnmount(() => clearTimeout(movedTimer));

    watch(
        items,
        () => {
            if (followId === null) return;
            const el = document.querySelector(`[data-media-id="${followId}"]`);
            followId = null;
            const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
            el?.scrollIntoView({ block: "nearest", behavior: reduce ? "auto" : "smooth" });
        },
        { flush: "post" },
    );

    function move(from: number, to: number) {
        const list = items.value;
        if (from === to || from < 0 || to < 0 || from >= list.length || to >= list.length) return;
        const next = [...list];
        const [item] = next.splice(from, 1);
        if (!item) return;
        next.splice(to, 0, item);

        clearTimeout(movedTimer);
        moved.value = { id: item.ID, phase: "saving" };
        followId = item.ID;
        announcement.value = `${item.title} moved to number ${to + 1}`;
        reorder.mutate(
            { params: params.value, ids: next.map((it) => it.ID) },
            {
                // Per-call callbacks fire for the latest call only: the latest move is the one shown.
                onSuccess: () => {
                    moved.value = { id: item.ID, phase: "saved" };
                    movedTimer = setTimeout(() => (moved.value = null), 1500);
                },
                onError: () => (moved.value = null),
            },
        );
    }

    function rankMenu(index: number): MenuItem[] {
        const last = items.value.length - 1;
        return [
            { key: "top", label: "Move to top", icon: ArrowUpToLine, disabled: index === 0 },
            { key: "up", label: "Move up", icon: ArrowUp, disabled: index === 0 },
            { key: "down", label: "Move down", icon: ArrowDown, disabled: index === last },
            { key: "bottom", label: "Move to bottom", icon: ArrowDownToLine, disabled: index === last },
        ];
    }
    function onRankMenu(key: string, index: number) {
        const targets: Record<RankMenuKey, number> = { top: 0, up: index - 1, down: index + 1, bottom: items.value.length - 1 };
        const to = targets[key as RankMenuKey];
        if (to !== undefined) move(index, to);
    }

    const dragFrom = ref<number | null>(null);
    const dragOver = ref<number | null>(null);
    function onDragStart(e: DragEvent, index: number) {
        dragFrom.value = index;
        if (e.dataTransfer) {
            e.dataTransfer.effectAllowed = "move";
            e.dataTransfer.setData("text/plain", String(index));
        }
    }
    function onDragOver(e: DragEvent, index: number) {
        if (dragFrom.value === null) return;
        e.preventDefault();
        dragOver.value = index;
    }
    function onDragEnd() {
        dragFrom.value = null;
        dragOver.value = null;
    }
    function onDrop(index: number) {
        const from = dragFrom.value;
        onDragEnd();
        if (from !== null) move(from, index);
    }

    return { moved, announcement, rankMenu, onRankMenu, dragFrom, dragOver, onDragStart, onDragOver, onDragEnd, onDrop };
}
