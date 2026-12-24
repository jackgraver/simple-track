import { describe, expect, it } from "vitest";
import { addQuery, withoutAddQuery } from "./addQuery";

describe("addQuery", () => {
    it("opens with no preset", () => {
        expect(addQuery()).toEqual({ add: null });
    });

    it("carries a status and a type", () => {
        expect(addQuery("completed", "book")).toEqual({ add: "completed", add_type: "book" });
        expect(addQuery(["completed"], "")).toEqual({ add: null });
    });

    it("carries a search to start from", () => {
        expect(addQuery("planned", undefined, "  dune ")).toEqual({ add: "planned", add_q: "dune" });
        expect(addQuery(undefined, undefined, " ")).toEqual({ add: null });
    });

    it("strips only its own keys", () => {
        expect(withoutAddQuery({ add: "planned", add_type: "tv", add_q: "x", item: "4" })).toEqual({ item: "4" });
    });
});
