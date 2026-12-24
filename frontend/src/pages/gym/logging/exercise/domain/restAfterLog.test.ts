import { describe, expect, it } from "vitest";
import { restAfterLog } from "./restAfterLog";

describe("restAfterLog", () => {
    it("a bilateral set starts the clock", () => {
        expect(restAfterLog(null, false)).toEqual({ kind: "start" });
    });

    it("a first side starts it waiting on the other side", () => {
        expect(restAfterLog("left", false)).toEqual({ kind: "startSwitch", nextSide: "right" });
        expect(restAfterLog("right", false)).toEqual({ kind: "startSwitch", nextSide: "left" });
    });

    it("the second side keeps it counting", () => {
        expect(restAfterLog("left", true)).toEqual({ kind: "endSwitch" });
        expect(restAfterLog("right", true)).toEqual({ kind: "endSwitch" });
    });
});
