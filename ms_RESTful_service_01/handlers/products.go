package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strconv"

	"github.com/deepak/go-ms/ms_RESTful_service_01/data"
)

type Products struct {
	l *log.Logger
}

// NewProducts creates a new Products handler with a logger
// NewProducts returns a new Products handler
func NewProducts(l *log.Logger) *Products {
	return &Products{l} // Return Products struct with logger
}

// ServeHTTP handles HTTP requests for products, routing GET and POST
// ServeHTTP routes HTTP requests to the appropriate handler
func (p *Products) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		p.getProducts(rw, r) // Handle GET request
		return
	}

	if r.Method == http.MethodPost {
		p.addProducts(rw, r) // Handle POST request
		return
	}

	if r.Method == http.MethodPut {
		reg := regexp.MustCompile(`/([0-9]+)`)         // Regex for extracting ID
		g := reg.FindAllStringSubmatch(r.URL.Path, -1) // Find ID in URL

		if len(g) != 1 || len(g[0]) != 2 {
			http.Error(rw, "Invalid URI", http.StatusBadRequest) // Invalid URI
			return
		}

		idString := g[0][1]             // Extract ID string
		id, _ := strconv.Atoi(idString) // Convert ID to int

		p.updateProducts(id, rw, r) // Handle PUT request
		return
	}
	rw.WriteHeader(http.StatusMethodNotAllowed) // Method not allowed
}

// getProducts retrieves all products and encodes them to JSON using Encoder

// getProducts retrieves all products and encodes them to JSON
func (p *Products) getProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle GET Products") // Log GET request
	lp := data.GetProducts()           // Get products from datastore
	err := lp.ToJSON(rw)               // Encode products to JSON
	if err != nil {
		http.Error(rw, "Unable to marshal json", http.StatusInternalServerError) // Handle error
	}
}

// addProducts handles adding new products (not implemented)
// addProducts handles adding new products
func (p *Products) addProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle POST Products") // Log POST request
	prod := &data.Product{}             // Create new Product struct
	err := prod.FromJSON(r.Body)        // Decode JSON from request body
	if err != nil {
		http.Error(rw, "Unable to unmarshal json", http.StatusBadRequest) // Handle error
	}
	p.l.Printf("Prod: %+v", prod) // Log product
	data.AddProduct(prod)         // Add product to datastore
}

// updateProducts handles updating an existing product
func (p *Products) updateProducts(id int, rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle PUT Products") // Log PUT request
	prod := &data.Product{}            // Create new Product struct
	err := prod.FromJSON(r.Body)       // Decode JSON from request body
	if err != nil {
		http.Error(rw, "Unable to unmarshal json", http.StatusBadRequest) // Handle error
	}
	p.l.Printf("Prod: %+v", prod)      // Log product
	err = data.UpdateProduct(id, prod) // Update product in datastore
	if err == data.ErrProductNotFound {
		http.Error(rw, "Product not found", http.StatusNotFound) // Product not found
		return
	}
	if err != nil {
		http.Error(rw, "Product not found", http.StatusNotFound) // Other error
		return
	}
}

// getProductsMarshal retrieves all products and marshals them to JSON
// getProductsMarshal marshals all products to JSON and writes to response
func (p *Products) getProductsMarshal(rw http.ResponseWriter, r *http.Request) {
	lp := data.GetProducts()   // Get products from datastore
	d, err := json.Marshal(lp) // Marshal products to JSON
	if err != nil {
		http.Error(rw, "Unable to marshal json", http.StatusInternalServerError) // Handle error
	}
	rw.Write(d) // Write JSON to response
}
