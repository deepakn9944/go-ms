package data

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float32 `json:"price"`
	SKU         string  `json:"sku"`
	CreatedOn   string  `json:"-"`
	UpdatedOn   string  `json:"-"`
	DeletedOn   string  `json:"-"`
}

// FromJSON decodes JSON from an io.Reader into a Product
func (p *Product) FromJSON(r io.Reader) error {
	e := json.NewDecoder(r) 
	return e.Decode(p)      
}

type Products []*Product

// ToJSON encodes Products to JSON and writes to an io.Writer
func (p *Products) ToJSON(w io.Writer) error {
	e := json.NewEncoder(w) 
	return e.Encode(p)      
}

// GetProducts returns the list of all products
func GetProducts() Products {
	return productList 
}

// AddProduct adds a new product to the product list
func AddProduct(p *Product) {
	p.ID = getNextID()                   
	productList = append(productList, p) 
}

// UpdateProduct updates an existing product by ID
func UpdateProduct(id int, p *Product) error {
	_, pos, err := findProduct(id) 
	if err != nil {
		return err 
	}

	p.ID = id            
	productList[pos] = p 

	return nil // Success
}

var ErrProductNotFound = fmt.Errorf("Product not found")

// findProduct searches for a product by ID and returns the product and its index
func findProduct(id int) (*Product, int, error) {
	for i, p := range productList { 
		if p.ID == id {
			return p, i, nil 
		}
	}
	return nil, -1, ErrProductNotFound 
}

// getNextID returns the next available product ID
func getNextID() int {
	lp := productList[len(productList)-1] 
	return lp.ID + 1                      
}

// productList holds the initial list of products
var productList = []*Product{
	&Product{
		ID:          1,
		Name:        "Espresso Beans",
		Description: "Premium dark roast espresso beans",
		Price:       15.99,
		SKU:         "EB-001",
		CreatedOn:   time.Now().UTC().String(), 
		UpdatedOn:   time.Now().UTC().String(), 
		DeletedOn:   "",
	},
	&Product{
		ID:          2,
		Name:        "French Press",
		Description: "Stainless steel French press coffee maker",
		Price:       49.99,
		SKU:         "FP-002",
		CreatedOn:   time.Now().UTC().String(), 
		UpdatedOn:   time.Now().UTC().String(),
		DeletedOn:   "",
	},
}
