import type { RouteRecordRaw } from "vue-router";
import type { FeatureKey } from "~/composables/auth/features";
import { dietQueries } from "~/api/diet/queries";
import { mediaQueries } from "~/api/media/queries";
import { moneyQueries } from "~/api/money/queries";
import { progressQueries } from "~/api/progress/queries";
import { restaurantQueries } from "~/api/restaurants/queries";
import { timeQueries } from "~/api/time/queries";
import { trackingQueries } from "~/api/tracking/queries";
import { ROLLING_YEAR_ACTIVITY, workoutQueries } from "~/api/workout/queries";
import { offsetToDate } from "~/utils/today";
import { parseDietDayOffsetQuery } from "~/utils/dateUtil";
import { addQuery } from "~/pages/media/add/addQuery";
import type { RouteAccess, ShareModule } from "~/composables/sharing/selection";
import type { RouteQueries } from "./prefetch";

declare module "vue-router" {
    interface RouteMeta {
        breadcrumb?: string;
        /** Mobile top bar (menu, back, breadcrumb) for pages without a Page header. */
        topBar?: boolean;
        /** Route name of this page's parent. Header Back goes there instead of through history. */
        backTo?: string;
        /** Reachable signed out (the setup link page). */
        public?: boolean;
        /** Admin only; others are sent home (the API refuses them anyway). */
        admin?: boolean;
        /**
         * The feature this page belongs to; users without it are sent home (the API refuses them
         * anyway). Child routes inherit it (vue-router merges meta down the matched records).
         */
        feature?: FeatureKey;
        /** Multi-column workspace: wider desktop content column (`spacing-content-wide`). */
        wide?: boolean;
        /**
         * Full-screen workspace on desktop: the window's height and the width beside the side nav,
         * centred in that space. The page's root takes the leftover height (`lg:flex-1 lg:min-h-0`)
         * and scrolls its own panels. `"width"`: the same width, but the window scrolls.
         */
        fill?: boolean | "width";
        /**
         * Primary queries of this route (`queryOptions` objects built from the target location).
         * Prefetched on nav intent (NavLink) and awaited briefly in `beforeResolve`. Only the matched
         * leaf record's own value is used: child routes do not inherit it.
         */
        queries?: RouteQueries;
        /**
         * The shared module whose data this page shows: it shows the person picked for that module
         * (OwnerScope, docs/ARCHITECTURE.md "Owner in the SPA"). Child routes inherit it.
         */
        share?: ShareModule;
        /**
         * The page is only for changing data: on someone else's it needs write on this part, or can't be
         * used at all ("own"). Without it AccessGate says so instead of showing the page.
         */
        shareNeeds?: RouteAccess;
    }
}

/** Puts a module's routes behind `feature`: it is set once here instead of on every record. */
function featureRoutes(feature: FeatureKey, records: RouteRecordRaw[]): RouteRecordRaw[] {
    return records.map((record) => ({ ...record, meta: { ...record.meta, feature } }) as RouteRecordRaw);
}

