<script setup lang="ts">
import { getApiErrorMessage } from "~/api/httpError";
import { computed, ref, watch } from "vue";
import type { DrinkSizePreset } from "~/api/tracking/types";
import { useDrinkSizePresets } from "~/api/tracking/queries";
import {
    useCreateDrinkSizePreset,
    useDeleteDrinkSizePreset,
    useSaveWaterGoal,
    useSaveWaterUnit,
    useUpdateDrinkSizePreset,
} from "~/api/tracking/mutations";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import { useWaterPrefs } from "~/composables/water/useWaterPrefs";
import { Pencil, Trash2 } from "lucide-vue-next";
import {
    Button,
    Card,
    EmptyState,
    ErrorState,
    Field,
    IconButton,
    Input,
    List,
    ListRow,
    Page,
    Reveal,
    Section,
    Select,
    SkeletonList,
    useDelayedFlag,
    useSavedFlash,
} from "~/shared/ui";

const waterPrefs = useWaterPrefs();
const { goalOz, displayUnit, ozFromDisplayAmount, formatVolumeFromOz } =
    waterPrefs;
const saveGoal = useSaveWaterGoal();
const saveUnit = useSaveWaterUnit();

const goalInput = ref("");

const newName = ref("");
const newAmount = ref("");

const editingId = ref<number | null>(null);
const editName = ref("");
const editAmount = ref("");

const {
    data: presets,
    isPending,
    isError,
    error,
    refetch,
} = useDrinkSizePresets();
const createMut = useCreateDrinkSizePreset();
const updateMut = useUpdateDrinkSizePreset();
const deleteMut = useDeleteDrinkSizePreset();

const saved = useSavedFlash();
const GOAL = "goal";

const rows = computed(() => presets.value ?? []);
const sizesPending = computed(
    () => isPending.value || waterPrefs.isPending.value,
);
const showSkeleton = useDelayedFlag(sizesPending);
const showGoalSkeleton = useDelayedFlag(waterPrefs.isPending);
const unitOptions = [
    { label: "oz", value: "oz" as const },
    { label: "ml", value: "ml" as const },
];

function syncGoalInputFromPrefs() {
    if (goalOz.value === null) return;
    goalInput.value = String(formatVolumeFromOz(goalOz.value).value);
}

watch([goalOz, displayUnit], syncGoalInputFromPrefs, { immediate: true });

const unit = computed({
    get: () => displayUnit.value,
    set: (value) => saveUnit.mutate(value),
});

function applyGoalFromInput() {
    const n = Number.parseFloat(goalInput.value.replace(/\s/g, ""));
    if (Number.isNaN(n) || n <= 0) {
        toast.push("Enter a positive goal", "error");
        syncGoalInputFromPrefs();
        return;
    }
    const oz = ozFromDisplayAmount(n, displayUnit.value);
    saveGoal.mutate(oz);
    goalInput.value = String(formatVolumeFromOz(oz).value);
    saved.flash("Goal saved", GOAL);
}

async function createPreset() {
    const name = newName.value.trim();
    const n = Number.parseFloat(newAmount.value.replace(/\s/g, ""));
    if (!name) {
        toast.push("Name is required", "error");
        return;
    }
    if (Number.isNaN(n) || n <= 0) {
        toast.push("Enter a valid amount", "error");
        return;
    }
    const oz = ozFromDisplayAmount(n, displayUnit.value);
    try {
        const created = await createMut.mutateAsync({ name, amountOz: oz });
        saved.flash(`${name} added`, created.ID);
        newName.value = "";
        newAmount.value = "";
    } catch (err: unknown) {
        toast.push(getApiErrorMessage(err, "Couldn’t add the size"), "error");
    }
}

function startEdit(p: DrinkSizePreset) {
    editingId.value = p.ID;
    editName.value = p.name;
    const f = formatVolumeFromOz(p.amount_oz);
    editAmount.value = String(f.value);
}

function cancelEdit() {
    editingId.value = null;
}

async function saveEdit() {
    const id = editingId.value;
    if (id == null) return;
    const name = editName.value.trim();
    const n = Number.parseFloat(editAmount.value.replace(/\s/g, ""));
    if (!name) {
        toast.push("Name is required", "error");
        return;
    }
    if (Number.isNaN(n) || n <= 0) {
        toast.push("Enter a valid amount", "error");
        return;
    }
    const oz = ozFromDisplayAmount(n, displayUnit.value);
    try {
        await updateMut.mutateAsync({ id, name, amountOz: oz });
        saved.flash(`${name} saved`, id);
        editingId.value = null;
    } catch (err: unknown) {
        toast.push(getApiErrorMessage(err, "Couldn’t update the size"), "error");
    }
}

