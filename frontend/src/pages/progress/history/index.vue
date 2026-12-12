<script setup lang="ts">
import { ref } from "vue";
import { Page, SegmentedControl, Section } from "~/shared/ui";
import ChangeLog from "./ChangeLog.vue";
import WeeksList from "./WeeksList.vue";

type Tab = "weeks" | "changes";
// Below lg the two lists are tabs: each is long, so stacking them would bury the second. From lg
// they sit side by side.
const tab = ref<Tab>("weeks");
const tabs = [
    { label: "Weeks", value: "weeks" as const },
    { label: "Change log", value: "changes" as const },
];
</script>

<template>
    <Page title="Progress history" class="max-w-5xl pb-above-tabbar lg:pb-10">
        <SegmentedControl v-model="tab" :options="tabs" label="History view" class="lg:hidden" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-2 lg:items-start">
            <Section title="Weeks" :class="tab === 'weeks' ? '' : 'hidden lg:flex'" class="min-w-0">
                <WeeksList />
            </Section>
            <Section title="Change log" :class="tab === 'changes' ? '' : 'hidden lg:flex'" class="min-w-0">
                <ChangeLog />
            </Section>
        </div>
    </Page>
</template>
