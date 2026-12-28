<script setup lang="ts">
// An icon that shrinks away and pops the next one in when `icon` changes. Classes and attributes go
// to the icon itself, so it drops in where a lucide icon was.
import type { Component } from "vue";
import { computed } from "vue";
import { AnimatePresence, motion } from "motion-v";
import { iconSwap, iconSwapIn, iconSwapOut } from "./motion";

defineOptions({ inheritAttrs: false });
const props = defineProps<{ icon: Component }>();

const key = computed(() => iconKey(props.icon));
</script>

<script lang="ts">
const keys = new WeakMap<Component, number>();
let next = 0;
function iconKey(icon: Component): number {
    let k = keys.get(icon);
    if (k === undefined) keys.set(icon, (k = next++));
    return k;
}
</script>

<template>
    <span class="inline-grid shrink-0 place-items-center" aria-hidden="true">
        <AnimatePresence :initial="false">
            <motion.span
                :key="key"
                class="col-start-1 row-start-1 flex"
                :initial="{ scale: 0, rotate: -iconSwap.rotate }"
                :animate="{ scale: 1, rotate: 0, transition: iconSwapIn() }"
                :exit="{ scale: 0, rotate: iconSwap.rotate, transition: iconSwapOut() }"
            >
                <component :is="icon" v-bind="$attrs" />
            </motion.span>
        </AnimatePresence>
    </span>
</template>
