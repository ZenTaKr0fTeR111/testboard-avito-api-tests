package models

type CreateAdRequest struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *string  `json:"price,omitempty"`
	Quantity    *string  `json:"quantity,omitempty"`
	PhotoPaths  []string `json:"-"`
}
