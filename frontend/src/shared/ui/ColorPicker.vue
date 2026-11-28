<script setup lang="ts">
import {
  ColorAreaArea,
  ColorAreaRoot,
  ColorAreaThumb,
} from 'reka-ui'
import { ref } from 'vue';

</script>

<template>
<div class="text-sm">
    Current: {{ profileColor }}
</div>
<ColorAreaRoot
    v-slot="{ style }"
    v-model="profileColor"
    class="relative"
>
    <ColorAreaArea
        class="relative w-[200px] h-[200px] rounded-lg overflow-hidden focus:outline-none focus:ring-2 focus:ring-green-500"
        :style="style"
    >
        <ColorAreaThumb class="block w-4 h-4 rounded-full bg-white border-2 border-gray-400 shadow cursor-pointer" />
    </ColorAreaArea>
</ColorAreaRoot>
</template>
