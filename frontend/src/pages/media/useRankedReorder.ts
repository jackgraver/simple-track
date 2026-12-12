import { ref, watch, type Ref } from "vue";
import { ArrowDown, ArrowDownToLine, ArrowUp, ArrowUpToLine } from "lucide-vue-next";
import type { MediaItem, MediaListParams } from "~/api/media/types";
import { useReorderPlannedMedia } from "~/api/media/mutations";
import type { MenuItem } from "~/shared/ui";

type RankMenuKey = "top" | "up" | "down" | "bottom";

/**
 * Reordering the ranked "Want to" list by card menu or drag. The moved card is outlined while it
 * saves, and after a menu move it is scrolled into view if it lands off screen; a failed save snaps
 * back with the error toast.
 */
export function useRankedReorder(items: Ref<MediaItem[]>, params: Ref<MediaListParams>) {
    const reorder = useReorderPlannedMedia();
    const movingId = ref<number | null>(null);
    const announcement = ref("");
    let followId: number | null = null;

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

    function move(from: number, to: number, follow = true) {
        const list = items.value;
        if (from === to || from < 0 || to < 0 || from >= list.length || to >= list.length) return;
        const next = [...list];
        const [item] = next.splice(from, 1);
        if (!item) return;
        next.splice(to, 0, item);

        movingId.value = item.ID;
        followId = follow ? item.ID : null;
        announcement.value = `${item.title} moved to number ${to + 1}`;
        reorder.mutate(
            { params: params.value, ids: next.map((it) => it.ID) },
            {
                // Per-call callbacks fire for the latest call only: the latest move is the one shown.
                onSettled: () => (movingId.value = null),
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

    return { movingId, announcement, rankMenu, onRankMenu, onDragReorder: (from: number, to: number) => move(from, to, false) };
}
