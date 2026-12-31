import type { Meta, StoryObj } from "@storybook/vue3-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { ref } from "vue";
import MachineSettingsEditor from "./MachineSettingsEditor.vue";

const meta = {
    title: "Gym/MachineSettingsEditor",
    component: MachineSettingsEditor,
    tags: ["autodocs"],
    args: { settings: [] },
    render: (args) => ({
        components: { MachineSettingsEditor },
        setup: () => ({ settings: ref(args.settings) }),
        template: `<div class="w-80"><MachineSettingsEditor v-model:settings="settings" /></div>`,
    }),
} satisfies Meta<typeof MachineSettingsEditor>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};

export const ApplyTemplates: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        await userEvent.click(canvas.getByRole("button", { name: "Pin machine" }));
        const seat = canvas.getByRole("spinbutton", { name: "Seat height" });
        await expect(seat).toHaveValue("");
        await userEvent.click(canvas.getByRole("button", { name: "Increase Seat height" }));
        await userEvent.click(canvas.getByRole("button", { name: "Increase Seat height" }));
        await expect(seat).toHaveValue("2");

        await userEvent.click(canvas.getByText("Add a setting"));
        await userEvent.click(canvas.getByRole("button", { name: "Plate-loaded machine" }));
        await expect(canvas.getAllByRole("spinbutton", { name: "Seat height" })).toHaveLength(1);
        await expect(canvas.getByRole("spinbutton", { name: "Seat height" })).toHaveValue("2");
        await expect(canvas.getByRole("group", { name: "Foot position" })).toBeVisible();
    },
};

export const Cable: Story = {
    args: {
        settings: [
            { label: "Cable height", value: "12" },
            { label: "Attachment", value: "Rope" },
        ],
    },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const attachment = canvas.getByRole("textbox", { name: "Attachment" });
        await expect(attachment).toHaveValue("Rope");
        await userEvent.clear(attachment);
        await userEvent.type(attachment, "Long rope");

        await userEvent.click(canvas.getByRole("button", { name: "Decrease Cable height" }));
        await expect(canvas.getByRole("spinbutton", { name: "Cable height" })).toHaveValue("11");

        await userEvent.click(canvas.getByRole("button", { name: "Remove Cable height" }));
        await expect(canvas.queryByRole("spinbutton", { name: "Cable height" })).toBeNull();
        await expect(attachment).toHaveValue("Long rope");
        await userEvent.click(canvas.getByText("Add a setting"));
        await waitFor(() => expect(canvas.getByRole("button", { name: "Cable height" })).toBeVisible());
    },
};

export const Mixed: Story = {
    args: {
        settings: [
            { label: "Seat height", value: "3rd hole" },
            { label: "Grip", value: "Wide" },
            { label: "Back pad", value: "4" },
        ],
    },
};

export const CustomEntry: Story = {
    args: Mixed.args,
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement);
        const offScale = canvas.getByRole("textbox", { name: "Seat height" });
        await userEvent.clear(offScale);
        await userEvent.type(offScale, "5");
        await expect(offScale).toHaveFocus();
        await expect(offScale).toHaveValue("5");

        await userEvent.click(canvas.getByText("Add a setting"));
        await userEvent.click(canvas.getByRole("button", { name: "Custom" }));
        const label = canvas.getAllByRole("textbox", { name: "Setting label" })[1]!;
        await expect(label).toHaveFocus();
        await userEvent.type(label, "Start angle");
        await expect(label).toHaveFocus();
        const value = canvas.getAllByRole("textbox", { name: "Setting value" })[1]!;
        await userEvent.type(value, "x".repeat(70));
        await expect(value).toHaveValue("x".repeat(60));

        await userEvent.click(canvas.getByRole("button", { name: "Remove Grip" }));
        await expect(canvas.getByRole("textbox", { name: "Setting label" })).toHaveValue("Start angle");
    },
};
