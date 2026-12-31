import { expect, userEvent, within } from "storybook/test";
import { createRouter, createMemoryHistory, routerKey, routeLocationKey, routerViewLocationKey } from "vue-router";
import { provide, ref } from "vue";
import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { Plus } from "lucide-vue-next";
import Button from "./Button.vue";
import { useSavedFlash } from "./useSavedFlash";

const variants = ["primary", "secondary", "ghost", "danger", "danger-solid"] as const;
const sizes = ["sm", "md", "lg"] as const;
const states = [
    { name: "default", props: {} },
    { name: "hover", props: {} },
    { name: "focus", props: {} },
    { name: "disabled", props: { disabled: true } },
    { name: "loading", props: { loading: true } },
    { name: "done", props: { done: true } },
];

const meta = {
    title: "UI/Button",
    component: Button,
    tags: ["autodocs"],
    args: { variant: "primary", size: "md" },
    render: (args) => ({
        components: { Button, Plus },
        setup: () => ({ args }),
        template: `<Button v-bind="args">Log set</Button>`,
    }),
} satisfies Meta<typeof Button>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Primary: Story = {};
export const Secondary: Story = { args: { variant: "secondary" } };
export const Ghost: Story = { args: { variant: "ghost" } };
export const Danger: Story = { args: { variant: "danger" } };
export const DangerSolid: Story = { args: { variant: "danger-solid" } };
export const Loading: Story = { args: { loading: true } };
export const Disabled: Story = { args: { disabled: true } };

/** `done-label` says what happened. Hold it ~650ms before the view moves on. */
export const Done: Story = {
    args: { done: true, doneLabel: "Added", block: true },
    render: (args) => ({
        components: { Button },
        setup: () => ({ args }),
        template: `<Button v-bind="args">Add to list</Button>`,
    }),
};

export const QuietDone: Story = {
    args: { variant: "secondary", done: true, quietDone: true },
};

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function statesShownAfterClick(button: HTMLElement) {
    const shown: string[] = [];
    const sample = () => {
        const state = button.classList.contains("text-success") ? "done" : button.classList.contains("cursor-progress") ? "pending" : "idle";
        if (shown[shown.length - 1] !== state) shown.push(state);
    };
    await userEvent.click(button);
    await expect(button).toHaveAttribute("aria-disabled", "true");
    while (button.ariaDisabled) {
        sample();
        await new Promise(requestAnimationFrame);
    }
    sample();
    return shown;
}

/** Click each: a fast save skips the spinner, a slow one shows it, a failed one goes back to its label. */
export const Saving: Story = {
    render: () => ({
        components: { Button },
        setup() {
            const saved = useSavedFlash();
            const loading = ref("");
            const saves = [
                { name: "Fast", ms: 40 },
                { name: "Slow", ms: 1000 },
                { name: "Failed", ms: 700, fails: true },
            ];
            async function save({ name, ms, fails }: (typeof saves)[number]) {
                loading.value = name;
                await wait(ms);
                loading.value = "";
                if (!fails) saved.flash("Saved", name);
            }
            return { saves, save, loading, isSaved: saved.isSaved };
        },
        template: `<div class="flex gap-2">
            <Button v-for="s in saves" :key="s.name" variant="primary" :loading="loading === s.name" :done="isSaved(s.name)" done-label="Saved" @click="save(s)">{{ s.name }} save</Button>
        </div>`,
    }),
    play: async ({ canvasElement }) => {
        const button = (name: string) => within(canvasElement).getByRole("button", { name });
        const fast = await statesShownAfterClick(button("Fast save"));
        await expect(fast).toEqual(["idle", "done", "idle"]);
        const slow = await statesShownAfterClick(button("Slow save"));
        await expect(slow).toEqual(["idle", "pending", "done", "idle"]);
        const failed = await statesShownAfterClick(button("Failed save"));
        await expect(failed).toEqual(["idle", "pending", "idle"]);
    },
};

