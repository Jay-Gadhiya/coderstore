package product

import "time"

type Product struct {
	ID          string    `json:"id"`
	SellerID    string    `json:"seller_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	ProductType string    `json:"product_type"`
	PricePaise  int64     `json:"price_paise"`
	Condition   *string   `json:"condition"`
	Location    *string   `json:"location"`
	Status      string    `json:"status"`
	ImageURLs   []string  `json:"image_urls"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateInput struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ProductType string   `json:"product_type"`
	PricePaise  *int64   `json:"price_paise"`
	Condition   *string  `json:"condition"`
	Location    *string  `json:"location"`
	ImageURLs   []string `json:"image_urls"`
}

type ListFilter struct {
	ProductType string
	Limit       int
	Offset      int
}

type ListResult struct {
	Products []Product `json:"products"`
	Total    int       `json:"total"`
	Limit    int       `json:"limit"`
	Offset   int       `json:"offset"`
}
