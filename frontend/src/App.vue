<script setup lang="ts">
import { computed, provide } from "vue";
import { useRoute } from "vue-router";
import ToastContainer from "./composables/toast/ToastContainer.vue";
import DialogContainer from "./composables/dialog/DialogContainer.vue";
import { useLiveSync } from "./api/liveSync";
import { useOutboxReplayer } from "./api/outboxReplay";
// Registers the durable set writes, so a reload replays queued sets before the gym chunk loads.
import "./api/workout/mutations/sets";
import { isAuthenticated } from "./composables/auth/session";
import { useOwnerFallback } from "./composables/sharing/owners";
import { useUploadDeviceWaterSettings } from "./composables/water/useUploadDeviceWaterSettings";
import { selectedOwner } from "./composables/sharing/selection";
import AccessGate from "./shared/sharing/AccessGate.vue";
import OwnerScope from "./shared/sharing/OwnerScope.vue";
// Breadcrumbs (./shared/Breadcrumbs.vue) are kept but not displayed for now.
import SideNav from "./shared/nav/SideNav.vue";
import MobileHeader from "./shared/nav/mobile/MobileHeader.vue";
import MobileNavButtons from "./shared/nav/mobile/MobileNavButtons.vue";
import MobileDrawer from "./shared/nav/mobile/MobileDrawer.vue";
import { useDrawerGesture } from "./shared/nav/mobile/useDrawerGesture";
import { Announcer, MotionConfig, pageLeadingKey, useIsDesktop } from "./shared/ui";

const route = useRoute();
useDrawerGesture(useIsDesktop());
useOutboxReplayer();
useLiveSync();
useOwnerFallback();
useUploadDeviceWaterSettings();

const ownerScopeKey = computed(() => `${route.meta.share ?? ""}:${selectedOwner(route.meta.share) ?? ""}`);

// Public pages (the setup link) stand alone even when someone is signed in on this device.
const showNav = computed(() => isAuthenticated.value && route.meta.public !== true);
const showMobileHeader = computed(() => showNav.value && route.meta.topBar === true);
provide(pageLeadingKey, MobileNavButtons);
const desktopLayout = computed(() => {
    if (route.meta.fill === true) return "lg:app-content-fill";
    if (route.meta.fill === "width") return "lg:app-content-fill-width";
    return route.meta.wide === true ? "lg:app-content lg:app-content-wide" : "lg:app-content";
});

</script>

<template>
    <!-- JS animations (motion-v) follow the OS reduced-motion setting, like the CSS ones. -->
    <MotionConfig reduced-motion="user">
        <!-- Solid cover behind the iOS status bar / Dynamic Island so scrolled content doesn't show through. -->
        <div class="pointer-events-none fixed inset-x-0 top-0 z-nav h-safe-top bg-canvas" aria-hidden="true"></div>
        <div class="min-h-dvh w-full">
            <SideNav v-if="showNav" class="max-lg:hidden" />
            <main class="w-full overflow-x-clip">
                <div
                    class="flex w-full flex-col items-stretch"
                    :class="[
                        showNav ? ['max-lg:mx-auto max-lg:max-w-6xl max-lg:px-4', desktopLayout] : 'mx-auto max-w-6xl px-4 lg:px-8',
                    ]"
                >
                    <MobileHeader v-if="showMobileHeader" class="lg:hidden" />
                    <OwnerScope :key="ownerScopeKey" :module="route.meta.share">
                        <AccessGate :needs="route.meta.shareNeeds">
                            <RouterView />
                        </AccessGate>
                    </OwnerScope>
                </div>
            </main>
        </div>
        <MobileDrawer v-if="showNav" />
        <ToastContainer />
        <Announcer />
        <DialogContainer />
    </MotionConfig>
</template>
