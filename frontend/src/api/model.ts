/** The id and timestamps every gorm-backed row carries. */
export interface BaseModel {
    ID: number;
    created_at: string;
    updated_at: string;
}
