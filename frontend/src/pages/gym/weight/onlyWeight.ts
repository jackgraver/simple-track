import type { BodyWeightLog } from "~/api/tracking/types";

const RESTORED = new Set(["ID", "CreatedAt", "UpdatedAt", "DeletedAt", "date", "weight_lbs"]);

/** Whether saving the date and weight again gives the same log: nothing imported, nobody else logged it. */
export const onlyWeight = (log: BodyWeightLog): boolean =>
    Object.entries(log).every(([key, value]) => RESTORED.has(key) || value == null);
