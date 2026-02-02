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
	e := json.NewDecoder(r) // Create a new JSON decoder
	return e.Decode(p)      // Decode JSON into Product
}

type Products []*Product

// ToJSON encodes Products to JSON and writes to an io.Writer
func (p *Products) ToJSON(w io.Writer) error {
	e := json.NewEncoder(w) // Create a new JSON encoder
	return e.Encode(p)      // Encode Products to JSON
}

// GetProducts returns the list of all products
func GetProducts() Products {
	return productList // Return all products
}

// AddProduct adds a new product to the product list
func AddProduct(p *Product) {
	p.ID = getNextID()                   // Assign next available ID
	productList = append(productList, p) // Add product to list
}

// UpdateProduct updates an existing product by ID
func UpdateProduct(id int, p *Product) error {
	_, pos, err := findProduct(id) // Find product position
	if err != nil {
		return err // Return error if not found
	}

	p.ID = id            // Set product ID
	productList[pos] = p // Update product in list

	return nil // Success
}

var ErrProductNotFound = fmt.Errorf("Product not found")

// findProduct searches for a product by ID and returns the product and its index
func findProduct(id int) (*Product, int, error) {
	for i, p := range productList { // Loop through products
		if p.ID == id {
			return p, i, nil // Found product
		}
	}
	return nil, -1, ErrProductNotFound // Not found
}

// getNextID returns the next available product ID
func getNextID() int {
	lp := productList[len(productList)-1] // Get last product
	return lp.ID + 1                      // Increment ID
}

// productList holds the initial list of products
var productList = []*Product{
	&Product{
		ID:          1,
		Name:        "Espresso Beans",
		Description: "Premium dark roast espresso beans",
		Price:       15.99,
		SKU:         "EB-001",
		CreatedOn:   time.Now().UTC().String(), // Set creation time
		UpdatedOn:   time.Now().UTC().String(), // Set update time
		DeletedOn:   "",
	},
	&Product{
		ID:          2,
		Name:        "French Press",
		Description: "Stainless steel French press coffee maker",
		Price:       49.99,
		SKU:         "FP-002",
		CreatedOn:   time.Now().UTC().String(), // Set creation time
		UpdatedOn:   time.Now().UTC().String(), // Set update time
		DeletedOn:   "",
	},
}
