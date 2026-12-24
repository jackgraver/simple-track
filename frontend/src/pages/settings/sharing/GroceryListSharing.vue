<script setup lang="ts">
import { ShoppingBasket } from "lucide-vue-next";
import { computed, ref } from "vue";
import {
    useAcceptGroceryInvite,
    useCancelGroceryInvite,
    useDeclineGroceryInvite,
    useInviteToGrocery,
    useLeaveGrocery,
} from "~/api/sharing/mutations";
import { useGroceryMembership } from "~/api/sharing/queries";
import type { GroceryList, GroceryMember, Person } from "~/api/sharing/types";
import { getApiErrorMessage } from "~/api/httpError";
import { username as me } from "~/composables/auth/session";
import { dialogManager } from "~/composables/dialog/useDialog";
import { toast } from "~/composables/toast/useToast";
import {
    Avatar,
    Badge,
    Button,
    Card,
    EmptyState,
    ErrorState,
    List,
    ListRow,
    Select,
    SkeletonList,
    useDelayedFlag,
} from "~/shared/ui";

const props = defineProps<{ people: Person[] }>();

const membership = useGroceryMembership();
const showSkeleton = useDelayedFlag(membership.isPending);
const list = computed(() => membership.data.value?.list ?? null);
const invites = computed(() => membership.data.value?.invites ?? []);

const invite = useInviteToGrocery();
const accept = useAcceptGroceryInvite();
const decline = useDeclineGroceryInvite();
const cancel = useCancelGroceryInvite();
const leave = useLeaveGrocery();

const inviteeId = ref<number | "">("");
const busyList = ref<number | null>(null);
const busyMember = ref<number | null>(null);

const candidates = computed(() => {
    const taken = new Set(list.value?.members.map((m) => m.user_id));
    return props.people
        .filter((p) => !taken.has(p.id) && p.features.includes("diet"))
        .map((p) => ({ label: p.username, value: p.id }));
});

const isMe = (m: GroceryMember) => m.username === me.value;
const memberName = (m: GroceryMember) => (isMe(m) ? `${m.username} (you)` : m.username);

function inviter(l: GroceryList): string {
    const mine = l.members.find(isMe);
    return l.members.find((m) => m.user_id === mine?.invited_by)?.username ?? "Someone";
}

function others(l: GroceryList): string {
    return l.members
        .filter((m) => m.status === "accepted")
        .map((m) => m.username)
        .join(", ");
}

const inviteLine = (l: GroceryList) => `${inviter(l)} invited you. In it: ${others(l)}.`;
const acceptNote = computed(() => (list.value ? "Joining moves you out of your current list." : ""));

async function run(action: () => Promise<unknown>, failure: string) {
    try {
        await action();
    } catch (err) {
        toast.push(getApiErrorMessage(err, failure), "error");
    }
}

async function sendInvite() {
    const id = inviteeId.value;
    if (id === "") return;
    await run(async () => {
        await invite.mutateAsync(id);
        inviteeId.value = "";
    }, "Couldn't send the invite");
}

async function onInvite(l: GroceryList, accepting: boolean) {
    busyList.value = l.id;
    if (accepting) await run(() => accept.mutateAsync(l.id), "Couldn't join the list");
    else await run(() => decline.mutateAsync(l.id), "Couldn't decline the invite");
    busyList.value = null;
}

async function cancelInvite(m: GroceryMember) {
    busyMember.value = m.user_id;
    await run(() => cancel.mutateAsync(m.user_id), "Couldn't cancel the invite");
    busyMember.value = null;
}

async function leaveList() {
    const ok = await dialogManager.confirm({
        title: "Leave the shared grocery list?",
        message: "The items you added go with you; the others keep theirs.",
        confirmText: "Leave",
        tone: "danger",
    });
    if (ok) await run(() => leave.mutateAsync(), "Couldn't leave the list");
}
</script>

<template>
    <div class="flex flex-col gap-3">
        <Card v-if="showSkeleton" padding="none"><SkeletonList :rows="2" /></Card>
        <Card v-else-if="membership.isLoadingError.value" padding="none">
            <ErrorState :error="membership.error.value" compact @retry="membership.refetch()" />
        </Card>
        <template v-else-if="membership.data.value">
            <Card v-for="l in invites" :key="l.id">
                <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                    <div class="flex min-w-0 flex-col">
                        <span class="font-medium text-fg">Invite to a shared grocery list</span>
                        <span class="text-sm text-fg-muted">{{ inviteLine(l) }} {{ acceptNote }}</span>
                    </div>
                    <div class="flex shrink-0 gap-2">
                        <Button variant="ghost" :disabled="busyList !== null" @click="onInvite(l, false)">Decline</Button>
                        <Button
                            variant="secondary"
                            :disabled="busyList !== null"
                            :loading="busyList === l.id && accept.isPending.value"
                            @click="onInvite(l, true)"
                        >
                            Join
                        </Button>
                    </div>
                </div>
            </Card>

            <Card padding="none">
                <List v-if="list">
                    <ListRow v-for="m in list.members" :key="m.user_id" :pending="busyMember === m.user_id">
                        <template #leading><Avatar :name="m.username" :color="m.profile_color" size="sm" /></template>
                        {{ memberName(m) }}
                        <template v-if="m.status === 'pending'" #trailing><Badge>Invited</Badge></template>
                        <template v-if="m.status === 'pending'" #end>
                            <Button size="sm" variant="ghost" :disabled="busyMember !== null" @click="cancelInvite(m)">Cancel</Button>
                        </template>
                    </ListRow>
                </List>
                <EmptyState
                    v-else
                    :icon="ShoppingBasket"
                    title="Your grocery list is yours alone"
                    description="Invite someone and, once they join, you both see and tick off one list."
                />
                <form class="flex gap-2 border-t border-line p-3 lg:px-4" @submit.prevent="sendInvite">
                    <Select
                        v-model="inviteeId"
                        class="min-w-0 flex-1"
                        aria-label="Person to invite"
                        :placeholder="candidates.length ? 'Invite someone…' : 'No one else to invite'"
                        :disabled="!candidates.length"
                        :options="candidates"
                    />
                    <Button type="submit" variant="secondary" :disabled="inviteeId === ''" :loading="invite.isPending.value">
                        Invite
                    </Button>
                </form>
            </Card>
            <div v-if="list" class="flex justify-end">
                <Button variant="danger" :loading="leave.isPending.value" @click="leaveList">Leave list</Button>
            </div>
        </template>
    </div>
</template>
