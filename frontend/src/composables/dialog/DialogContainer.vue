<script setup lang="ts">
import { computed, shallowRef, watch } from "vue";
import { dialogManager } from "~/composables/dialog/useDialog";
import OwnerScope from "~/shared/sharing/OwnerScope.vue";
import { Button, Overlay } from "~/shared/ui";

// Renders the one dialog `dialogManager` holds. The API is unchanged; this is only the presentation.
// `shown` keeps the last dialog mounted while Overlay plays its exit animation.
const shown = shallowRef(dialogManager.dialog.value);
watch(
    () => dialogManager.dialog.value,
    (d) => {
        if (d) shown.value = d;
    },
);

const open = computed({
    get: () => !!dialogManager.dialog.value,
    set: (v) => {
        if (!v) dialogManager.cancel();
    },
});
</script>

<template>
    <Overlay
        v-if="shown"
        v-model:open="open"
        :title="shown.options.title || ''"
        :description="shown.type === 'confirm' ? shown.options.message : undefined"
        :presentation="shown.type === 'custom' ? shown.options.presentation : undefined"
        :size="shown.type === 'custom' && shown.options.wide ? 'lg' : 'md'"
        :button-align="shown.type === 'confirm' ? shown.options.buttonAlign : undefined"
    >
        <!-- A conditional slot, not a v-if inside the default slot: otherwise Overlay always sees a body and renders an empty one. -->
        <template v-if="shown.type === 'custom'" #default>
            <OwnerScope :key="shown.scope.owner ?? ''" :scope="shown.scope">
                <component
                    :is="shown.options.component"
                    v-bind="{
                        ...(shown.options.componentProps ?? {}),
                        onResolve: dialogManager.resolve,
                        onCancel: dialogManager.cancel,
                    }"
                />
            </OwnerScope>
        </template>
        <template v-if="shown.type === 'confirm'" #footer>
            <Button variant="secondary" @click="dialogManager.resolve(false)">
                {{ shown.options.cancelText || "Cancel" }}
            </Button>
            <Button :variant="shown.options.tone === 'danger' ? 'danger-solid' : 'primary'" @click="dialogManager.resolve(true)">
                {{ shown.options.confirmText || "Confirm" }}
            </Button>
        </template>
    </Overlay>
</template>
