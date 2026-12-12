import { createRouter, createWebHistory, START_LOCATION } from "vue-router";
import type { RouteRecordRaw } from "vue-router";
import { authStatus, isAdmin } from "~/composables/auth/session";
import { hasFeature } from "~/composables/auth/features";
import { resolveAuthSession } from "~/composables/auth/useAuth";
import { isExpiredLoggingResume, loadLastRoute, saveLastRoute } from "~/utils/lastRoute";
import { queryClient } from "~/api/queryClient";
import { prefetchRoute, warmNavigation } from "./prefetch";
import { appRoutes } from "./routes";

const routes: RouteRecordRaw[] = [
    {
        // The manifest start_url. Resumes the last route, else the default page.
        path: "/launch",
        name: "launch",
        redirect: () => resolveSavedRoute() ?? { name: "gym" },
    },
    ...appRoutes,
];

function isStandalone(): boolean {
    return (
        window.matchMedia("(display-mode: standalone)").matches ||
        (navigator as Navigator & { standalone?: boolean }).standalone === true
    );
}

function resolveSavedRoute(): string | null {
    const entry = loadLastRoute();
    if (!entry) return null;
    const target = router.resolve(entry.path);
    if (!target.name || target.meta.public || target.name === "not-found" || target.name === "signin" || target.name === "launch") {
        return null;
    }
    if (isExpiredLoggingResume(entry)) return router.resolve({ name: "gym" }).fullPath;
    return target.fullPath;
}

export const router = createRouter({
    history: createWebHistory(),
    routes,
    scrollBehavior(to, from, savedPosition) {
        if (savedPosition) return savedPosition;
        if (to.path === from.path) return false;
        return { top: 0, left: 0, behavior: "instant" };
    },
});

router.beforeEach(async (to, from) => {
    // iOS may launch an installed PWA at the URL it was added from rather than
    // the manifest start_url. Resume the last route on the first navigation of
    // any standalone launch, whatever path it lands on. The saved route is the
    // last page visited, so this matches what a plain reload would show.
    if (from === START_LOCATION && to.name !== "launch" && isStandalone()) {
        // The saved route is per user, so who is signed in must be known first.
        if (authStatus.value === "unknown") await resolveAuthSession();
        const saved = resolveSavedRoute();
        if (saved && saved !== to.fullPath) return saved;
    }
    if (to.meta.public) return true;
    if (to.name === "signin") {
        if (authStatus.value === "unknown") await resolveAuthSession();
        if (authStatus.value === "authenticated") {
            return { name: "gym" };
        }
        return true;
    }
    if (authStatus.value === "unknown") await resolveAuthSession();
    if (authStatus.value !== "authenticated") {
        return { name: "signin", query: { redirect: to.fullPath } };
    }
    if (to.meta.admin && !isAdmin.value) return { name: "gym" };
    // Gym is core, so it is always a safe place to send a user without the page's feature.
    if (!hasFeature(to.meta.feature)) return { name: "gym" };
    // App start: begin the landing page's queries while its component chunk loads (redirects are
    // already applied here, so `/` warms the gym day and `/media` warms nothing day-related).
    if (from === START_LOCATION) prefetchRoute(queryClient, to);
    return true;
});

// Warm the target's primary queries, waiting at most NAV_BUDGET_MS so a slow network never blocks
// navigation: the page renders from cache if ready and otherwise shows its own cold-load state.
// Only for authenticated targets (the auth guard above has already redirected otherwise).
router.beforeResolve((to, from) => warmNavigation(queryClient, to, from));

router.afterEach((to, _from, failure) => {
    if (failure || to.meta.public || to.name === "signin" || to.name === "not-found" || to.name === "launch") return;
    saveLastRoute(to.fullPath);
});
