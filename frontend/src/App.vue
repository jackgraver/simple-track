<script setup lang="ts">
import { computed, provide } from "vue";
import { useRoute } from "vue-router";
import ToastContainer from "./composables/toast/ToastContainer.vue";
import DialogContainer from "./composables/dialog/DialogContainer.vue";
import { isAuthenticated } from "./composables/auth/session";
// Breadcrumbs (./shared/Breadcrumbs.vue) are kept but not displayed for now.
import SideNav from "./shared/nav/SideNav.vue";
import MobileHeader from "./shared/nav/mobile/MobileHeader.vue";
import MobileNavButtons from "./shared/nav/mobile/MobileNavButtons.vue";
import MobileDrawer from "./shared/nav/mobile/MobileDrawer.vue";
import { useDrawerGesture } from "./shared/nav/mobile/useDrawerGesture";
import { MotionConfig, pageLeadingKey, pageTitle, useIsDesktop } from "./shared/ui";

const route = useRoute();
useDrawerGesture(useIsDesktop());

// Public pages (the setup link) stand alone even when someone is signed in on this device.
const showNav = computed(() => isAuthenticated.value && route.meta.public !== true);
// Focus pages (e.g. exercise logging) bring their own header, so the mobile top bar
// (which holds the menu button for the nav drawer) is dropped there.
const showMobileHeader = computed(
    () => showNav.value && route.matched.length > 0 && route.meta.focus !== true && !pageTitle.value,
);
// Nothing until the first route resolves, so the bar doesn't flash before a page header replaces it.
// Page headers carry the menu/back buttons on mobile, so the title and its actions share their row.
provide(pageLeadingKey, MobileNavButtons);
const wide = computed(() => route.meta.wide === true);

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
                        showNav ? 'max-lg:mx-auto max-lg:max-w-6xl max-lg:px-4 lg:app-content lg:pt-4' : 'mx-auto max-w-6xl px-4 lg:px-8',
                        showNav && wide ? 'lg:app-content-wide' : '',
                    ]"
                >
                    <MobileHeader v-if="showMobileHeader" class="lg:hidden" />
                    <RouterView />
                </div>
            </main>
        </div>
        <MobileDrawer v-if="showNav" />
        <ToastContainer />
        <DialogContainer />
    </MotionConfig>
</template>
