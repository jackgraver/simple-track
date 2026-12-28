<script setup lang="ts">
import { getApiErrorMessage } from '~/api/httpError';
import { computed, ref, watch } from 'vue';
import { Button, Card, ErrorState, Page, Skeleton, useDelayedFlag, useSavedFlash } from '~/shared/ui';
import { useProfile } from '~/api/tracking/queries';
import { useSaveProfile } from '~/api/tracking/mutations';
import { toast } from '~/composables/toast/useToast';
import BodyProfileForm from './BodyProfileForm.vue';

const { data: profileRow, isPending, isError, error, refetch } = useProfile();
const showSkeleton = useDelayedFlag(isPending);
const saveMutation = useSaveProfile();
const saved = useSavedFlash();
const heightIn = ref(70);
const age = ref(30);
const sex = ref<'male' | 'female'>('male');
watch(
    profileRow,
    (p) => {
        if (!p) return;
        heightIn.value = p.height_in;
        age.value = p.age;
        sex.value = p.sex;
    },
    { immediate: true },
);
const profileValid = computed(() => heightIn.value > 0 && age.value > 0);
const saving = computed(() => saveMutation.isPending.value);
async function save() {
    if (!profileValid.value) return;
    try {
        await saveMutation.mutateAsync({
            height_in: heightIn.value,
            age: age.value,
            sex: sex.value,
            // Keep the level chosen on /diet/targets; this form doesn't edit it.
            activity_level: profileRow.value?.activity_level,
        });
        saved.flash('Profile saved');
    } catch (err: unknown) {
        toast.push(getApiErrorMessage(err, 'Could not save profile'), 'error');
    }
}
</script>

<template>
    <Page title="Body profile" class="max-w-md pb-8">
        <section class="flex flex-col gap-3">
            <p class="m-0 text-sm text-fg-muted">
                Used for TDEE estimates on macro targets. Weight comes from your latest weight log.
            </p>
            <ErrorState v-if="isError" :error="error" title="Couldn't load your profile" @retry="refetch()" />
            <div v-else-if="isPending" class="flex flex-col gap-3">
                <template v-if="showSkeleton">
                    <Skeleton shape="block" height="2.75rem" />
                    <Skeleton shape="block" height="2.75rem" />
                    <Skeleton shape="block" height="2.75rem" />
                </template>
            </div>
            <form v-else class="flex flex-col gap-4" @submit.prevent="save">
                <Card>
                    <BodyProfileForm
                        :height-in="heightIn"
                        :age="age"
                        :sex="sex"
                        @update:height-in="heightIn = $event"
                        @update:age="age = $event"
                        @update:sex="sex = $event"
                    />
                </Card>
                <Button type="submit" variant="primary" size="lg" block :loading="saving" :done="saved.isSaved()" :disabled="!profileValid">
                    {{ saved.isSaved() ? 'Profile saved' : 'Save profile' }}
                </Button>
            </form>
        </section>
    </Page>
</template>
