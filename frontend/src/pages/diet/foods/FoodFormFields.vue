<script setup lang="ts">
import { Field, Input, Select } from "~/shared/ui";
import { type FoodForm, macroFields, servingOptions } from "./useFoodForm";

const props = defineProps<{ form: FoodForm }>();
const { name, servingKind, servingSize, piecesPerServing, unitLabel, macros, sizeError } = props.form;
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
</template>
