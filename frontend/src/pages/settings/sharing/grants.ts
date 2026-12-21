import { SHARING_PARTS, type SharingNode, type SharingPart } from "~/api/sharing/parts.gen";
import type { Access } from "~/api/sharing/types";

export const MODULES = SHARING_PARTS.filter((p) => isModule(p.node));

export function isModule(node: SharingNode): boolean {
    return !node.includes(".");
}

export function moduleOf(node: SharingNode): SharingPart {
    const root = node.split(".")[0];
    return MODULES.find((m) => m.node === root) ?? MODULES[0]!;
}

export function partsOf(module: SharingNode): SharingPart[] {
    return SHARING_PARTS.filter((p) => p.node.startsWith(`${module}.`));
}

export function labelOf(node: SharingNode): string {
    return SHARING_PARTS.find((p) => p.node === node)?.label ?? node;
}

/**
 * One line per shared module, with its narrowed parts in brackets: "Diet: write (Plans and saved foods: read)".
 * A module `paused` says so: "Media: read, paused".
 */
export function describe(
    grants: ReadonlyMap<SharingNode, Access>,
    withParts = true,
    paused: (module: SharingPart) => boolean = () => false,
): string[] {
    return MODULES.filter((m) => grants.has(m.node)).map((m) => {
        const narrowed = partsOf(m.node)
            .filter((p) => grants.has(p.node))
            .map((p) => `${p.label}: ${grants.get(p.node)}`);
        const line = `${m.label}: ${grants.get(m.node)}${paused(m) ? ", paused" : ""}`;
        return withParts && narrowed.length ? `${line} (${narrowed.join(", ")})` : line;
    });
}
