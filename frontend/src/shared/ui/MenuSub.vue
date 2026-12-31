<script setup lang="ts">
// A row that grows into a panel of its own rows: the highlighted row carries on past the menu's edge
// and opens out, in one outline. There is no room beside a menu on a phone: there the row only sets
// `open`, and the `MenuPages` around the menu slides to them.
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { ChevronLeft, ChevronRight } from "lucide-vue-next";
import { DropdownMenuPortal, DropdownMenuSub, DropdownMenuSubContent } from "reka-ui";
import MenuAction from "./MenuAction.vue";
import { sproutPath, sproutStart, type Sprout } from "./sproutPath";
import { useIsDesktop } from "./useIsDesktop";

defineProps<{
    label: string;
    /** Short text before the chevron ("4 plans"). */
    note?: string;
}>();
const open = defineModel<boolean>("open", { default: false });
const isDesktop = useIsDesktop();

const EDGE_GAP = 8;
/** `w-56` */
const PANEL_WIDTH = 224;
const LINE = 1;

const row = ref<InstanceType<typeof MenuAction> | null>(null);
const panel = ref<HTMLElement | null>(null);
const side = ref<"left" | "right">("right");
const neck = ref(0);
const shape = ref<Sprout | null>(null);
/** Opened with the arrow keys, which shouldn't wait for an animation. */
const byKeyboard = ref(false);

function rowElement() {
    const el: unknown = row.value?.$el;
    return el instanceof HTMLElement ? el : null;
}

/** Where Reka will put the panel, known up front so the chevron points at it. */
function measureRow() {
    const el = rowElement();
    const menu = el?.closest("[role=menu]")?.getBoundingClientRect();
    if (!el || !menu) return;
    const box = el.getBoundingClientRect();
    side.value = menu.right + PANEL_WIDTH + EDGE_GAP > window.innerWidth ? "left" : "right";
    // The panel's line lies on the menu's own.
    neck.value = Math.round(side.value === "right" ? menu.right - box.right : box.left - menu.left) - LINE;
}
onMounted(measureRow);
watch(open, (on) => on && measureRow(), { flush: "sync" });

function measurePanel() {
    const box = panel.value?.getBoundingClientRect();
    const rowBox = rowElement()?.getBoundingClientRect();
    if (!box || !rowBox) return;
    side.value = box.left < rowBox.left ? "left" : "right";
    shape.value = {
        side: side.value,
        neck: neck.value,
        width: box.width,
        height: box.height,
        rowTop: Math.max(0, rowBox.top - box.top),
        rowBottom: Math.min(box.height, rowBox.bottom - box.top),
    };
}

let frame = 0;
const resized = new ResizeObserver(() => shape.value && measurePanel());
watch(panel, (el) => {
    cancelAnimationFrame(frame);
    resized.disconnect();
    shape.value = null;
    if (!el) return;
    resized.observe(el);
    // Reka parks the panel above the screen until it has a place for it.
    const whenPlaced = () => {
        if (el.getBoundingClientRect().bottom > 0) measurePanel();
        else frame = requestAnimationFrame(whenPlaced);
    };
    whenPlaced();
});
onBeforeUnmount(() => {
    cancelAnimationFrame(frame);
    resized.disconnect();
});

const outline = (inset: number) =>
    shape.value && {
        clipPath: `path("${sproutPath(shape.value, inset)}")`,
        "--sprout-from": `path("${sproutStart(shape.value, inset)}")`,
    };
const line = computed(() => outline(0));
const fill = computed(() => outline(LINE));
/** The shadow falls on the page, never back over the menu. */
const shadowClip = computed(() => {
    const spread = "-2rem";
    const joined = `${neck.value}px`;
    return side.value === "right"
        ? `inset(${spread} ${spread} ${spread} ${joined})`
        : `inset(${spread} ${joined} ${spread} ${spread})`;
});
const motion = computed(() => (shape.value && !byKeyboard.value ? "animate-sprout" : ""));

function openPage(e: Event) {
    e.preventDefault();
    open.value = true;
}
</script>

<template>
    <DropdownMenuSub v-if="isDesktop" v-model:open="open">
        <MenuAction
            ref="row"
            sub-trigger
            :data-side="side"
            class="data-[state=open]:data-[side=left]:rounded-l-none data-[state=open]:data-[side=right]:rounded-r-none"
            @keydown="byKeyboard = true"
            @pointermove="byKeyboard = false"
        >
            {{ label }}
            <template #trailing>
                <span class="flex items-center gap-2">
                    {{ note }}
                    <component :is="side === 'left' ? ChevronLeft : ChevronRight" aria-hidden="true" class="size-4" />
                </span>
            </template>
        </MenuAction>
        <DropdownMenuPortal>
            <DropdownMenuSubContent
                :collision-padding="EDGE_GAP"
                class="group/sprout z-popover outline-none data-[state=closed]:animate-sprout-out"
                data-sprout
            >
                <!-- Not `invisible` while it's measured: Reka focuses a row by then, which a hidden one can't take. -->
                <div ref="panel" class="relative" :class="shape ? '' : 'opacity-0'">
                    <div aria-hidden="true" class="absolute inset-0" :style="{ clipPath: shadowClip }">
                        <div class="size-full [filter:drop-shadow(var(--shadow-raised))]">
                            <div
                                class="size-full bg-line group-data-[state=closed]/sprout:animate-sprout-back"
                                :class="motion"
                                :style="line"
                            />
                        </div>
                    </div>
                    <div
                        class="relative bg-line group-data-[state=closed]/sprout:animate-sprout-back"
                        :class="motion"
                        :style="line"
                    >
                        <div
                            class="bg-surface-3 group-data-[state=closed]/sprout:animate-sprout-back"
                            :class="motion"
                            :style="[fill, { [side === 'right' ? 'paddingLeft' : 'paddingRight']: `${neck}px` }]"
                        >
                            <div
                                class="max-h-(--reka-dropdown-menu-content-available-height) w-56 overflow-y-auto border border-transparent p-1"
                                :class="motion && 'animate-sprout-rows'"
                            >
                                <slot />
                            </div>
                        </div>
                    </div>
                </div>
            </DropdownMenuSubContent>
        </DropdownMenuPortal>
    </DropdownMenuSub>
    <MenuAction v-else aria-haspopup="menu" :aria-expanded="open" @select="openPage" @keydown.right="openPage">
        {{ label }}
        <template #trailing>
            <span class="flex items-center gap-2">{{ note }}<ChevronRight aria-hidden="true" class="size-4" /></span>
        </template>
    </MenuAction>
</template>
