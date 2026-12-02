import type { Meta, StoryObj } from "@storybook/vue3-vite";
import CoverImage from "./CoverImage.vue";

const meta = {
    title: "UI/CoverImage",
    component: CoverImage,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
} satisfies Meta<typeof CoverImage>;
export default meta;
type Story = StoryObj<typeof meta>;

// A data URL loads at once; the "never loads" case is a src that hangs, so its placeholder keeps pulsing.
const poster =
    "data:image/svg+xml;utf8," +
    encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2 3"><rect width="2" height="3" fill="slateblue"/></svg>');

/** Loading (pulses until the image arrives, then fades in), loaded, failed and no src (both show the fallback slot). */
export const States: Story = {
    render: () => ({
        components: { CoverImage },
        setup: () => ({ poster }),
        template: `
        <div class="grid max-w-xl grid-cols-4 gap-4">
            <div v-for="c in [
                { label: 'Loading', src: 'https://10.255.255.1/never.jpg' },
                { label: 'Loaded', src: poster },
                { label: 'Failed', src: 'https://invalid.invalid/missing.jpg' },
                { label: 'No src', src: '' },
            ]" :key="c.label" class="flex flex-col gap-2">
                <div class="aspect-[2/3] overflow-hidden rounded-card border border-line bg-surface-2">
                    <CoverImage :src="c.src" alt="">
                        <template #fallback><span class="flex h-full items-center justify-center p-2 text-center text-sm text-fg-muted">Title</span></template>
                    </CoverImage>
                </div>
                <span class="text-xs text-fg-muted">{{ c.label }}</span>
            </div>
        </div>`,
    }),
};
