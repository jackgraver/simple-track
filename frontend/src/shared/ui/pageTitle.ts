import { computed, onBeforeUnmount, shallowRef, watchEffect, type Component, type InjectionKey } from "vue";

const current = shallowRef<{ owner: symbol; title: string } | null>(null);

/** The title of the page on screen, when its `PageHeader` shows one: the app then drops its mobile top bar. */
export const pageTitle = computed(() => current.value?.title);

/** What `PageHeader` puts before the title below lg: the app's menu and back buttons (provided by App.vue). */
export const pageLeadingKey: InjectionKey<Component> = Symbol("pageLeading");

export function usePageTitle(title: () => string | undefined) {
    const owner = Symbol("page");
    watchEffect(() => {
        const t = title();
        if (t) current.value = { owner, title: t };
        else if (current.value?.owner === owner) current.value = null;
    });
    onBeforeUnmount(() => {
        if (current.value?.owner === owner) current.value = null;
    });
}