async function removePreset(id: number) {
    const ok = await dialogManager.confirm({
        title: "Delete drink size?",
        tone: "danger",
        message: "Quick-add buttons will no longer include this size.",
        confirmText: "Delete",
        cancelText: "Cancel",
    });
    if (!ok) return;
    try {
        await deleteMut.mutateAsync(id);
        toast.push("Deleted", "success");
        if (editingId.value === id) editingId.value = null;
    } catch (err: unknown) {
        toast.push(getApiErrorMessage(err, "Couldn’t delete the size"), "error");
    }
}


function displayAmountLabel(amountOz: number): string {
    const f = formatVolumeFromOz(amountOz);
    return `${f.value} ${f.unit}`;
}
</script>

<template>
    <Page title="Water sizes & goal" class="max-w-3xl pb-10">
        <template #actions>
            <Button variant="ghost" size="sm" :to="{ name: 'diet' }"
                >Back to diet</Button
            >
        </template>

        <Section title="Display & daily goal">
            <Card>
                <ErrorState
                    v-if="waterPrefs.isError.value"
                    :error="waterPrefs.error.value"
                    title="Couldn't load the goal"
                    @retry="waterPrefs.refetch()"
                />
                <SkeletonList
                    v-else-if="showGoalSkeleton"
                    :rows="2"
                    :leading="false"
                />
                <div
                    v-else-if="!waterPrefs.isPending.value"
                    class="flex flex-col gap-4"
                >
                    <Field label="Unit">
                        <Select v-model="unit" :options="unitOptions" />
                    </Field>
                    <Field
                        label="Daily goal"
                        :hint="`In ${displayUnit}. Amounts are stored in oz; switching units only changes how numbers are shown.`"
                    >
                        <Input
                            v-model="goalInput"
                            inputmode="decimal"
                            @keyup.enter.prevent="applyGoalFromInput"
                        >
                            <template #suffix>{{ displayUnit }}</template>
                        </Input>
                    </Field>
                    <div>
                        <Button variant="secondary" :done="saved.isSaved(GOAL)" done-label="Goal saved" @click="applyGoalFromInput">
                            Save goal
                        </Button>
                    </div>
                </div>
            </Card>
        </Section>

        <Section title="New drink size">
            <Card>
                <div class="flex flex-col gap-4">
                    <Field label="Label">
                        <Input
                            v-model="newName"
                            autocomplete="off"
                            placeholder="e.g. Large bottle"
                        />
                    </Field>
                    <Field label="Amount">
                        <Input
                            v-model="newAmount"
                            inputmode="decimal"
                            placeholder="e.g. 24"
                            @keyup.enter.prevent="createPreset"
                        >
                            <template #suffix>{{ displayUnit }}</template>
                        </Input>
                    </Field>
                    <div>
                        <Button
                            variant="primary"
                            :loading="createMut.isPending.value"
                            @click="createPreset"
                            >Add size</Button
                        >
                    </div>
                </div>
            </Card>
        </Section>

        <Section title="Saved sizes">
            <Card padding="none">
                <ErrorState
                    v-if="isError"
                    :error="error"
                    title="Couldn't load drink sizes"
                    @retry="refetch()"
                />
                <SkeletonList
                    v-else-if="showSkeleton"
                    :rows="3"
                    :leading="false"
                />
                <EmptyState
                    v-else-if="!sizesPending && !rows.length"
                    title="No sizes yet"
                    description="Add one above and it appears in the quick-add buttons."
                />
                <List v-else-if="!sizesPending && rows.length">
                    <Reveal v-for="p in rows" :key="p.ID" swap>
                        <li
                            v-if="editingId === p.ID"
                            key="form"
                            class="flex flex-col gap-3 px-3 py-3 lg:px-4"
                        >
                            <Field label="Label"
                                ><Input v-model="editName"
                            /></Field>
                            <Field label="Amount">
                                <Input v-model="editAmount" inputmode="decimal"
                                    ><template #suffix>{{
                                        displayUnit
                                    }}</template></Input
                                >
                            </Field>
                            <div class="flex gap-2">
                                <Button
                                    variant="primary"
                                    size="sm"
                                    :loading="updateMut.isPending.value"
                                    @click="saveEdit"
                                    >Save</Button
                                >
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    @click="cancelEdit"
                                    >Cancel</Button
                                >
                            </div>
                        </li>
                        <ListRow
                            v-else
                            key="row"
                            :saved="saved.isSaved(p.ID)"
                            :pending="
                                deleteMut.isPending.value &&
                                deleteMut.variables.value === p.ID
                            "
                        >
                            {{ p.name }}
                            <template #trailing>
                                <span class="mr-1">{{
                                    displayAmountLabel(p.amount_oz)
                                }}</span>
                                <IconButton
                                    label="Edit size"
                                    size="sm"
                                    @click="startEdit(p)"
                                    ><Pencil
                                /></IconButton>
                                <IconButton
                                    label="Delete size"
                                    size="sm"
                                    variant="danger"
                                    @click="removePreset(p.ID)"
                                    ><Trash2
                                /></IconButton>
                            </template>
                        </ListRow>
                    </Reveal>
                </List>
            </Card>
        </Section>
    </Page>
</template>