/** A button that can load is as big as one that can't, and one that can't has no extra markup. */
export const SameSizeWhenIdle: Story = {
    render: () => ({
        components: { Button, Plus },
        setup: () => ({ sizes }),
        template: `<div class="flex flex-col items-start gap-2"><div v-for="s in sizes" :key="s" class="flex gap-2">
            <Button :size="s">Add food</Button><Button :size="s" :loading="false">Add food</Button>
            <Button :size="s"><template #icon-left><Plus class="size-4" /></template>Add food</Button><Button :size="s" :done="false"><template #icon-left><Plus class="size-4" /></template>Add food</Button>
        </div></div>`,
    }),
    play: async ({ canvasElement }) => {
        const buttons = within(canvasElement).getAllByRole("button");
        for (let i = 0; i < buttons.length; i += 2) {
            const [plain, stateful] = [buttons[i]!.getBoundingClientRect(), buttons[i + 1]!.getBoundingClientRect()];
            await expect([stateful.width, stateful.height]).toEqual([plain.width, plain.height]);
            await expect(buttons[i]!.querySelector("span")).toBeNull();
        }
    },
};

export const WithIcons: Story = {
    render: (args) => ({
        components: { Button, Plus },
        setup: () => ({ args }),
        template: `<Button v-bind="args"><template #icon-left><Plus class="size-4" /></template>Add food</Button>`,
    }),
};

/** Below `sm` only the icon shows, centred, and the spinner takes its place. */
export const CompactLabel: Story = {
    args: { variant: "secondary", size: "lg", compactLabel: true },
    render: (args) => ({
        components: { Button, Plus },
        setup: () => ({ args }),
        template: `<div class="flex gap-2">
            <Button v-bind="args" :loading="false"><template #icon-left><Plus class="size-4" /></template>Add food</Button>
            <Button v-bind="args" loading><template #icon-left><Plus class="size-4" /></template>Add drink</Button>
        </div>`,
    }),
    play: async ({ canvasElement }) => {
        for (const name of ["Add food", "Add drink"]) {
            await expect(within(canvasElement).getByRole("button", { name })).toBeVisible();
        }
    },
};

/** Mobile primary CTA: `size="lg" block` at the bottom of the content. */
export const MobileCta: Story = {
    args: { size: "lg", block: true },
    parameters: { layout: "padded", viewport: { defaultViewport: "phone" } },
};

/** Every variant × size × state. Focus: Tab through the grid. Hover: use the pointer. */
export const Matrix: Story = {
    render: () => ({
        components: { Button, Plus },
        setup: () => ({ variants, sizes, states }),
        template: `
        <div class="flex flex-col gap-6">
            <section v-for="v in variants" :key="v" class="flex flex-col gap-2">
                <h3 class="text-xs font-medium text-fg-muted">{{ v }}</h3>
                <div v-for="s in sizes" :key="s" class="flex flex-wrap items-center gap-2">
                    <span class="w-8 text-2xs text-fg-subtle">{{ s }}</span>
                    <Button v-for="st in states" :key="st.name" :variant="v" :size="s" v-bind="st.props">
                        <template #icon-left><Plus class="size-4" /></template>{{ st.name }}
                    </Button>
                </div>
            </section>
        </div>`,
    }),
};

/**
 * A link button (`to`) with `block` at phone width. Regression (fixed in phase 6 by removing `a { all: unset }` from App.vue): it made the anchor
 * content-box, so `w-full` plus padding overflowed its column. The wrapper is 358px (390 - 2 x 16px gutter): the
 * button must fill it exactly.
 */
export const LinkBlock: Story = {
    parameters: { layout: "padded", viewport: { defaultViewport: "phone" } },
    render: () => ({
        components: { Button },
        setup() {
            const router = createRouter({ history: createMemoryHistory(), routes: [{ path: "/:p(.*)*", component: { template: "<div />" } }] });
            provide(routerKey, router);
            provide(routeLocationKey, router.currentRoute.value);
            provide(routerViewLocationKey, router.currentRoute);
        },
        template: `<div class="w-[358px] outline outline-1 outline-line"><Button variant="primary" size="lg" block to="/gym/logging">Log workout</Button></div>`,
    }),
};
