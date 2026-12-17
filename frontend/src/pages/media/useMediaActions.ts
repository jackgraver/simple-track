import type { MediaItem, MediaStatus } from "~/api/media/types";
import { useQuickUpdateMedia, useReorderPlannedMedia } from "~/api/media/mutations";
import { toast } from "~/composables/toast/useToast";
import { moveToTop, PLANNED_QUEUE } from "./domain/dashboard";
import { usePlacePrompt } from "./place/usePlacePrompt";

/**
 * One-tap changes from the dashboard and the side panel. Finishing something asks where it ranks
 * (the placement overlay) when there's anything to compare it with, else just confirms it.
 */
export function useMediaActions() {
    const quick = useQuickUpdateMedia();
    const reorder = useReorderPlannedMedia();
    const place = usePlacePrompt();

    async function afterFinish(item: MediaItem) {
        if (await place.offer(item)) return;
        toast.push(`Finished ${item.title}`, "success");
    }

    function setStatus(item: MediaItem, status: MediaStatus) {
        if (status === item.status) return;
        quick.mutate({ id: item.ID, fields: { status } }, status === "completed" ? { onSuccess: () => void afterFinish(item) } : undefined);
    }

    return {
        setStatus,
        finish: (item: MediaItem) => setStatus(item, "completed"),
        start: (item: MediaItem) => setStatus(item, "in_progress"),
        setProgress: (item: MediaItem, progress: number) => quick.mutate({ id: item.ID, fields: { progress } }),
        setFavorite: (item: MediaItem, favorite: boolean) => quick.mutate({ id: item.ID, fields: { favorite } }),
        moveToTop(item: MediaItem, planned: MediaItem[]) {
            const ids = moveToTop(planned, item.ID);
            if (ids) reorder.mutate({ params: PLANNED_QUEUE, ids });
        },
    };
}
