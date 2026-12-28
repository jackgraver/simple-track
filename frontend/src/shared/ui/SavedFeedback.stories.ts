import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import Announcer from "./Announcer.vue";
import Button from "./Button.vue";
import Card from "./Card.vue";
import List from "./List.vue";
import ListRow from "./ListRow.vue";
import SavedNote from "./SavedNote.vue";
import { useSavedFlash } from "./useSavedFlash";

const meta = {
    title: "UI/SavedFeedback",
    component: SavedNote,
    tags: ["autodocs"],
    parameters: { layout: "padded" },
    args: { show: true },
} satisfies Meta<typeof SavedNote>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Note: Story = {};

export const SavedRow: Story = {
    render: () => ({
        components: { Card, List, ListRow },
        template: `<div class="max-w-md"><Card padding="none"><List>
            <ListRow saved>Large bottle<template #subtitle>Just added</template><template #trailing>24 oz</template></ListRow>
            <ListRow>Cup<template #trailing>8 oz</template></ListRow>
        </List></Card></div>`,
    }),
};

/** The three places a save can confirm itself. Each is also read out by the one `Announcer`. */
export const InPlace: Story = {
    render: () => ({
        components: { Announcer, Button, Card, List, ListRow, SavedNote },
        setup: () => useSavedFlash(),
        template: `<div class="flex max-w-md flex-col gap-4">
            <Announcer />
            <Button variant="primary" :done="isSaved('button')" @click="flash('Targets saved', 'button')">{{ isSaved('button') ? 'Saved' : 'Save targets' }}</Button>
            <div class="flex items-center gap-3"><Button variant="ghost" @click="flash('Saved as a food', 'note')">Save as food</Button><SavedNote :show="isSaved('note')">Saved as a food</SavedNote></div>
            <Card padding="none"><List><ListRow :saved="isSaved('row')" @click="flash('Large bottle saved', 'row')">Large bottle</ListRow></List></Card>
        </div>`,
    }),
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await userEvent.click(canvas.getByRole("button", { name: "Save targets" }));
        await expect(canvas.getByRole("button", { name: "Saved" })).toHaveAttribute("aria-disabled", "true");
        await waitFor(() => expect(canvas.getByRole("status")).toHaveTextContent("Targets saved"));
    },
};
