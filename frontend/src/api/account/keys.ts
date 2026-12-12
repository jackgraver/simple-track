export const accountKeys = {
    users: ["admin", "users"] as const,
    events: ["admin", "auth-events"] as const,
    setupLink: (token: string) => ["setup-link", token] as const,
};
