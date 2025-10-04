package models

type News struct {
    ID    string `json:"id" bson:"_id,omitempty"`
    Title  string `json:"title" bson:"title"`
    Subtitle string `json:"subtitle" bson:"subtitle"`
    Description string `json:"description" bson:"description"`
}