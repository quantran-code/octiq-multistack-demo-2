package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// Product is one item in the in-memory catalog.
type Product struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PriceCents int    `json:"priceCents"`
}

var products = []Product{
	{ID: "p-1", Name: "Notebook", PriceCents: 450},
	{ID: "p-2", Name: "Pen", PriceCents: 120},
	{ID: "p-3", Name: "Backpack", PriceCents: 3900},
}

func findProduct(id string) (Product, bool) {
	for _, product := range products {
		if product.ID == id {
			return product, true
		}
	}
	return Product{}, false
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("encode response: %v", err)
	}
}

// parseMaxPriceCents validates the optional maxPriceCents query parameter. It
// returns ok=false after writing a 400 response when the parameter is present
// but invalid. When the parameter is absent it returns 0, true.
func parseMaxPriceCents(w http.ResponseWriter, r *http.Request) (int, bool) {
	values, present := r.URL.Query()["maxPriceCents"]
	if !present {
		return 0, true
	}
	if len(values) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid maxPriceCents"})
		return 0, false
	}
	limit, err := strconv.Atoi(values[0])
	if err != nil || limit < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid maxPriceCents"})
		return 0, false
	}
	return limit, true
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	limit, ok := parseMaxPriceCents(w, r)
	if !ok {
		return
	}
	if _, present := r.URL.Query()["maxPriceCents"]; !present {
		writeJSON(w, http.StatusOK, map[string]any{"products": products})
		return
	}
	filtered := make([]Product, 0, len(products))
	for _, product := range products {
		if product.PriceCents <= limit {
			filtered = append(filtered, product)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"products": filtered})
}

func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /products", listProducts)
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		product, ok := findProduct(r.PathValue("id"))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "product not found"})
			return
		}
		writeJSON(w, http.StatusOK, product)
	})
	return mux
}
