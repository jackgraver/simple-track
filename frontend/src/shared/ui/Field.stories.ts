import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { ref } from "vue";
import Checkbox from "./Checkbox.vue";
import Field from "./Field.vue";
import { expect, userEvent, waitFor, within } from "storybook/test";
import Input from "./Input.vue";
import NumberField from "./NumberField.vue";
import Select from "./Select.vue";
import Textarea from "./Textarea.vue";
import Toggle from "./Toggle.vue";

const meta = {
    title: "UI/Fields/Showcase",
    component: Field,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
} satisfies Meta<typeof Field>;
export default meta;
type Story = StoryObj<typeof meta>;

const opts = [
    { label: "Breakfast", value: "b" },
    { label: "Lunch", value: "l" },
    { label: "Dinner", value: "d" },
];

/** Every control in default, hint, invalid, disabled and read-only. Below lg the font is 16px (no iOS zoom). */
export const AllStates: Story = {
    args: { label: "Meal name" },
    render: () => ({
        components: { Field, Input, Textarea, Select, Checkbox, Toggle },
        setup: () => ({ opts, t: ref("Oats"), n: ref(80), e: ref(""), d: ref("Locked"), ro: ref("Read only"), sel: ref(""), sel2: ref("l"), ta: ref("A note\nover two lines"), c1: ref(false), c2: ref(true), c3: ref<boolean | "indeterminate">("indeterminate"), tg: ref(true) }),
        template: `
        <div class="grid max-w-3xl gap-6 lg:grid-cols-2">
            <Field label="Meal name" hint="Shown on the day view" required><Input v-model="t" /></Field>
            <Field label="Weight"><Input v-model="n" type="number" inputmode="decimal"><template #suffix>kg</template></Input></Field>
            <Field label="Price"><Input v-model="n" type="number" inputmode="decimal"><template #prefix>$</template></Input></Field>
            <Field label="Username" error="That username is taken"><Input v-model="e" placeholder="Pick one" /></Field>
            <Field label="Disabled"><Input v-model="d" disabled /></Field>
            <Field label="Read only"><Input v-model="ro" readonly /></Field>
            <Field label="Meal type"><Select v-model="sel" :options="opts" placeholder="Choose…" /></Field>
            <Field label="Meal type (set)"><Select v-model="sel2" :options="opts" /></Field>
            <Field label="Meal type (invalid)" error="Pick a meal"><Select v-model="sel" :options="opts" placeholder="Choose…" /></Field>
            <Field label="Meal type (disabled)"><Select v-model="sel2" :options="opts" disabled /></Field>
            <Field label="Notes" hint="Grows with the text"><Textarea v-model="ta" /></Field>
            <Field label="Notes (invalid)" error="Too long"><Textarea v-model="ta" /></Field>
            <div>
                <Checkbox v-model="c1" label="Unchecked" />
                <Checkbox v-model="c2" label="Checked" />
                <Checkbox v-model="c3" label="Indeterminate" />
                <Checkbox :model-value="true" label="Disabled" disabled />
                <Toggle v-model="tg" label="Toggle" />
            </div>
        </div>`,
    }),
};

/** One row when empty, then a row more as the text needs it, and back. */
export const GrowingTextarea: Story = {
    args: { label: "Cues" },
    render: () => ({
        components: { Field, Textarea },
        setup: () => ({ cues: ref("") }),
        template: `<div class="w-80"><Field label="Cues"><Textarea v-model="cues" :rows="1" /></Field></div>`,
    }),
    play: async ({ canvasElement }) => {
        const input = within(canvasElement).getByRole("textbox", { name: "Cues" });
        const height = () => input.parentElement!.offsetHeight;
        const empty = height();
        await userEvent.type(input, "Elbows in{Enter}Feet flat{Enter}Pause");
        await waitFor(() => expect(height()).toBeGreaterThan(empty + 30));
        await expect(input.scrollTop).toBe(0);
        await userEvent.clear(input);
        await waitFor(() => expect(height()).toBe(empty));
    },
};

/** `inline`: rows of short values, label left and control right. */
export const Inline: Story = {
    args: { label: "Rep rollover" },
    render: () => ({
        components: { Field, Input, NumberField },
        setup: () => ({ reps: ref(10), step: ref(null), grip: ref("Wide") }),
        template: `
        <div class="flex w-80 flex-col gap-3">
            <Field inline label="Rep rollover"><NumberField v-model="reps" label="rep rollover" /></Field>
            <Field inline label="Weight increase (lb)" hint="Empty uses the default"><NumberField v-model="step" label="weight increase" placeholder="5" /></Field>
            <Field inline label="Grip" error="Too long"><Input v-model="grip" /></Field>
        </div>`,
    }),
};
