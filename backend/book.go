package main

type Author struct {
	Name string `json:"name"`
}

type Book struct {
	Title    string   `json:"title"`
	ISBN     string   `json:"isbn,omitempty"`
	Owned    bool     `json:"owned"`
	Read     bool     `json:"read"`
	Wishlist bool     `json:"wishlist"`
	Authors  []Author `json:"authors"`
}
