<script setup lang="ts">
import { onMounted, ref, watch } from "vue";

// A remote image (cover art, poster) that fills its box: a pulsing placeholder until it has loaded,
// then a fade in; the #fallback slot (or nothing) when there's no src or it fails. The caller sizes
// the box (e.g. aspect-[2/3]), so nothing shifts when the image arrives.
const props = withDefaults(defineProps<{ src?: string | null; alt?: string; eager?: boolean }>(), { alt: "" });

const state = ref<"loading" | "loaded" | "error">("loading");
const img = ref<HTMLImageElement | null>(null);

watch(
    () => props.src,
    () => (state.value = "loading"),
);
// A cached image can finish before the listeners matter: read it off the element.
onMounted(() => {
    if (img.value?.complete && img.value.naturalWidth > 0) state.value = "loaded";
});
</script>

<template>
    <span class="relative block h-full w-full overflow-hidden" :aria-busy="src && state === 'loading' ? 'true' : undefined">
        <template v-if="src && state !== 'error'">
            <span v-if="state === 'loading'" aria-hidden="true" class="absolute inset-0 animate-pulse bg-line-strong"></span>
            <img
                ref="img"
                :key="src"
                :src="src"
                :alt="alt"
                :loading="eager ? 'eager' : 'lazy'"
                decoding="async"
                draggable="false"
                referrerpolicy="no-referrer"
                class="h-full w-full object-cover transition-opacity duration-250 ease-out"
                :class="state === 'loaded' ? 'opacity-100' : 'opacity-0'"
                @load="state = 'loaded'"
                @error="state = 'error'"
            />
        </template>
        <slot v-else name="fallback" />
    </span>
</template>
