<script setup lang="ts">
// Picks the avatar colour from a popover beside the avatar. The sidebar and this avatar follow every
// drag at once (profileColor is the shared state); the server save is debounced and flushed on close,
// and a failed save puts back the last colour the server accepted.
import { onBeforeUnmount, ref, watch } from "vue";
import { useUpdateProfileColor } from "~/api/account/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { profileColor, username } from "~/composables/auth/session";
import { toast } from "~/composables/toast/useToast";
import { Avatar, ColorPicker, Popover } from "~/shared/ui";
import { PROFILE_COLOURS } from "./profileColours.gen";

const open = defineModel<boolean>("open", { default: false });

const SAVE_DELAY_MS = 400;
const updateProfileColor = useUpdateProfileColor();
const saving = ref(false);
let saved = profileColor.value;
let timer: ReturnType<typeof setTimeout> | undefined;

watch(open, (isOpen) => {
    if (isOpen) saved = profileColor.value;
    else void flush();
});

// Each drag event lands here; only the last one within the delay is sent.
watch(profileColor, () => {
    if (!open.value) return;
    clearTimeout(timer);
    timer = setTimeout(() => void flush(), SAVE_DELAY_MS);
});

async function flush() {
    clearTimeout(timer);
    timer = undefined;
    const color = profileColor.value;
    if (!color || color === saved) return;
    saving.value = true;
    try {
        await updateProfileColor.mutateAsync(color);
        saved = color;
    } catch (err) {
        // Put back the last colour the server accepted, unless the user has picked again since.
        if (profileColor.value === color) profileColor.value = saved;
        toast.push(getApiErrorMessage(err, "Couldn't save the profile colour"), "error");
    } finally {
        saving.value = false;
    }
}

onBeforeUnmount(() => void flush());
</script>

<template>
    <Popover v-model:open="open" :trigger-label="`Change profile colour for ${username ?? ''}`" side="right" align="start">
        <template #trigger>
            <Avatar :name="username ?? ''" :color="profileColor || null" size="lg" />
        </template>
        <div class="flex w-56 flex-col gap-3">
            <fieldset class="grid grid-cols-4">
                <legend class="sr-only">Profile colour</legend>
                <label
                    v-for="c in PROFILE_COLOURS"
                    :key="c.value"
                    :title="c.name"
                    class="group relative flex min-h-touch cursor-pointer items-center justify-center"
                >
                    <!-- eslint-disable-next-line vue/no-restricted-html-elements -- sr-only native radio per colour (radio-card pattern, PRIMITIVES.md) -->
                    <input v-model="profileColor" type="radio" name="profile-color" class="sr-only" :value="c.value" />
                    <span
                        aria-hidden="true"
                        class="size-8 rounded-full ring-offset-2 ring-offset-surface group-has-checked:ring-2 group-has-checked:ring-fg group-has-focus-visible:outline-2 group-has-focus-visible:outline-offset-4 group-has-focus-visible:outline-accent"
                        :style="{ backgroundColor: c.value }"
                    />
                    <span class="sr-only">{{ c.name }}</span>
                </label>
            </fieldset>
            <ColorPicker v-model="profileColor" />
        </div>
        <span class="sr-only" role="status">{{ saving ? "Saving colour" : "" }}</span>
    </Popover>
</template>
