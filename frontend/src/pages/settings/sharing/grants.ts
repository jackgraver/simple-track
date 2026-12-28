import { SHARING_PARTS, type SharingNode, type SharingPart } from "~/api/sharing/parts.gen";
import type { Access } from "~/api/sharing/types";

export const MODULES = SHARING_PARTS.filter((p) => isModule(p.node));

export function isModule(node: SharingNode): boolean {
    return !node.includes(".");
}

export function partsOf(module: SharingNode): SharingPart[] {
    return SHARING_PARTS.filter((p) => p.node.startsWith(`${module}.`));
}

export const ACCESS_LABELS: Record<Access, string> = { read: "Read", write: "Write" };

/** A short summary per shared module: "Diet: write", or "Media: read, paused" for a `paused` one. */
export function describe(grants: ReadonlyMap<SharingNode, Access>, paused: (module: SharingPart) => boolean = () => false): string[] {
    return MODULES.filter((m) => grants.has(m.node)).map(
        (m) => `${m.label}: ${grants.get(m.node)}${paused(m) ? ", paused" : ""}`,
    );
}
