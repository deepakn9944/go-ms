package handlers

import (
	"context"
	"log"
	"net/http"
	"strconv"

	"github.com/deepak/go-ms/Gorilla/data"
	"github.com/gorilla/mux"
)

type Products struct {
	l *log.Logger
}

// NewProducts creates a new Products handler with a logger
func NewProducts(l *log.Logger) *Products {
	return &Products{l} // Return Products struct with logger
}


// getProducts retrieves all products and encodes them to JSON using Encoder
func (p *Products) GetProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle GET Products") 
	lp := data.GetProducts()           
	err := lp.ToJSON(rw)               
	if err != nil {
		http.Error(rw, "Unable to marshal json", http.StatusInternalServerError) // Handle error
	}
}

// addProducts handles adding new products
func (p *Products) AddProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle POST Products")
	prod := r.Context().Value(KeyProduct{}).(data.Product)
	data.AddProduct(&prod)     
}

// updateProducts handles updating an existing product
func (p *Products) UpdateProducts(rw http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(rw, "unable to convert id", http.StatusBadRequest)
		return
	}

	p.l.Println("Handle PUT Products")
	prod := r.Context().Value(KeyProduct{}).(data.Product)
	p.l.Printf("Prod: %+v", prod)     
	err = data.UpdateProduct(id, &prod) 
	if err == data.ErrProductNotFound {
		http.Error(rw, "Product not found", http.StatusNotFound) 
		return
	}
	if err != nil {
		http.Error(rw, "Product not found", http.StatusNotFound) 
		return
	}
}

type KeyProduct struct {}

func (p *Products) MiddlewareProductValidation(next http.Handler) http.Handler {
	return http.HandlerFunc( func (rw http.ResponseWriter, r *http.Request) {
		prod := data.Product{}            
		err := prod.FromJSON(r.Body)      
		if err != nil {
			http.Error(rw, "Unable to unmarshal json", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), KeyProduct{}, prod)
		req := r.WithContext(ctx)

		next.ServeHTTP(rw, req)
	} )
}

