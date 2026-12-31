<script setup lang="ts">
import { computed, nextTick, ref, useId, useTemplateRef, watch } from "vue";
import { Check, Plus, X } from "lucide-vue-next";
import type { MachineSetting } from "~/api/workout/types";
import { Button, Field, IconButton, Input, NumberField, Textarea } from "~/shared/ui";
import {
    controlFor,
    KNOWN_FIELDS,
    MAX_NOTES_LENGTH,
    MAX_SETTING_LENGTH,
    MAX_SETTINGS,
    missingFields,
    TEMPLATES,
    withFields,
    type RowControl,
} from "./machineSettings";

const settings = defineModel<MachineSetting[]>("settings", { required: true });
const notes = defineModel<string>("notes", { required: true });

// The control is chosen once per row, so typing never swaps an input out from under the lifter.
type Row = MachineSetting & { key: number; control: RowControl };

let nextKey = 0;
const toRow = ({ label, value }: MachineSetting, control = controlFor({ label, value })): Row => ({
    key: nextKey++,
    label,
    value,
    control,
});

const rows = ref<Row[]>([]);
watch(
    settings,
    (incoming) => {
        const ours =
            incoming.length === rows.value.length &&
            incoming.every((s, i) => s.label === rows.value[i]!.label && s.value === rows.value[i]!.value);
        if (!ours) rows.value = incoming.map((s) => toRow(s));
    },
    { immediate: true, deep: true },
);

function commit(next: Row[]) {
    rows.value = next;
    settings.value = next.map(({ label, value }) => ({ label, value }));
}

const update = (key: number, patch: Partial<MachineSetting>) =>
    commit(rows.value.map((row) => (row.key === key ? { ...row, ...patch } : row)));
const remove = (key: number) => commit(rows.value.filter((row) => row.key !== key));

function add(labels: readonly string[]) {
    const added = withFields(rows.value, labels).slice(rows.value.length);
    commit([...rows.value, ...added.map((s) => toRow(s))]);
}

const root = useTemplateRef("root");
async function addCustom() {
    const row = toRow({ label: "", value: "" }, { kind: "custom" });
    commit([...rows.value, row]);
    await nextTick();
    root.value?.querySelector<HTMLInputElement>(`[data-row="${row.key}"] input`)?.focus();
}

const full = computed(() => rows.value.length >= MAX_SETTINGS);
const addableFields = computed(() => missingFields(rows.value, KNOWN_FIELDS.keys()));
const addableTemplates = computed(() => TEMPLATES.filter((t) => missingFields(rows.value, t.fields).length));

const setNumber = (key: number, n: number | null | undefined) =>
    update(key, { value: n == null || Number.isNaN(n) ? "" : String(n) });

// Input has no maxlength: clip in the capture phase, before its v-model reads the value.
function clip(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.value.length > MAX_SETTING_LENGTH) input.value = input.value.slice(0, MAX_SETTING_LENGTH);
}

const id = useId();
const heading = "m-0 text-xs font-semibold tracking-wide text-fg-muted uppercase";
const rowLabel = "m-0 min-w-0 text-sm font-medium wrap-break-word text-fg";
</script>

<template>
    <section ref="root" class="flex flex-col gap-4" aria-label="Machine settings">
        <template v-if="rows.length">
            <div v-for="row in rows" :key="row.key" :data-row="row.key" class="flex flex-col gap-1">
                <div v-if="row.control.kind === 'custom'" class="flex items-center gap-2" @input.capture="clip">
                    <div class="grid min-w-0 flex-1 grid-cols-2 gap-2">
                        <Input
                            :model-value="row.label"
                            aria-label="Setting label"
                            placeholder="Setting"
                            autocapitalize="sentences"
                            @update:model-value="update(row.key, { label: String($event) })"
                        />
                        <Input
                            :model-value="row.value"
                            aria-label="Setting value"
                            placeholder="Value"
                            @update:model-value="update(row.key, { value: String($event) })"
                        />
                    </div>
                    <IconButton
                        :label="row.label.trim() ? `Remove ${row.label.trim()}` : 'Remove setting'"
                        variant="danger"
                        @click="remove(row.key)"
                    >
                        <X />
                    </IconButton>
                </div>
                <template v-else>
                    <div class="flex items-center justify-between gap-2">
                        <p :id="`${id}-${row.key}`" :class="rowLabel">{{ row.label }}</p>
                        <IconButton :label="`Remove ${row.label}`" variant="danger" size="sm" @click="remove(row.key)">
                            <X />
                        </IconButton>
                    </div>
                    <NumberField
                        v-if="row.control.kind === 'stepper'"
                        :model-value="row.value ? Number(row.value) : null"
                        :label="row.label"
                        :min="0"
                        :starting-value="1"
                        :decimals="0"
                        placeholder="Not set"
                        size="lg"
                        @update:model-value="setNumber(row.key, $event)"
                    />
                    <div
                        v-else-if="row.control.kind === 'choice'"
                        role="group"
                        :aria-labelledby="`${id}-${row.key}`"
                        class="grid gap-2"
                        :class="row.control.options.length > 3 ? 'grid-cols-2' : 'grid-cols-3'"
                    >
                        <Button
                            v-for="option in row.control.options"
                            :key="option"
                            :aria-pressed="row.value === option"
                            class="px-2 aria-pressed:border-accent aria-pressed:text-accent"
                            @click="update(row.key, { value: row.value === option ? '' : option })"
                        >
                            <template v-if="row.value === option" #icon-left>
                                <Check class="size-4" aria-hidden="true" />
                            </template>
                            {{ option }}
                        </Button>
                    </div>
                    <div v-else @input.capture="clip">
                        <Input
                            :model-value="row.value"
                            :aria-label="row.label"
                            @update:model-value="update(row.key, { value: String($event) })"
                        />
                    </div>
                </template>
            </div>

            <p v-if="full" class="m-0 text-sm text-fg-muted">That's the most settings an exercise can have.</p>
            <div v-else class="flex flex-col gap-3 border-t border-line pt-3">
                <div class="flex flex-col gap-2">
                    <p :class="heading">Add</p>
                    <div class="flex flex-wrap gap-2">
                        <Button v-for="label in addableFields" :key="label" size="sm" @click="add([label])">
                            {{ label }}
                        </Button>
                        <Button size="sm" variant="ghost" @click="addCustom">
                            <template #icon-left><Plus class="size-4" aria-hidden="true" /></template>
                            Custom
                        </Button>
                    </div>
                </div>
                <div v-if="addableTemplates.length" class="flex flex-col gap-2">
                    <p :class="heading">Templates</p>
                    <div class="flex flex-wrap gap-2">
                        <Button v-for="t in addableTemplates" :key="t.name" size="sm" @click="add(t.fields)">
                            {{ t.name }}
                        </Button>
                    </div>
                </div>
            </div>
        </template>

        <div v-else class="flex flex-col gap-2">
            <p class="m-0 text-sm text-fg-muted">No settings yet. Start from the kind of machine.</p>
            <div class="flex flex-wrap gap-2">
                <Button v-for="t in TEMPLATES" :key="t.name" @click="add(t.fields)">
                    {{ t.name }}
                </Button>
                <Button variant="ghost" @click="addCustom">
                    <template #icon-left><Plus class="size-4" aria-hidden="true" /></template>
                    Custom
                </Button>
            </div>
        </div>

        <Field label="Notes" hint="Your own notes. The exercise's cues are the same for everyone.">
            <Textarea v-model="notes" :maxlength="MAX_NOTES_LENGTH" :rows="2" />
        </Field>
    </section>
</template>
