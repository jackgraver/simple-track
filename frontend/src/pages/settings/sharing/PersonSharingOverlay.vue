<script setup lang="ts">
import { CornerDownRight } from "lucide-vue-next";
import { computed, shallowRef } from "vue";
import { useSetGrant } from "~/api/sharing/mutations";
import type { SharingNode, SharingPart } from "~/api/sharing/parts.gen";
import type { Access, GrantChoice, Person } from "~/api/sharing/types";
import { getApiErrorMessage } from "~/api/httpError";
import { hasFeature } from "~/composables/auth/features";
import { toast } from "~/composables/toast/useToast";
import { List, ListRow, Overlay, SegmentedControl } from "~/shared/ui";
import { MODULES, partsOf } from "./grants";

const open = defineModel<boolean>("open", { required: true });
const props = defineProps<{ person: Person | null; grants: ReadonlyMap<SharingNode, Access> }>();

const setGrant = useSetGrant();
interface Change {
    personId: number;
    node: SharingNode;
    access: GrantChoice;
}
// Changes the server hasn't answered yet, oldest first. The newest one for a part is what shows.
const changes = shallowRef<Change[]>([]);

function requested(node: SharingNode): GrantChoice | undefined {
    const mine = changes.value.filter((c) => c.personId === props.person?.id && c.node === node);
    return mine[mine.length - 1]?.access;
}

type ModuleChoice = "none" | Access;
type PartChoice = "inherit" | "read";

const moduleOptions: { label: string; value: ModuleChoice }[] = [
    { label: "None", value: "none" },
    { label: "Read", value: "read" },
    { label: "Write", value: "write" },
];
const partOptions: { label: string; value: PartChoice }[] = [
    { label: "Same", value: "inherit" },
    { label: "Read", value: "read" },
];

function moduleChoice(node: SharingNode): ModuleChoice {
    const r = requested(node);
    if (r) return r === "inherit" ? "none" : r;
    return props.grants.get(node) ?? "none";
}

function partChoice(node: SharingNode): PartChoice {
    const r = requested(node);
    if (r) return r === "read" ? "read" : "inherit";
    return props.grants.get(node) === "read" ? "read" : "inherit";
}

const rows = computed(() => {
    const person = props.person;
    if (!person) return [];
    // A module that is off for me is only listed while it still has a grant, so it can be removed.
    return MODULES.filter((m) => hasFeature(m.feature) || props.grants.has(m.node)).map((m) => {
        const choice = moduleChoice(m.node);
        let hint: string | undefined;
        if (!hasFeature(m.feature)) hint = "Paused: it's off for you";
        else if (m.feature && !person.features.includes(m.feature)) hint = `Starts once ${person.username} has it on`;
        return {
            module: m,
            choice,
            hint,
            // A part can only narrow its module, so with read there is nothing to choose.
            parts: choice === "write" ? partsOf(m.node).map((p) => ({ part: p, choice: partChoice(p.node) })) : [],
        };
    });
});

async function change(part: SharingPart, access: GrantChoice) {
    const person = props.person;
    if (!person) return;
    const sent: Change = { personId: person.id, node: part.node, access };
    changes.value = [...changes.value, sent];
    try {
        await setGrant.mutateAsync({ granteeId: person.id, node: part.node, access });
    } catch (err) {
        toast.push(getApiErrorMessage(err, `Couldn't change ${part.label}`), "error");
    } finally {
        changes.value = changes.value.filter((c) => c !== sent);
    }
}

const onModule = (part: SharingPart, v: ModuleChoice) => change(part, v === "none" ? "inherit" : v);
</script>

<template>
    <Overlay
        v-model:open="open"
        :title="person ? `Share with ${person.username}` : 'Share'"
        description="Read lets them see it. Write also lets them log and change it."
    >
        <List>
            <template v-for="r in rows" :key="r.module.node">
                <ListRow :pending="requested(r.module.node) !== undefined">
                    <span class="font-medium">{{ r.module.label }}</span>
                    <template v-if="r.hint" #subtitle>{{ r.hint }}</template>
                    <template #end>
                        <SegmentedControl
                            class="w-40"
                            size="sm"
                            :label="`${r.module.label} for ${person?.username}`"
                            :options="moduleOptions"
                            :model-value="r.choice"
                            @update:model-value="(v) => onModule(r.module, v)"
                        />
                    </template>
                </ListRow>
                <ListRow v-for="p in r.parts" :key="p.part.node" :pending="requested(p.part.node) !== undefined">
                    <template #leading><CornerDownRight aria-hidden="true" class="size-4" /></template>
                    <span class="text-fg-muted">{{ p.part.label }}</span>
                    <template #end>
                        <SegmentedControl
                            class="w-28"
                            size="sm"
                            :label="`${p.part.label} for ${person?.username}`"
                            :options="partOptions"
                            :model-value="p.choice"
                            @update:model-value="(v) => change(p.part, v)"
                        />
                    </template>
                </ListRow>
            </template>
        </List>
    </Overlay>
</template>
