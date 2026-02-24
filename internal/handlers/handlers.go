package handlers

import (
	"net/http"
	"strconv"

	"github.com/AlexG-SYS/lab4_alexguerra/internal/data"
	"github.com/AlexG-SYS/lab4_alexguerra/internal/helpers"
)

// Use the Application struct from helpers as a receiver
type Handler struct {
	App    *helpers.Application
	Models data.ProductModel
}

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"status":  "available",
		"message": "Welcome to the Home Page!",
	}
	h.App.WriteJSON(w, http.StatusOK, data, nil)
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := h.App.ReadJSON(w, r, &input)
	if err != nil {
		h.App.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	// Logic example: check if fields are missing
	if input.Email == "" || input.Password == "" {
		h.App.ErrorJSON(w, http.StatusUnprocessableEntity, "missing credentials")
		return
	}

	h.App.WriteJSON(w, http.StatusOK, map[string]string{"message": "login successful"}, nil)
}

func (h *Handler) CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Category    string  `json:"category"`
		Price       float64 `json:"price"`
	}

	// 1. Individually call ReadJSON
	if err := h.App.ReadJSON(w, r, &input); err != nil {
		h.App.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	product := &data.Product{
		Name:        input.Name,
		Description: input.Description,
		Category:    input.Category,
		Price:       input.Price,
	}

	// 2. Validate
	if errs := data.ValidateProduct(product); len(errs) > 0 {
		h.App.WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs}, nil)
		return
	}

	err := h.Models.Insert(product)
	if err != nil {
		h.App.ServerError(w, err)
		return
	}

	// 3. Individually call WriteJSON
	h.App.WriteJSON(w, http.StatusCreated, map[string]any{"product": product}, nil)
}

func (h *Handler) GetProductHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the ID from the URL path
	id, err := strconv.ParseInt(r.URL.Path[len("/v1/products/"):], 10, 64)
	if err != nil || id < 1 {
		h.App.ErrorJSON(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	// 2. Call the Get method from the model
	product, err := h.Models.Get(id)
	if err != nil {
		h.App.ErrorJSON(w, http.StatusNotFound, "product not found")
		return
	}

	// 3. Return the single product wrapped in a JSON object
	h.App.WriteJSON(w, http.StatusOK, map[string]any{"product": product}, nil)
}

func (h *Handler) ListProductsHandler(w http.ResponseWriter, r *http.Request) {
	products, err := h.Models.GetAll()
	if err != nil {
		h.App.ServerError(w, err)
		return
	}
	h.App.WriteJSON(w, http.StatusOK, map[string]any{"products": products}, nil)
}

func (h *Handler) DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.URL.Path[len("/v1/products/"):], 10, 64)
	err := h.Models.Delete(id)
	if err != nil {
		h.App.ErrorJSON(w, http.StatusNotFound, "product not found")
		return
	}
	h.App.WriteJSON(w, http.StatusOK, map[string]string{"message": "product deleted"}, nil)
}

func (h *Handler) UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the ID from the URL
	id, err := strconv.ParseInt(r.URL.Path[len("/v1/products/"):], 10, 64)
	if err != nil || id < 1 {
		h.App.ErrorJSON(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	// 2. Fetch the existing product from the database
	product, err := h.Models.Get(id)
	if err != nil {
		h.App.ErrorJSON(w, http.StatusNotFound, "product not found")
		return
	}

	// 3. Read the new data from the request body
	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Category    string  `json:"category"`
		Price       float64 `json:"price"`
	}

	if err := h.App.ReadJSON(w, r, &input); err != nil {
		h.App.ErrorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	// 4. Update the fields on our product pointer
	product.Name = input.Name
	product.Description = input.Description
	product.Category = input.Category
	product.Price = input.Price

	// 5. Validate the updated object
	if errs := data.ValidateProduct(product); len(errs) > 0 {
		h.App.WriteJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs}, nil)
		return
	}

	// 6. Save the changes back to the database
	err = h.Models.Update(product)
	if err != nil {
		h.App.ServerError(w, err)
		return
	}

	// 7. Return the updated product
	h.App.WriteJSON(w, http.StatusOK, map[string]any{"product": product}, nil)
}
