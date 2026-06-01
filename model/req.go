package model

type UpdateBookRequest struct {
	Id     string
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Price  float64 `json:"price"`
	IsSale *bool   `json:"is_sale"`
}

type GetBookRequest struct {
	Id string
}

type PostBookRequest struct {
	Book
}

type DeleteBookRequest struct {
	Id string
}
