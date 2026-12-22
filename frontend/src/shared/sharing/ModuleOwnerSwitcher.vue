<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { SHARING_PARTS } from "~/api/sharing/parts.gen";
import { profileColor, username } from "~/composables/auth/session";
import { switcherCountKey, useOwnerScope, useSharers, useSwitcherShown } from "~/composables/sharing/owners";
import { selectOwner } from "~/composables/sharing/selection";
import { PersonSwitcher, type SwitcherPerson } from "~/shared/ui";

/** Switches whose data the page's module shows. Renders nothing until someone shares it with you (`useSwitcherShown`). */
const scope = useOwnerScope();
const route = useRoute();
const router = useRouter();
const sharers = useSharers(() => scope.module);

const people = computed<SwitcherPerson[]>(() => [
    { id: null, name: username.value ?? "You", color: profileColor.value || null },
    ...sharers.value.map((p) => ({ id: p.id, name: p.username, color: p.profile_color || null })),
]);
const subject = computed(() => (SHARING_PARTS.find((p) => p.node === scope.module)?.label ?? "data").toLowerCase());

// Query keys naming one of the shown person's rows (an open media item, a program): not the next person's.
const ROW_QUERY = ["item", "place", "program"];

async function show(id: number | null) {
    if (!scope.module) return;
    if (ROW_QUERY.some((k) => k in route.query)) {
        await router.replace({ query: Object.fromEntries(Object.entries(route.query).filter(([k]) => !ROW_QUERY.includes(k))) });
    }
    selectOwner(scope.module, id);
}
const owner = computed({ get: () => scope.owner, set: (id: number | null) => void show(id) });
const shown = useSwitcherShown();

const count = inject(switcherCountKey, undefined);
onMounted(() => count && count.value++);
onBeforeUnmount(() => count && count.value--);
</script>

<template>
    <PersonSwitcher v-if="shown" v-model="owner" :people="people" :subject="subject" />
</template>
