import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { clearUserStorage, setUserStorageOwner } from "~/utils/userStorage";
import { loadTab, saveTab, TAB_MEMORY_MS } from "./lastTab";

function fakeStorage() {
    const m = new Map<string, string>();
    return {
        getItem: (k: string) => m.get(k) ?? null,
        setItem: (k: string, v: string) => void m.set(k, v),
        removeItem: (k: string) => void m.delete(k),
        key: (i: number) => [...m.keys()][i] ?? null,
        get length() {
            return m.size;
        },
    };
}
vi.stubGlobal("window", { localStorage: fakeStorage(), sessionStorage: fakeStorage() });

beforeEach(() => {
    vi.useFakeTimers();
    setUserStorageOwner(1);
});
afterEach(() => {
    clearUserStorage();
    vi.useRealTimers();
});

it("remembers the tab for a while, then goes back to Tried", () => {
    expect(loadTab()).toBe("tried");
    saveTab("want_to_try");
    vi.advanceTimersByTime(TAB_MEMORY_MS - 1);
    expect(loadTab()).toBe("want_to_try");
    vi.advanceTimersByTime(1);
    expect(loadTab()).toBe("tried");
});

it("keeps one user's tab from the next", () => {
    saveTab("want_to_try");
    setUserStorageOwner(2);
    expect(loadTab()).toBe("tried");
});
