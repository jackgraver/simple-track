import type { MediaItem, MediaStatus } from "~/api/media/types";
import { useQuickUpdateMedia, useReorderPlannedMedia } from "~/api/media/mutations";
import { toast } from "~/composables/toast/useToast";
import { moveToTopOfType, PLANNED_QUEUE } from "./domain/dashboard";

/** One-tap changes from the dashboard and the side panel. `open` shows an item (panel or page) to rate it after finishing. */
export function useMediaActions(open: (item: MediaItem) => void) {
    const quick = useQuickUpdateMedia();
    const reorder = useReorderPlannedMedia();

    function setStatus(item: MediaItem, status: MediaStatus) {
        if (status === item.status) return;
        quick.mutate(
            { id: item.ID, fields: { status } },
            status === "completed" && item.rating == null
                ? { onSuccess: () => toast.push(`Finished ${item.title}`, "success", { action: { label: "Rate it", onClick: () => open(item) } }) }
                : undefined,
        );
    }

    return {
        setStatus,
        finish: (item: MediaItem) => setStatus(item, "completed"),
        start: (item: MediaItem) => setStatus(item, "in_progress"),
        setProgress: (item: MediaItem, progress: number) => quick.mutate({ id: item.ID, fields: { progress } }),
        setRating: (item: MediaItem, rating: number | null) => quick.mutate({ id: item.ID, fields: { rating } }),
        setFavorite: (item: MediaItem, favorite: boolean) => quick.mutate({ id: item.ID, fields: { favorite } }),
        moveToTopOfType(item: MediaItem, planned: MediaItem[]) {
            const ids = moveToTopOfType(planned, item.ID);
            if (ids) reorder.mutate({ params: PLANNED_QUEUE, ids });
        },
    };
}
