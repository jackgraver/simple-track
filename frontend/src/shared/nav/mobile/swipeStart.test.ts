import { describe, expect, it } from "vitest";
import { lockAxis, ownsHorizontalSwipe, type StyleOf, type SwipeTarget } from "./swipeStart";

type Spec = {
    tag?: string;
    attrs?: string[];
    overflowX?: string;
    touchAction?: string;
    scrollWidth?: number;
    clientWidth?: number;
    editable?: boolean;
};

function chain(...specs: Spec[]): SwipeTarget {
    let parent: (SwipeTarget & { spec: Spec }) | null = null;
    for (const spec of [...specs].reverse()) {
        parent = {
            spec,
            tagName: spec.tag ?? "DIV",
            parentElement: parent,
            scrollWidth: spec.scrollWidth ?? 100,
            clientWidth: spec.clientWidth ?? 100,
            isContentEditable: spec.editable ?? false,
            hasAttribute: (name) => (spec.attrs ?? []).includes(name),
        };
    }
    return parent!;
}

const styleOf: StyleOf = (el) => {
    const { spec } = el as SwipeTarget & { spec: Spec };
    return { overflowX: spec.overflowX ?? "visible", touchAction: spec.touchAction ?? "auto" };
};

describe("ownsHorizontalSwipe", () => {
    it("lets plain page content open the drawer", () => {
        expect(ownsHorizontalSwipe(chain({ tag: "SPAN" }, { tag: "A" }, {}, { tag: "MAIN" }), styleOf)).toBe(false);
        expect(ownsHorizontalSwipe(chain({ touchAction: "manipulation" }), styleOf)).toBe(false);
        expect(ownsHorizontalSwipe(null, styleOf)).toBe(false);
    });

    it("yields to an opt-out anywhere up the tree", () => {
        expect(ownsHorizontalSwipe(chain({ tag: "SPAN" }, { attrs: ["data-no-drawer-swipe"] }, {}), styleOf)).toBe(true);
    });

    it("yields to form fields and editable text", () => {
        expect(ownsHorizontalSwipe(chain({ tag: "INPUT" }, {}), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ tag: "TEXTAREA" }), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ tag: "P", editable: true }), styleOf)).toBe(true);
    });

    it("yields to elements with their own touch-action", () => {
        expect(ownsHorizontalSwipe(chain({}, { touchAction: "pan-y" }), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ touchAction: "pan-x" }), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ touchAction: "none" }), styleOf)).toBe(true);
    });

    it("yields to a horizontal scroller only when it overflows", () => {
        expect(ownsHorizontalSwipe(chain({}, { overflowX: "auto", scrollWidth: 400, clientWidth: 300 }), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ overflowX: "scroll", scrollWidth: 301, clientWidth: 300 }), styleOf)).toBe(true);
        expect(ownsHorizontalSwipe(chain({ overflowX: "auto", scrollWidth: 300, clientWidth: 300 }), styleOf)).toBe(false);
        expect(ownsHorizontalSwipe(chain({ overflowX: "hidden", scrollWidth: 400, clientWidth: 300 }), styleOf)).toBe(false);
    });
});

describe("lockAxis", () => {
    it("waits until the finger has moved far enough", () => {
        expect(lockAxis(5, 3, 10, 1.5)).toBe("wait");
    });

    it("locks horizontal only when dx clearly beats dy", () => {
        expect(lockAxis(12, 2, 10, 1.5)).toBe("horizontal");
        expect(lockAxis(-12, 2, 10, 1.5)).toBe("horizontal");
        expect(lockAxis(10, 8, 10, 1.5)).toBe("other");
        expect(lockAxis(2, 12, 10, 1.5)).toBe("other");
    });

    it("with ratio 1 is a plain dominant-axis check", () => {
        expect(lockAxis(9, 8, 8, 1)).toBe("horizontal");
    });
});
