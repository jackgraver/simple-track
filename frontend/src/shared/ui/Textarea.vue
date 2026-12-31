<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from "vue";
import { useField } from "./fieldContext";

const model = defineModel<string>({ required: true });
defineOptions({ inheritAttrs: false });
const props = withDefaults(
    defineProps<{
        placeholder?: string;
        rows?: number;
        invalid?: boolean;
        disabled?: boolean;
        readonly?: boolean;
        required?: boolean;
        ariaLabel?: string;
    }>(),
    { rows: 3 },
);

const field = useField();
const el = ref<HTMLTextAreaElement>();
const box = ref<HTMLElement>();
// The textarea takes its full height at once, so the text never scrolls or jumps; the box around it
// eases to that height and uncovers the new line.
function grow() {
    if (!el.value || !box.value) return;
    el.value.style.height = "auto";
    const height = el.value.scrollHeight;
    if (!height) return;
    el.value.style.height = `${height}px`;
    box.value.style.height = `${height + box.value.offsetHeight - box.value.clientHeight}px`;
}
onMounted(grow);
watch(model, () => nextTick(grow));
</script>

<template>
    <div
        ref="box"
        class="min-h-touch w-full overflow-clip rounded-control border bg-surface-2 transition-[height,border-color] duration-150 ease-out focus-within:field-focus motion-reduce:transition-none lg:min-h-row"
        :class="[
            props.invalid || field?.invalid()
                ? 'border-danger outline-danger focus-within:border-danger'
                : 'border-line-strong outline-focus focus-within:border-focus',
            disabled ? 'opacity-50' : '',
        ]"
    >
        <textarea
            :id="field?.id"
            ref="el"
            v-model="model"
            v-bind="$attrs"
            :rows="rows"
            :placeholder="placeholder"
            :disabled="disabled"
            :readonly="readonly"
            :required="required"
            :aria-label="ariaLabel"
            :aria-invalid="props.invalid || field?.invalid() || undefined"
            :aria-describedby="field?.describedBy()"
            class="block w-full resize-none overflow-hidden px-3 py-2.25 text-base text-fg outline-none placeholder:text-fg-subtle read-only:text-fg-muted disabled:cursor-not-allowed lg:text-sm"
        ></textarea>
    </div>
</template>
