import { describe, expect, it } from "vitest";
import { atLeast, grantsFrom, resolveAccess, sharersOf } from "./owners";
import type { SharingNode } from "./parts.gen";
import type { Access, Grants, IncomingGrant, Person } from "./types";

const g = (...kv: [SharingNode, Access][]) => new Map(kv);

// The same cases as backend/internal/sharing TestResolve.
describe("resolveAccess", () => {
    it.each([
        ["nothing", g(), "diet", "none"],
        ["module", g(["diet", "read"]), "diet", "read"],
        ["inherited", g(["diet", "write"]), "diet.plans", "write"],
        ["narrowed", g(["diet", "write"], ["diet.plans", "read"]), "diet.plans", "read"],
        ["narrowing leaves the module", g(["diet", "write"], ["diet.plans", "read"]), "diet", "write"],
        ["a part can't widen", g(["diet", "read"], ["diet.plans", "write"]), "diet.plans", "read"],
        ["a part alone shares nothing", g(["diet.plans", "write"]), "diet.plans", "none"],
        ["other modules don't count", g(["gym", "write"]), "diet", "none"],
    ] as const)("%s", (_name, grants, node, want) => {
        expect(resolveAccess(grants, node)).toBe(want);
    });

    it("orders none < read < write", () => {
        expect(atLeast("write", "read")).toBe(true);
        expect(atLeast("read", "write")).toBe(false);
        expect(atLeast("none", "read")).toBe(false);
    });
});

const incoming: IncomingGrant[] = [
    { owner_id: 2, node: "diet", access: "write", active: true },
    { owner_id: 2, node: "diet.plans", access: "read", active: true },
    { owner_id: 2, node: "gym", access: "read", active: true },
    { owner_id: 3, node: "diet", access: "read", active: false },
    { owner_id: 4, node: "diet.plans", access: "read", active: true },
];
const person = (id: number, username: string): Person => ({ id, username, profile_color: "", features: [] });
const people = [person(2, "alice"), person(3, "bob"), person(4, "carol"), person(5, "dan")];

describe("grantsFrom", () => {
    it("takes one owner's active grants in one module", () => {
        expect(grantsFrom(incoming, 2, "diet")).toEqual(g(["diet", "write"], ["diet.plans", "read"]));
        expect(grantsFrom(incoming, 3, "diet")).toEqual(g());
    });
});

describe("sharersOf", () => {
    const grants: Grants = { outgoing: [], incoming };

    it("lists people whose grant on the module itself is active", () => {
        expect(sharersOf(grants, people, "diet").map((p) => p.username)).toEqual(["alice"]);
        expect(sharersOf(grants, people, "gym").map((p) => p.username)).toEqual(["alice"]);
        expect(sharersOf(grants, people, "media")).toEqual([]);
    });

    it("is empty until both lists load", () => {
        expect(sharersOf(undefined, people, "diet")).toEqual([]);
        expect(sharersOf(grants, undefined, "diet")).toEqual([]);
    });
});
