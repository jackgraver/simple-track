/**
 * Whose data a request is about (docs/ARCHITECTURE.md "Sharing", "Owner in the SPA").
 *
 * `null` is the signed-in user, a number is someone who shared a module with them. Each owner has
 * its own QueryClient (`clientFor` in queryClient.ts), which runs every query and mutation function
 * inside `runAs(owner)`. The api client reads `requestOwner()` synchronously when a request is
 * issued and sends `X-Owner` from it, so a request is about whoever's cache asked for it, not
 * whoever is on screen by the time it goes out.
 */
export type Owner = number | null;

/** `undefined`: the request comes from no query or mutation function (sign-in, a direct call). */
let run: Owner | undefined;

export function runAs<T>(owner: Owner, fn: () => T): T {
    const prev = run;
    run = owner;
    try {
        return fn();
    } finally {
        run = prev;
    }
}

export function requestOwner(): Owner | undefined {
    return run;
}

/**
 * For a function that sends a second request after an `await`: the owner is gone by then (it is
 * only set while the function runs synchronously), so capture it first and run the call through it.
 */
export function keepOwner(): <T>(fn: () => T) => T {
    const owner = run;
    return (fn) => (owner === undefined ? fn() : runAs(owner, fn));
}
