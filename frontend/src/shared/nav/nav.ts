import type { Component } from "vue";
import type { RouteLocationNormalizedLoaded, RouteLocationRaw } from "vue-router";
import { Clapperboard, Clock, Dumbbell, House, Utensils, Wallet } from "lucide-vue-next";

export type NavItem = {
    /** Short name: the mobile header title. */
    label: string;
    /** Longer, action-first wording shown in the nav tree. Falls back to `label`. */
    description?: string;
    /** Route name this item links to. */
    to: string;
    /** Carry the `?offset=` day selection across when navigating. */
    keepOffset?: boolean;
    /** Extra route names that should highlight this item (detail pages etc). */
    alsoActiveOn?: string[];
};

export type NavGroup = {
    key: string;
    label: string;
    icon: Component;
    items: NavItem[];
};

export const navGroups: NavGroup[] = [
    {
        key: "home",
        label: "Home",
        icon: House,
        items: [
            {
                label: "Home",
                to: "home",
                alsoActiveOn: ["progress-setup", "progress-history"],
            },
        ],
    },
    {
        key: "fitness",
        label: "Fitness",
        icon: Dumbbell,
        items: [
            {
                label: "Today",
                to: "gym",
                keepOffset: true,
                alsoActiveOn: [
                    "logging",
                    "logging-exercise",
                    "logging-cardio",
                ],
            },
            {
                label: "Plans",
                description: "Workout Plans",
                to: "gym-plans",
                alsoActiveOn: ["gym-plan-detail", "gym-program-day-detail"],
            },
            {
                label: "Progression",
                description: "Exercise Progression",
                to: "progression",
            },
            {
                label: "Weight",
                description: "Weight Log",
                to: "gym-weight",
                keepOffset: true,
            },
            {
                label: "Steps",
                description: "Step Log",
                to: "gym-steps",
                keepOffset: true,
            },
        ],
    },
    {
        key: "food",
        label: "Food",
        icon: Utensils,
        items: [
            {
                label: "Today",
                to: "diet",
                keepOffset: true,
                alsoActiveOn: ["diet-log", "diet-edit-planned"],
            },
            {
                label: "Saved meals",
                description: "Saved Meals",
                to: "diet-saved-meals",
            },
            {
                label: "My foods",
                description: "My Foods",
                to: "diet-foods",
            },
            {
                label: "Targets",
                description: "Daily Targets",
                to: "diet-targets",
            },
            {
                label: "Water presets",
                description: "Water Presets",
                to: "diet-water-presets",
            },
            {
                label: "Restaurants",
                to: "diet-restaurants",
                alsoActiveOn: ["diet-restaurant"],
            },
            {
                label: "Grocery",
                description: "Grocery List",
                to: "grocery",
            },
        ],
    },
    {
        key: "time",
        label: "Time",
        icon: Clock,
        items: [{ label: "Time", to: "time", keepOffset: true, alsoActiveOn: ["time-week"] }],
    },
    {
        key: "finance",
        label: "Finance",
        icon: Wallet,
        items: [
            {
                label: "Accounts",
                to: "finances",
                alsoActiveOn: ["finance-account"],
            },
            {
                label: "Contribution room",
                description: "Contribution Room",
                to: "finance-rules",
            },
        ],
    },
    {
        key: "media",
        label: "Media",
        icon: Clapperboard,
        items: [
            {
                label: "Library",
                to: "media",
                alsoActiveOn: ["media-detail"],
            },
        ],
    },
];

/**
 * The nav without what the user can't open: items whose route needs a feature they don't have
 * (`allowed` is given the item's route name), and groups left with no items. A group keeps its
 * header link pointing at its first remaining item.
 */
export function allowedNavGroups(allowed: (routeName: string) => boolean): NavGroup[] {
    return navGroups
        .map((group) => ({ ...group, items: group.items.filter((item) => allowed(item.to)) }))
        .filter((group) => group.items.length > 0);
}

function routeNameOf(route: RouteLocationNormalizedLoaded): string {
    return typeof route.name === "string" ? route.name : "";
}

export function isItemActive(
    item: NavItem,
    route: RouteLocationNormalizedLoaded,
): boolean {
    const name = routeNameOf(route);
    return item.to === name || (item.alsoActiveOn?.includes(name) ?? false);
}

export function activeItem(
    route: RouteLocationNormalizedLoaded,
): { group: NavGroup; item: NavItem } | null {
    for (const group of navGroups) {
        for (const item of group.items) {
            if (isItemActive(item, route)) return { group, item };
        }
    }
    return null;
}

export function activeGroup(
    route: RouteLocationNormalizedLoaded,
): NavGroup | null {
    return activeItem(route)?.group ?? null;
}

/** True when the route is one of the top-level entries shown in the nav. */
export function isNavRoot(route: RouteLocationNormalizedLoaded): boolean {
    const name = routeNameOf(route);
    return navGroups.some((g) => g.items.some((i) => i.to === name));
}

export function itemLocation(
    item: NavItem,
    route: RouteLocationNormalizedLoaded,
): RouteLocationRaw {
    const offset = route.query.offset;
    if (item.keepOffset && typeof offset === "string" && offset !== "") {
        return { name: item.to, query: { offset } };
    }
    return { name: item.to };
}
