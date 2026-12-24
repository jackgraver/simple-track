export const restaurantKeys = {
    all: ["restaurants"] as const,
    list: ["restaurants", "list"] as const,
    details: ["restaurants", "detail"] as const,
    site: (url: string) => ["restaurants", "site", url] as const,
    detail: (id: number) => ["restaurants", "detail", id] as const,
};

export const restaurantMutationKeys = {
    create: ["restaurants", "mutation", "create"] as const,
    update: ["restaurants", "mutation", "update"] as const,
    remove: ["restaurants", "mutation", "remove"] as const,
    cover: ["restaurants", "mutation", "cover"] as const,
    reorder: ["restaurants", "mutation", "reorder"] as const,
    addDish: ["restaurants", "mutation", "add-dish"] as const,
    updateDish: ["restaurants", "mutation", "update-dish"] as const,
    removeDish: ["restaurants", "mutation", "remove-dish"] as const,
};
