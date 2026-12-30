<script setup lang="ts">
import { Disclosure, Field, Input, Select } from "~/shared/ui";
import { fatKinds } from "~/utils/fatBreakdown";
import { type FoodForm, macroFields, servingOptions } from "./useFoodForm";

const props = defineProps<{ form: FoodForm }>();
const { name, servingKind, servingSize, piecesPerServing, unitLabel, macros, fats, sizeError, fatError } = props.form;
const hasFats = Object.values(fats.value).some((v) => v !== "");
</script>

<template>
    <Field label="Food name" required>
        <Input v-model="name" required autocomplete="off" />
    </Field>
    <div class="grid grid-cols-2 gap-4">
        <Field label="Serving type">
            <Select v-model="servingKind" :options="servingOptions" />
        </Field>
        <Field v-if="servingKind === 'Grams'" label="Serving amount" required :error="sizeError">
            <Input v-model="servingSize" type="number" inputmode="decimal" min="0" required>
                <template #suffix>g</template>
            </Input>
        </Field>
        <Field v-else label="Serving amount">
            <Input v-model="piecesPerServing" type="number" inputmode="decimal" min="0" placeholder="1">
                <template v-if="unitLabel" #suffix>{{ unitLabel }}</template>
            </Input>
        </Field>
    </div>
    <div class="grid grid-cols-2 gap-4 lg:grid-cols-5">
        <Field v-for="f in macroFields" :key="f.key" :label="f.label">
            <Input v-model="macros[f.key]" type="number" inputmode="decimal" min="0" placeholder="0" />
        </Field>
    </div>
    <Disclosure summary="Kinds of fat (optional)" flush :open="hasFats || !!fatError">
        <div class="flex flex-col gap-2">
            <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Field v-for="k in fatKinds" :key="k.key" :label="`${k.label} (g)`">
                    <Input v-model="fats[k.key]" type="number" inputmode="decimal" min="0" step="any" />
                </Field>
            </div>
            <p v-if="fatError" role="alert" class="m-0 text-xs text-danger">{{ fatError }}</p>
            <p v-else class="m-0 text-xs text-fg-muted">Leave blank what the label doesn’t say.</p>
        </div>
    </Disclosure>
</template>
