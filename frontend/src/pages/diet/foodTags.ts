/** The food picker's filters. The server defines what each one means (backend diet/food_tags.go). */
export const FOOD_TAGS = [
    { value: "high-protein", label: "High protein" },
    { value: "high-fiber", label: "High fiber" },
    { value: "low-carb", label: "Low carb" },
    { value: "low-fat", label: "Low fat" },
    { value: "high-carb", label: "High carb" },
] as const;
