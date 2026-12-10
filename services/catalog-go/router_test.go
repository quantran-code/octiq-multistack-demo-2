package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	cases := []struct {
		path   string
		status int
		body   string
	}{
		{"/health", http.StatusOK, `"status":"ok"`},
		{"/products", http.StatusOK, `"name":"Backpack"`},
		{"/products/p-2", http.StatusOK, `"name":"Pen"`},
		{"/products/missing", http.StatusNotFound, "product not found"},
	}
	router := newRouter()
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.status {
			t.Errorf("%s: status = %d, want %d", tc.path, rec.Code, tc.status)
		}
		if !strings.Contains(rec.Body.String(), tc.body) {
			t.Errorf("%s: body = %s, want it to contain %s", tc.path, rec.Body.String(), tc.body)
		}
	}
}

type productsResponse struct {
	Products []Product `json:"products"`
}

func sameProducts(got, want []Product) bool {
	if len(got) != len(want) {
		return false
	}
	byID := make(map[string]Product, len(got))
	for _, product := range got {
		byID[product.ID] = product
	}
	for _, product := range want {
		gotProduct, ok := byID[product.ID]
		if !ok || gotProduct != product {
			return false
		}
	}
	return true
}

func TestListProductsMaxPriceCents(t *testing.T) {
	allProducts := []Product{
		{ID: "p-1", Name: "Notebook", PriceCents: 450},
		{ID: "p-2", Name: "Pen", PriceCents: 120},
		{ID: "p-3", Name: "Backpack", PriceCents: 3900},
	}

	cases := []struct {
		name      string
		path      string
		status    int
		want      []Product
		wantError string
	}{
		{
			name:   "filters affordable products",
			path:   "/products?maxPriceCents=450",
			status: http.StatusOK,
			want:   []Product{allProducts[0], allProducts[1]},
		},
		{
			name:   "no parameter returns all products",
			path:   "/products",
			status: http.StatusOK,
			want:   allProducts,
		},
		{
			name:      "non-numeric is rejected",
			path:      "/products?maxPriceCents=abc",
			status:    http.StatusBadRequest,
			wantError: "invalid maxPriceCents",
		},
		{
			name:      "negative is rejected",
			path:      "/products?maxPriceCents=-1",
			status:    http.StatusBadRequest,
			wantError: "invalid maxPriceCents",
		},
		{
			name:      "empty is rejected",
			path:      "/products?maxPriceCents=",
			status:    http.StatusBadRequest,
			wantError: "invalid maxPriceCents",
		},
	}

	router := newRouter()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if rec.Code != tc.status {
				t.Fatalf("%s: status = %d, want %d (body: %s)", tc.path, rec.Code, tc.status, rec.Body.String())
			}

			if tc.wantError != "" {
				var body struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("%s: decode response: %v", tc.path, err)
				}
				if body.Error != tc.wantError {
					t.Errorf("%s: error = %q, want %q", tc.path, body.Error, tc.wantError)
				}
				return
			}

			var body productsResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("%s: decode response: %v", tc.path, err)
			}
			if !sameProducts(body.Products, tc.want) {
				t.Errorf("%s: products = %+v, want %+v", tc.path, body.Products, tc.want)
			}
		})
	}
}
