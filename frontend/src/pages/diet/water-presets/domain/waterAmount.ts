/** The positive number typed into a field, or null. */
export function parseAmount(text: string): number | null {
    const n = Number.parseFloat(text.replace(/\s/g, ""));
    return Number.isNaN(n) || n <= 0 ? null : n;
}

/** The drink size typed into a form, or the first thing to fix. */
export function parseSize(name: string, amount: string): { name: string; amount: number } | { error: string } {
    const trimmed = name.trim();
    if (!trimmed) return { error: "Name is required" };
    const n = parseAmount(amount);
    return n === null ? { error: "Enter a valid amount" } : { name: trimmed, amount: n };
}
