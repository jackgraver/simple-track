<script setup lang="ts">
import type { Component } from "vue";
import SearchList from "~/shared/SearchList.vue";
import { Card, type QueryFilter } from "~/shared/ui";

// The side-column picker on the log meal page: one card shape for both the
// food list and the saved-meal list, so they look and behave the same.
defineProps<{
    title: string;
    route: string;
    onSelect: (item: any) => Promise<boolean>;
    onCreate?: (name: string) => Promise<boolean>;
    displayComponent: Component;
    peekComponent?: Component;
    filters?: readonly QueryFilter[];
    searchPlaceholder?: string;
    rowAction?: InstanceType<typeof SearchList>["$props"]["rowAction"];
}>();
</script>

<template>
    <Card as="aside" fill>
        <div class="flex h-[24rem] flex-col gap-2 lg:h-auto lg:min-h-0 lg:flex-1">
            <h2 class="m-0 text-lg font-semibold">{{ title }}</h2>
            <SearchList
                :route="route"
                flush
                :on-select="onSelect"
                :on-create="onCreate"
                :display-component="displayComponent"
                :peek-component="peekComponent"
                :filters="filters"
                :search-placeholder="searchPlaceholder"
                :row-action="rowAction"
            />
        </div>
    </Card>
</template>
