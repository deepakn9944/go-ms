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
func NewProducts(l *log.Logger) *Products {
	return &Products{l} 
}

// ServeHTTP handles HTTP requests for products, routing GET and POST
func (p *Products) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		p.getProducts(rw, r) 
		return
	}

	if r.Method == http.MethodPost {
		p.addProducts(rw, r)
		return
	}

	if r.Method == http.MethodPut {
		reg := regexp.MustCompile(`/([0-9]+)`)        
		g := reg.FindAllStringSubmatch(r.URL.Path, -1) 

		if len(g) != 1 || len(g[0]) != 2 {
			http.Error(rw, "Invalid URI", http.StatusBadRequest) 
			return
		}

		idString := g[0][1]             
		id, _ := strconv.Atoi(idString) 

		p.updateProducts(id, rw, r) 
		return
	}
	rw.WriteHeader(http.StatusMethodNotAllowed) 
}

// getProducts retrieves all products and encodes them to JSON using Encoder
func (p *Products) getProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle GET Products") 
	lp := data.GetProducts()           
	err := lp.ToJSON(rw)               
	if err != nil {
		http.Error(rw, "Unable to marshal json", http.StatusInternalServerError) 
	}
}

// addProducts handles adding new products
func (p *Products) addProducts(rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle POST Products") 
	prod := &data.Product{}             
	err := prod.FromJSON(r.Body)        
	if err != nil {
		http.Error(rw, "Unable to unmarshal json", http.StatusBadRequest) 
	}
	p.l.Printf("Prod: %+v", prod) 
	data.AddProduct(prod)         
}

// updateProducts handles updating an existing product
func (p *Products) updateProducts(id int, rw http.ResponseWriter, r *http.Request) {
	p.l.Println("Handle PUT Products") 
	prod := &data.Product{}            
	err := prod.FromJSON(r.Body)       
	if err != nil {
		http.Error(rw, "Unable to unmarshal json", http.StatusBadRequest) 
	}
	p.l.Printf("Prod: %+v", prod)     
	err = data.UpdateProduct(id, prod) 
	if err == data.ErrProductNotFound {
		http.Error(rw, "Product not found", http.StatusNotFound) 
		return
	}
	if err != nil {
		http.Error(rw, "Product not found", http.StatusNotFound) 
		return
	}
}

// getProductsMarshal marshals all products to JSON and writes to response
func (p *Products) getProductsMarshal(rw http.ResponseWriter, r *http.Request) {
	lp := data.GetProducts()  
	d, err := json.Marshal(lp) 
	if err != nil {
		http.Error(rw, "Unable to marshal json", http.StatusInternalServerError) 
	}
	rw.Write(d) 
}