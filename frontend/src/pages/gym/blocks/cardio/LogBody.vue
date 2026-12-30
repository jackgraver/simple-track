<script setup lang="ts">
import { computed } from "vue";
import { Card, List } from "~/shared/ui";
import SessionStepRow from "~/pages/gym/logging/components/SessionStepRow.vue";
import { blockDetail, blockName, blockSkipped } from "~/pages/gym/logging/domain/blocks";
import type { LogBodyEmits, LogBodyProps } from "../logBody";

const props = defineProps<LogBodyProps>();
const emit = defineEmits<LogBodyEmits>();

const logged = computed(() => (props.block.cardio?.minutes ?? 0) > 0);
const skipped = computed(() => blockSkipped(props.block));
const name = computed(() => blockName(props.block));
const subtitle = computed(() => blockDetail(props.block));
const openCardio = () => emit("act", { type: "open-cardio" });
</script>

<template>
    <section v-if="logged" class="flex flex-col gap-2" aria-label="Done">
        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-fg-muted">Done</h3>
        <Card padding="none" class="overflow-hidden">
            <List>
                <SessionStepRow :name="name" :subtitle="subtitle" done @select="openCardio" />
            </List>
        </Card>
    </section>
    <Card v-else-if="skipped" padding="none" class="overflow-hidden">
        <List>
            <SessionStepRow :name="name" :subtitle="subtitle" skipped @select="openCardio" />
        </List>
    </Card>
    <section v-else-if="current" class="flex flex-col gap-2" aria-label="Up next">
        <h3 class="m-0 text-xs font-semibold uppercase tracking-wide text-accent">Up next</h3>
        <Card padding="none" class="overflow-hidden ring-2 ring-accent">
            <List>
                <SessionStepRow :name="name" :subtitle="subtitle" featured @select="openCardio" />
            </List>
        </Card>
    </section>
    <Card v-else padding="none" class="overflow-hidden">
        <List>
            <SessionStepRow :name="name" :subtitle="subtitle" @select="openCardio" />
        </List>
    </Card>
</template>