/** Every route but /launch, which needs the router (index.ts). */
export const appRoutes: RouteRecordRaw[] = [
    {
        path: "/",
        redirect: { name: "gym" },
    },
    ...featureRoutes("progress", [
        {
            path: "/home",
            name: "home",
            component: () => import("~/pages/home/index.vue"),
            meta: {
                breadcrumb: "Home",
                fill: true,
                queries: () => [progressQueries.phases(), progressQueries.goals(), progressQueries.week("current")],
            },
        },
        {
            path: "/progress/setup",
            name: "progress-setup",
            component: () => import("~/pages/progress/setup/index.vue"),
            meta: { breadcrumb: "Progress setup", backTo: "home" },
        },
        {
            path: "/progress/history",
            name: "progress-history",
            component: () => import("~/pages/progress/history/index.vue"),
            meta: { breadcrumb: "Progress history", backTo: "home" },
        },
    ]),
    ...featureRoutes("time", [
        {
            path: "/time",
            name: "time",
            component: () => import("~/pages/time/index.vue"),
            meta: {
                breadcrumb: "Time",
                wide: true,
                queries: (to) => [timeQueries.categories(), timeQueries.day(offsetToDate(parseDietDayOffsetQuery(to.query.offset)))],
            },
        },
    ]),
    ...featureRoutes("diet", [{
        path: "/diet",
        name: "diet",
        component: () => import("~/pages/diet/index.vue"),
        meta: {
            breadcrumb: "Diet",
            share: "diet",
            fill: true,
            queries: (to) => [dietQueries.day(parseDietDayOffsetQuery(to.query.offset)), trackingQueries.waterSettings()],
        },
        children: [
            {
                path: "log",
                name: "diet-log",
                component: () => import("~/pages/diet/logmeal/logmeal.vue"),
                meta: {
                    breadcrumb: "Log meal",
                    shareNeeds: "diet",
                    wide: true,
                    fill: false,
                    topBar: true,
                    queries: (to) => [dietQueries.day(parseDietDayOffsetQuery(to.query.offset))],
                },
            },
            {
                path: "edit-planned",
                name: "diet-edit-planned",
                component: () => import("~/pages/diet/edit-planned/index.vue"),
                meta: { breadcrumb: "Plan meals", shareNeeds: "diet.plans", fill: true },
            },
            {
                path: "saved-meals",
                name: "diet-saved-meals",
                component: () => import("~/pages/diet/saved-meals/index.vue"),
                meta: { breadcrumb: "Saved meals", wide: false, fill: false, queries: () => [dietQueries.savedMeals()] },
            },
            {
                path: "targets",
                name: "diet-targets",
                component: () => import("~/pages/diet/targets/index.vue"),
                meta: {
                    breadcrumb: "Targets",
                    shareNeeds: "own",
                    wide: false,
                    fill: false,
                    queries: () => [dietQueries.day(0), dietQueries.plans(), trackingQueries.profile(), trackingQueries.weight()],
                },
            },
            {
                path: "foods",
                name: "diet-foods",
                component: () => import("~/pages/diet/foods/index.vue"),
                meta: { breadcrumb: "My foods", shareNeeds: "own", wide: false, fill: false },
            },
            {
                path: "water-presets",
                name: "diet-water-presets",
                component: () => import("~/pages/diet/water-presets/index.vue"),
                meta: {
                    breadcrumb: "Water presets",
                    shareNeeds: "diet.plans",
                    wide: false,
                    fill: false,
                    queries: () => [trackingQueries.waterSettings()],
                },
            },
            {
                path: "restaurants",
                name: "diet-restaurants",
                component: () => import("~/pages/diet/restaurants/index.vue"),
                meta: { breadcrumb: "Restaurants", wide: false, fill: false, queries: () => [restaurantQueries.list()] },
            },
            {
                path: "restaurants/:id(\\d+)",
                name: "diet-restaurant",
                component: () => import("~/pages/diet/restaurants/[id].vue"),
                meta: { breadcrumb: "Restaurant", wide: false, fill: false, backTo: "diet-restaurants" },
            },
        ],
    },
    {
        path: "/grocery",
        name: "grocery",
        component: () => import("~/pages/grocery/index.vue"),
        meta: { breadcrumb: "Grocery", queries: () => [trackingQueries.groceryItems()] },
    }]),
    {
        path: "/gym",
        name: "gym",
        component: () => import("~/pages/gym/index.vue"),
        meta: {
            breadcrumb: "Gym",
            share: "gym",
            // The week strip and heatmap read programs + activity: start them with the day so they
            // don't land after first paint and push the Today card down.
            queries: (to) => [
                workoutQueries.day(offsetToDate(parseDietDayOffsetQuery(to.query.offset))),
                workoutQueries.programs(),
                workoutQueries.activity(ROLLING_YEAR_ACTIVITY),
            ],
        },
        children: [
            {
                path: "plans",
                name: "gym-plans",
                component: () => import("~/pages/gym/plans/index.vue"),
                meta: { breadcrumb: "Plans", queries: () => [workoutQueries.programs()] },
            },
            {
                path: "plans/:id(\\d+)",
                name: "gym-plan-detail",
                component: () => import("~/pages/gym/plans/[id].vue"),
                meta: { breadcrumb: "Plan" },
            },
            {
                path: "plans/:programId(\\d+)/days/:id(\\d+)",
                name: "gym-program-day-detail",
                component: () => import("~/pages/gym/plans/[id].vue"),
                meta: { breadcrumb: "Plan day" },
            },
            {
                path: "logging",
                name: "logging",
                component: () => import("~/pages/gym/logging/index.vue"),
                meta: {
                    breadcrumb: "Logging",
                    shareNeeds: "gym",
                    backTo: "gym",
                    topBar: true,
                    queries: (to) => [workoutQueries.day(offsetToDate(parseDietDayOffsetQuery(to.query.offset)))],
                },
            },
            {
                path: "logging/:id(\\d+)",
                name: "logging-exercise",
                component: () =>
                    import("~/pages/gym/logging/exercise/[id].vue"),
                meta: {
                    breadcrumb: "Exercise",
                    shareNeeds: "gym",
                },
            },
            {
                path: "logging/cardio/:block(\\d+)",
                name: "logging-cardio",
                component: () =>
                    import("~/pages/gym/logging/exercise/[id].vue"),
                meta: { breadcrumb: "Cardio", shareNeeds: "gym" },
            },
            { path: "logging/cardio", redirect: { name: "logging" } },
            { path: "logging/mobility/:slot", redirect: { name: "logging" } },
            {
                path: "progression",
                name: "progression",
                component: () =>
                    import("~/pages/gym/progression/progression.vue"),
                meta: { breadcrumb: "Progression" },
            },
            {
                path: "weight",
                name: "gym-weight",
                component: () => import("~/pages/gym/weight/index.vue"),
                meta: { breadcrumb: "Weight", share: "tracking", queries: () => [trackingQueries.weight()] },
            },
            {
                path: "steps",
                name: "gym-steps",
                component: () => import("~/pages/gym/steps/index.vue"),
                meta: { breadcrumb: "Steps", share: "tracking", queries: () => [trackingQueries.steps()] },
            },
        ],
    },
    ...featureRoutes("finances", [{
        path: "/finances",
        name: "finances",
        component: () => import("~/pages/finances/index.vue"),
        meta: {
            breadcrumb: "Finances",
            share: "finances",
            queries: () => [moneyQueries.accounts(false), moneyQueries.netWorth()],
        },
    },
    {
        path: "/finances/accounts/:id(\\d+)",
        name: "finance-account",
        component: () => import("~/pages/finances/account.vue"),
        meta: { breadcrumb: "Account", share: "finances" },
    },
    {
        path: "/finances/rules",
        name: "finance-rules",
        component: () => import("~/pages/finances/rules.vue"),
        meta: { breadcrumb: "Contribution room", share: "finances" },
    },
    {
        path: "/finances/config",
        redirect: { name: "finance-rules" },
    },
    {
        path: "/finance",
        redirect: { name: "finances" },
    }]),
    ...featureRoutes("media", [{
        path: "/media",
        name: "media",
        component: () => import("~/pages/media/index.vue"),
        meta: {
            breadcrumb: "Media",
            share: "media",
            fill: "width",
            // Same default filters as the page, so the keys match.
            queries: () => [
                mediaQueries.stats(),
                mediaQueries.list({ status: "in_progress", sort: "updated" }),
                mediaQueries.list({ status: "planned", sort: "priority" }),
                mediaQueries.list({ status: "completed", sort: "finished" }),
            ],
        },
    },
    {
        // Old Library links and bookmarks land on the same view in /media's browse mode.
        path: "/media/library",
        redirect: (to) => ({ name: "media", query: { ...to.query, view: typeof to.query.view === "string" ? to.query.view : "all" } }),
    },
    {
        path: "/media/new",
        name: "media-new",
        redirect: (to) => ({ name: "media", query: addQuery(to.query.status, to.query.type) }),
    },
    {
        path: "/media/rank",
        name: "media-rank",
        component: () => import("~/pages/media/rank/index.vue"),
        meta: { breadcrumb: "Rank", share: "media" },
    },
    {
        path: "/media/:id(\\d+)",
        name: "media-detail",
        component: () => import("~/pages/media/[id].vue"),
        meta: { breadcrumb: "Media item", share: "media" },
    }]),
    {
        path: "/auth/signin",
        name: "signin",
        component: () => import("~/pages/auth/signin/index.vue"),
    },
    {
        // One-time link to set or reset a password. Public; the token stays out of saved routes.
        path: "/setup/:token",
        name: "setup",
        component: () => import("~/pages/setup/index.vue"),
        meta: { public: true },
    },
    {
        path: "/settings/account",
        name: "settings-account",
        component: () => import("~/pages/settings/account/index.vue"),
        meta: { breadcrumb: "Account" },
    },
    {
        path: "/settings/users",
        name: "settings-users",
        component: () => import("~/pages/settings/users/index.vue"),
        meta: { breadcrumb: "Users", admin: true },
    },
    {
        path: "/settings/sharing",
        name: "settings-sharing",
        component: () => import("~/pages/settings/sharing/index.vue"),
        meta: { breadcrumb: "Sharing" },
    },
    {
        path: "/settings/profile",
        name: "settings-profile",
        component: () => import("~/pages/settings/profile/index.vue"),
        meta: { breadcrumb: "Body profile" },
    },
    {
        path: "/:pathMatch(.*)*",
        name: "not-found",
        component: () => import("~/pages/not-found/index.vue"),
        meta: { topBar: true },
    },
];
