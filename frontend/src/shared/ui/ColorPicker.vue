<script setup lang="ts">
// A box for saturation (across) and brightness (up), with a hue slider below. v-model is #rrggbb.
// The hue is kept here because hex can't hold one for greys, white and black: reading it back
// would snap the picker to red as soon as a drag touched an edge.
import {
  type Color,
  ColorAreaArea,
  ColorAreaRoot,
  ColorAreaThumb,
  ColorSliderRoot,
  ColorSliderThumb,
  ColorSliderTrack,
  colorToString,
  convertToHsb,
  getAreaBackgroundStyle,
  type HSBColor,
  parseColor,
} from "reka-ui";
import { computed, ref, watch } from "vue";

const model = defineModel<string>({ required: true });

const color = ref<HSBColor>(convertToHsb(parseColor(model.value)));
const pureHue = computed<HSBColor>(() => ({ space: "hsb", h: color.value.h, s: 100, b: 100, alpha: 1 }));
const hex = computed(() => colorToString(color.value, "hex"));
const areaStyle = computed(() => getAreaBackgroundStyle(pureHue.value, "saturation", "brightness", "hsb"));

watch(model, (value) => {
  if (value.toLowerCase() === hex.value.toLowerCase()) return;
  const next = convertToHsb(parseColor(value));
  const hasHue = next.s > 0 && next.b > 0;
  color.value = hasHue ? next : { ...next, h: color.value.h };
});

function update(change: Partial<Pick<HSBColor, "h" | "s" | "b">>) {
  color.value = { ...color.value, ...change };
  model.value = hex.value;
}

function onArea(next: Color) {
  const { s, b } = convertToHsb(next);
  update({ s, b });
}
</script>

<template>
  <div class="flex w-56 flex-col gap-1">
    <ColorAreaRoot
      :model-value="color"
      color-space="hsb"
      x-channel="saturation"
      y-channel="brightness"
      class="relative"
      @update:color="onArea"
    >
      <ColorAreaArea
        class="relative h-40 w-full rounded-control focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        :style="areaStyle"
      >
        <ColorAreaThumb
          class="block size-5 rounded-full border-2 border-on-solid shadow-raised"
          :style="{ backgroundColor: hex }"
        />
      </ColorAreaArea>
    </ColorAreaRoot>
    <ColorSliderRoot
      :model-value="pureHue"
      channel="hue"
      class="relative flex min-h-touch w-full touch-none items-center"
      @update:color="(next) => update({ h: convertToHsb(next).h })"
    >
      <ColorSliderTrack class="relative h-3 w-full rounded-full" />
      <ColorSliderThumb
        class="block size-5 rounded-full border-2 border-on-solid shadow-raised focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
        :style="{ backgroundColor: colorToString(pureHue, 'hex') }"
      />
    </ColorSliderRoot>
  </div>
</template>
