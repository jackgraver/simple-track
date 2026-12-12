<script setup lang="ts">
// Admin: which features one user has. Each feature follows the app default unless set On or Off
// for this user; only those two are stored, so a later change to a default still reaches users
// left on Default. The server enforces the result on every request.
import { computed, ref } from "vue";
import type { AdminUser, FeatureInfo, FeatureSetting } from "~/api/account/types";
import { featureOn, featureSetting } from "./features";
import { useSetUserFeature } from "~/api/account/mutations";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { List, ListRow, Overlay, SegmentedControl } from "~/shared/ui";

const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ user: AdminUser | null; features: FeatureInfo[] }>();

const setFeature = useSetUserFeature();
// The value just chosen per feature, shown until the refreshed user list has it.
const requested = ref<Record<string, FeatureSetting>>({});

const options: { label: string; value: FeatureSetting }[] = [
    { label: "Default", value: "default" },
    { label: "On", value: "on" },
    { label: "Off", value: "off" },
];

const rows = computed(() => {
    const user = props.user;
    if (!user) return [];
    return props.features.map((f) => ({
        feature: f,
        setting: requested.value[f.key] ?? featureSetting(user, f.key),
        on: featureOn({ ...user, feature_overrides: overridesWith(user, f.key) }, f),
    }));
});

function overridesWith(user: AdminUser, key: string): Record<string, boolean> {
    const pending = requested.value[key];
    const out = { ...user.feature_overrides };
    if (pending === undefined) return out;
    if (pending === "default") delete out[key];
    else out[key] = pending === "on";
    return out;
}

async function change(feature: FeatureInfo, value: FeatureSetting) {
    const user = props.user;
    if (!user) return;
    requested.value = { ...requested.value, [feature.key]: value };
    try {
        await setFeature.mutateAsync({ id: user.id, feature: feature.key, value });
    } catch (err) {
        toast.push(getApiErrorMessage(err, `Couldn't change ${feature.label}`), "error");
    } finally {
        const { [feature.key]: _done, ...rest } = requested.value;
        requested.value = rest;
    }
}

function subtitle(f: FeatureInfo, on: boolean, setting: FeatureSetting): string {
    const now = on ? "On" : "Off";
    return setting === "default" ? `${now}: follows the default` : `${now} for this user (default is ${f.default ? "on" : "off"})`;
}
</script>

<template>
    <Overlay
        v-model:open="open"
        :title="user ? `Features for ${user.username}` : 'Features'"
        description="Default follows the app's setting, so it changes when the default does. On and Off stick. Gym is always on."
    >
        <List>
            <ListRow v-for="r in rows" :key="r.feature.key" :pending="r.feature.key in requested">
                <span class="font-medium">{{ r.feature.label }}</span>
                <template #subtitle>{{ subtitle(r.feature, r.on, r.setting) }}</template>
                <template #end>
                    <SegmentedControl
                        class="w-48"
                        size="sm"
                        :label="`${r.feature.label} for ${user?.username}`"
                        :options="options"
                        :model-value="r.setting"
                        @update:model-value="(v) => change(r.feature, v)"
                    />
                </template>
            </ListRow>
        </List>
    </Overlay>
</template>
