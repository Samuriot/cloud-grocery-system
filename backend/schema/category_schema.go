package schema

type Category struct {
	Name string `json:"name"`
	ParentCategory *string `json:"parent_category,omitempty"`
}