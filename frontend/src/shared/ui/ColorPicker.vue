<script setup lang="ts">
// One box with every colour: hue across, saturation up. v-model is #rrggbb; reka reports each
// drag as hex, so the value needs no conversion here.
import { ColorAreaArea, ColorAreaRoot, ColorAreaThumb } from "reka-ui";

const model = defineModel<string>({ required: true });
</script>

<template>
  <ColorAreaRoot
    v-model="model"
    v-slot="{ style }"
    x-name="Hue"
    y-name="Saturation"
    class="relative"
  >
    <ColorAreaArea
      class="relative size-56 rounded-control focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
      :style="style"
    >
      <ColorAreaThumb class="block size-5 rounded-full border-2 border-on-solid" />
    </ColorAreaArea>
  </ColorAreaRoot>
</template>
