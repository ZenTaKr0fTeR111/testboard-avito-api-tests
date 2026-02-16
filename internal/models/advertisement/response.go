package models

type AdResponse struct {
	Id          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	Quantity    int       `json:"quantity"`
	UserID      string    `json:"user_id"`
	Photos      []AdPhoto `json:"photos"`
}

type AdPhoto struct {
	Id  string `json:"id"`
	URL string `json:"url"`
}

type SearchResponse struct {
	Items []AdResponse `json:"items"`
}
