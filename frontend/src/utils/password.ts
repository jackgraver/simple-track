/** Same rules as the server (services.ValidatePassword): 10+ characters, at most 72 bytes. */
export function passwordProblem(password: string): string | null {
    if ([...password].length < 10) return "Use at least 10 characters.";
    if (new TextEncoder().encode(password).length > 72) return "Too long: at most 72 bytes (fewer with accents or emoji).";
    return null;
}
