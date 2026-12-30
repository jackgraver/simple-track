import { ref } from "vue";
import { useMoveTimeBlock } from "~/api/time/mutations";
import type { TimeBlock, TimeKind } from "~/api/time/types";
import { toast } from "~/composables/toast/useToast";
import { formatYmd, type Ymd } from "~/utils/day";
import { nowWallTime, todayYmd } from "~/utils/today";
import type { Range } from "./domain/drag";
import { draftOf, type BlockDraft } from "./domain/draft";
import { DAY_FROM, defaultSlot, formatRange, minutesOn, spansOf, wallTimeOn, type Lane } from "./domain/timeDay";

/** Adding, editing and dragging blocks on a page that shows the days `from` to `to`. */
export function useBlockEditor(blocks: () => TimeBlock[], shown: () => { from: Ymd; to: Ymd }) {
    const open = ref(false);
    /** What the form starts from, and the day its times are on. */
    const form = ref<{ day: Ymd; draft: BlockDraft }>();

    function openForm(day: Ymd, draft: BlockDraft) {
        form.value = { day, draft };
        open.value = true;
    }

    const edit = (block: TimeBlock, day: Ymd) => openForm(day, draftOf(block, day));

    function add(kind: TimeKind, day: Ymd, slot?: Range) {
        // With nothing there yet: plan from now, log the hour that just passed.
        const start = day === todayYmd() ? minutesOn(day, nowWallTime()) - (kind === "actual" ? 60 : 0) : 9 * 60;
        const times = slot ?? defaultSlot(spansOf(blocks(), kind, day), Math.max(DAY_FROM, start));
        openForm(day, { kind, categoryId: null, label: "", plannedBlockId: null, ...times });
    }

    const move = useMoveTimeBlock();
    function change(before: TimeBlock, { day }: Lane, { from, to }: Range) {
        const range = shown();
        const after = { ...before, starts_at: wallTimeOn(day, from), ends_at: wallTimeOn(day, to) };
        move.mutate({ ...range, before, after });
        const on = range.from === range.to ? "" : `${formatYmd(day, { weekday: "long" })}, `;
        toast.push({
            message: `Moved to ${on}${formatRange(from, to)}`,
            tone: "success",
            action: { label: "Undo", onClick: () => move.mutate({ ...range, before: after, after: before }) },
        });
    }

    return { open, form, edit, add, change };
}
