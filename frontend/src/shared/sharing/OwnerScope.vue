<script setup lang="ts">
import { VUE_QUERY_CLIENT } from "@tanstack/vue-query";
import { onBeforeUnmount, provide } from "vue";
import { clientFor } from "~/api/queryClient";
import { ownerScopeKey, setActiveOwnerScope, type OwnerScope } from "~/composables/sharing/owners";
import { selectedOwner, type ShareModule } from "~/composables/sharing/selection";

/**
 * Everything inside reads and writes one person's data: the owner picked for `module`, or the given
 * `scope` (a dialog keeps its opener's). Its queries and mutations get that person's cache, so they
 * send X-Owner as them. The owner is fixed while mounted: the parent keys this by owner, so
 * switching person remounts the page instead of mixing two people's state.
 */
const props = defineProps<{ module?: ShareModule; scope?: OwnerScope }>();

const scope: OwnerScope = props.scope ?? { module: props.module, owner: selectedOwner(props.module) };
provide(VUE_QUERY_CLIENT, clientFor(scope.owner));
provide(ownerScopeKey, scope);
if (!props.scope) onBeforeUnmount(setActiveOwnerScope(scope));
</script>

<template>
    <slot />
</template>
