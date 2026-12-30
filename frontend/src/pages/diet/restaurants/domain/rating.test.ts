import { describe, expect, it } from "vitest";
import { derivedRating, halfStar, placeLine, ratingNumber, ratingSource, siteLabel, siteUrl } from "./rating";

describe("restaurant rating labels", () => {
    it("rounds stars to the nearest half", () => {
        expect(halfStar(4.43)).toBe(4.5);
        expect(halfStar(4.07)).toBe(4);
        expect(halfStar(null)).toBeNull();
        expect(ratingNumber(4.43)).toBe("4.4");
    });

    // The same cases as TestDerivedRating in rating_test.go.
    it("derives a rating like the server does", () => {
        const of = (...ratings: (number | null)[]) => derivedRating(ratings.map((rating) => ({ rating })));
        expect(of()).toBeNull();
        expect(of(null)).toBeNull();
        expect(of(4)).toBe(4);
        expect(of(2, null, 5)).toBe(4);
        expect(of(5, 5, 1)).toBe(4.43);
        expect(of(3, 3, 3, 5)).toBe(4.07);
    });

    it("says where the rating comes from", () => {
        expect(ratingSource({ rating_override: 3, rated_count: 2 })).toBe("Your rating");
        expect(ratingSource({ rating_override: null, rated_count: 0 })).toBe("Not rated yet");
        expect(ratingSource({ rating_override: null, rated_count: 1 })).toBe("From 1 dish");
        expect(ratingSource({ rating_override: null, rated_count: 3 })).toBe("From 3 dishes");
    });

    it("joins cuisine and location", () => {
        expect(placeLine({ cuisine: "Thai", location: "" })).toBe("Thai");
        expect(placeLine({ cuisine: "Thai", location: "Downtown" })).toBe("Thai · Downtown");
    });
});

describe("website links", () => {
    it("looks up only what is already a web address", () => {
        expect(siteUrl(" classclown.ca ")).toBe("classclown.ca");
        expect(siteUrl("https://www.therealpizzaface.com/")).toBe("https://www.therealpizzaface.com/");
        for (const partial of ["", "class", "classclown.", "https://", "class clown.ca", "javascript:alert(1)"]) expect(siteUrl(partial)).toBe("");
    });

    it("shows the bare host", () => {
        expect(siteLabel("https://www.classclown.ca/menu")).toBe("classclown.ca");
    });
});
