<script setup lang="ts">
import { Page, EmptyState, Button } from "~/shared/ui";
</script>

<template>
    <Page title="Home" class="max-w-3xl">
        <EmptyState title="Nothing here yet" description="The home page is still a work in progress.">
            <template #action>
                <Button variant="secondary" to="/progress/setup">Progress setup</Button>
            </template>
        </EmptyState>
    </Page>
</template>
