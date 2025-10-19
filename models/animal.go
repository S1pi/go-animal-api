package models

type Animal struct {
	ID      string `json:"id"      bson:"_id,omitempty"`
	Name    string `json:"name"    bson:"name"`
	Species string `json:"species" bson:"species"`
	Age     int    `json:"age"     bson:"age"`
}