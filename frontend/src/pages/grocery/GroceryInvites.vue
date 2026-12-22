<script setup lang="ts">
import { ref } from "vue";
import { ShoppingBasket } from "lucide-vue-next";
import { useAcceptGroceryInvite, useDeclineGroceryInvite } from "~/api/sharing/mutations";
import type { Grocery, GroceryList } from "~/api/sharing/types";
import { getApiErrorMessage } from "~/api/httpError";
import { toast } from "~/composables/toast/useToast";
import { currentUserId } from "~/utils/userStorage";
import { Button, Card } from "~/shared/ui";

const props = defineProps<{ membership: Grocery }>();

const accept = useAcceptGroceryInvite();
const decline = useDeclineGroceryInvite();
const busy = ref<{ list: number; joining: boolean } | null>(null);

function inviter(l: GroceryList): string {
    const mine = l.members.find((m) => m.user_id === currentUserId.value);
    return l.members.find((m) => m.user_id === mine?.invited_by)?.username ?? "Someone";
}

function detail(l: GroceryList): string {
    const names = l.members.filter((m) => m.status === "accepted").map((m) => m.username);
    const moving = props.membership.list ? " Joining moves you out of your current list." : "";
    return `With ${names.join(", ")}. Everyone sees and ticks off one list.${moving}`;
}

async function respond(l: GroceryList, joining: boolean) {
    busy.value = { list: l.id, joining };
    try {
        if (joining) await accept.mutateAsync(l.id);
        else await decline.mutateAsync(l.id);
    } catch (err) {
        toast.push(getApiErrorMessage(err, joining ? "Couldn't join the list" : "Couldn't decline the invite"), "error");
    } finally {
        busy.value = null;
    }
}
</script>

<template>
    <Card v-for="l in membership.invites" :key="l.id" padding="sm" role="region" :aria-label="`Grocery list invite from ${inviter(l)}`">
        <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div class="flex min-w-0 items-start gap-3">
                <ShoppingBasket aria-hidden="true" class="mt-0.5 size-5 shrink-0 text-accent" />
                <div class="flex min-w-0 flex-col">
                    <span class="font-medium text-fg">{{ inviter(l) }} invited you to share a grocery list</span>
                    <span class="text-sm text-fg-muted">{{ detail(l) }}</span>
                </div>
            </div>
            <div class="flex shrink-0 justify-end gap-2">
                <Button
                    variant="ghost"
                    :disabled="busy?.list === l.id"
                    :loading="busy?.list === l.id && !busy.joining"
                    @click="respond(l, false)"
                >
                    Decline
                </Button>
                <Button
                    variant="primary"
                    :disabled="busy?.list === l.id"
                    :loading="busy?.list === l.id && busy.joining"
                    @click="respond(l, true)"
                >
                    Join
                </Button>
            </div>
        </div>
    </Card>
</template>
