<script lang="ts">
import { useSortable } from "@dnd-kit/vue/sortable";
import { cloneVNode, computed, defineComponent, h, ref, type ComponentPublicInstance, type PropType } from "vue";
import { reduceMotion, reorder as tuning } from "./motion";

/**
 * One item of a `Sortable`. Wraps its content in `tag`, or with `as-child` makes its single child the
 * item (for a component that renders its own `<li>`, such as `ListRow`).
 */
export default defineComponent({
    name: "SortableItem",
    props: {
        id: { type: [String, Number] as PropType<string | number>, required: true },
        index: { type: Number, required: true },
        disabled: { type: Boolean, default: false },
        tag: { type: String, default: "div" },
        asChild: { type: Boolean, default: false },
    },
    setup(props, { slots }) {
        const el = ref<HTMLElement | ComponentPublicInstance | null>(null);
        const transition = computed(() =>
            reduceMotion() ? null : { duration: tuning.duration * 1000, easing: "cubic-bezier(0.25, 1, 0.5, 1)" },
        );
        const { isDragging } = useSortable({
            id: () => props.id,
            index: () => props.index,
            disabled: () => props.disabled,
            transition,
            element: el,
        });

        return () => {
            const extra = {
                ref: el,
                class: props.disabled ? "" : "select-none [-webkit-touch-callout:none]",
            };
            const children = slots.default?.({ dragging: isDragging.value }) ?? [];
            const child = children[0];
            if (props.asChild && child) return cloneVNode(child, extra, true);
            return h(props.tag, { ...extra, class: [extra.class, "rounded-card"] }, children);
        };
    },
});
</script>
