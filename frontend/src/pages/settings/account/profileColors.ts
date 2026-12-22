/* eslint-disable no-restricted-syntax -- profile colours are user data (#rrggbb), not styles */
/** One-tap profile colours: the ones new accounts start with (ProfileColors in backend/internal/core/auth/models). */
export const PROFILE_COLORS = [
    { name: "Rose", value: "#fb7185" },
    { name: "Orange", value: "#fb923c" },
    { name: "Yellow", value: "#facc15" },
    { name: "Green", value: "#4ade80" },
    { name: "Teal", value: "#2dd4bf" },
    { name: "Blue", value: "#60a5fa" },
    { name: "Violet", value: "#a78bfa" },
    { name: "Pink", value: "#f472b6" },
] as const;
