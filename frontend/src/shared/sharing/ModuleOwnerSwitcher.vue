<script setup lang="ts">
import { computed } from "vue";
import { SHARING_PARTS } from "~/api/sharing/parts.gen";
import { profileColor, username } from "~/composables/auth/session";
import { useOwnerScope, useSharers, useSwitcherShown } from "~/composables/sharing/owners";
import { selectOwner } from "~/composables/sharing/selection";
import { PersonSwitcher, type SwitcherPerson } from "~/shared/ui";

/** Switches whose data the page's module shows. Renders nothing until someone shares it with you (`useSwitcherShown`). */
const scope = useOwnerScope();
const sharers = useSharers(() => scope.module);

const people = computed<SwitcherPerson[]>(() => [
    { id: null, name: username.value ?? "You", color: profileColor.value || null },
    ...sharers.value.map((p) => ({ id: p.id, name: p.username, color: p.profile_color || null })),
]);
const subject = computed(() => (SHARING_PARTS.find((p) => p.node === scope.module)?.label ?? "data").toLowerCase());

const owner = computed({
    get: () => scope.owner,
    set: (id: number | null) => {
        if (scope.module) selectOwner(scope.module, id);
    },
});
const shown = useSwitcherShown();
</script>

<template>
    <PersonSwitcher v-if="shown" v-model="owner" :people="people" :subject="subject" />
</template>
