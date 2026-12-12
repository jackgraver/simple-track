import { AxiosError, AxiosHeaders } from "axios";
import { describe, expect, it } from "vitest";
import { getApiErrorMessage, httpStatus } from "./httpError";

function httpError(status: number, data: unknown) {
    const config = { headers: new AxiosHeaders() };
    return new AxiosError("Request failed", "ERR_BAD_RESPONSE", config, null, {
        status,
        statusText: "",
        headers: {},
        config,
        data,
    });
}

describe("getApiErrorMessage", () => {
    it("shows the server's message for a client error", () => {
        expect(getApiErrorMessage(httpError(409, { error: "Already exists" }), "Couldn’t save")).toBe("Already exists");
    });

    it("uses the fallback for a server error, whatever the body says", () => {
        expect(getApiErrorMessage(httpError(500, { error: "Internal server error" }), "Couldn’t save")).toBe("Couldn’t save");
        expect(getApiErrorMessage(httpError(502, "<html>Bad Gateway</html>"), "Couldn’t save")).toBe("Couldn’t save");
    });
});

describe("httpStatus", () => {
    it("reads the response status, and nothing for other errors", () => {
        expect(httpStatus(httpError(410, null))).toBe(410);
        expect(httpStatus(new Error("boom"))).toBeUndefined();
        expect(httpStatus(new AxiosError("Network Error", "ERR_NETWORK"))).toBeUndefined();
    });
});
