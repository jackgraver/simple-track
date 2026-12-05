import type { Component, InjectionKey } from "vue";

/** What `PageHeader` puts before the title below lg: the app's menu and back buttons (provided by App.vue). */
export const pageLeadingKey: InjectionKey<Component> = Symbol("pageLeading");
