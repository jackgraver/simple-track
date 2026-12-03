import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { toast } from "./useToast";

const open = () => toast.toasts.value.filter((t) => t.open).map((t) => t.message);

describe("useToast", () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => {
        for (const t of [...toast.toasts.value]) toast.dismiss(t.id);
        vi.runAllTimers();
        vi.useRealTimers();
    });

    it("shows one toast at a time: a new one replaces the open one", () => {
        toast.push("A", "success");
        toast.push("B", "success");
        expect(open()).toEqual(["B"]);
        // The replaced toast stays in the list while its exit animation plays, then goes.
        expect(toast.toasts.value).toHaveLength(2);
        vi.advanceTimersByTime(200);
        expect(toast.toasts.value.map((t) => t.message)).toEqual(["B"]);
    });

    it("an error replaces a plain toast", () => {
        toast.push("A", "success");
        toast.push("Couldn't save", "error");
        expect(open()).toEqual(["Couldn't save"]);
    });

    it("a plain toast waits for an open error toast instead of replacing it", () => {
        const err = toast.push("Couldn't save", "error");
        toast.push("Saved", "success");
        expect(open()).toEqual(["Couldn't save"]);
        toast.dismiss(err);
        expect(open()).toEqual(["Saved"]);
    });

    it("a plain toast waits for an open action toast", () => {
        const undo = toast.push({ message: "Deleted", action: { label: "Undo", onClick: () => {} } });
        toast.push("Saved", "success");
        expect(open()).toEqual(["Deleted"]);
        toast.dismiss(undo);
        expect(open()).toEqual(["Saved"]);
    });

    it("a toast that waited more than 2s is dropped", () => {
        const err = toast.push("Couldn't save", "error");
        toast.push("Saved", "success");
        vi.advanceTimersByTime(2001);
        toast.dismiss(err);
        expect(open()).toEqual([]);
    });

    it("dismissing a waiting toast drops it", () => {
        const err = toast.push("Couldn't save", "error");
        const saved = toast.push("Saved", "success");
        toast.dismiss(saved);
        toast.dismiss(err);
        expect(open()).toEqual([]);
    });

    it("only the latest waiting toast is kept", () => {
        const err = toast.push("Couldn't save", "error");
        toast.push("One", "success");
        toast.push("Two", "success");
        toast.dismiss(err);
        expect(open()).toEqual(["Two"]);
    });

    it("an error or action toast replaces another one, and a waiting toast still shows after it", () => {
        const e1 = toast.push("First error", "error");
        toast.push("Saved", "success");
        const e2 = toast.push("Second error", "error");
        expect(open()).toEqual(["Second error"]);
        expect(e1).not.toBe(e2);
        toast.dismiss(e2);
        expect(open()).toEqual(["Saved"]);
    });
});

describe("useToast priority", () => {
    beforeEach(() => vi.useFakeTimers());
    afterEach(() => {
        for (const t of [...toast.toasts.value]) toast.dismiss(t.id);
        vi.runAllTimers();
        vi.useRealTimers();
    });

    it("any toast can be marked priority and then isn't replaced by a normal one", () => {
        const important = toast.push({ message: "Backup finished", tone: "success", priority: true });
        toast.push("Saved", "success");
        expect(toast.toasts.value.filter((t) => t.open).map((t) => t.message)).toEqual(["Backup finished"]);
        toast.dismiss(important);
        expect(toast.toasts.value.filter((t) => t.open).map((t) => t.message)).toEqual(["Saved"]);
    });

    it("an error can be marked non-priority", () => {
        toast.push({ message: "Couldn't refresh", tone: "error", priority: false });
        toast.push("Saved", "success");
        expect(toast.toasts.value.filter((t) => t.open).map((t) => t.message)).toEqual(["Saved"]);
    });
});
