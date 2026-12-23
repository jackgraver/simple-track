/** "$14", "$9.50". */
export function priceLabel(price: number): string {
    return `$${Number.isInteger(price) ? price : price.toFixed(2)}`;
}

/** A typed price: null when empty, undefined when it isn't one. */
export function parsePrice(text: string): number | null | undefined {
    const t = text.trim().replace(/^\$\s*/, "").replace(",", ".");
    if (!t) return null;
    return /^(\d{1,5}(\.\d{0,2})?|\.\d{1,2})$/.test(t) ? Number(t) : undefined;
}
