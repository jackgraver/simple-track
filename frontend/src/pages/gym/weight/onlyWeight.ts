import type { BodyWeightLog } from "~/api/tracking/types";

/** Whether saving the date and weight again gives the same log: nothing imported, nobody else logged it. */
export const onlyWeight = (log: BodyWeightLog): boolean => !log.imported && log.logged_by == null;
