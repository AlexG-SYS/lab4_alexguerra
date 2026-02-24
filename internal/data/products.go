package data

import (
	"database/sql"
	"errors"
	"time"
)

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Category    string    `json:"category"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductModel struct {
	DB *sql.DB
}

// Validation logic
func ValidateProduct(p *Product) map[string]string {
	errs := make(map[string]string)
	if p.Name == "" {
		errs["name"] = "must be provided"
	}
	if p.Price <= 0 {
		errs["price"] = "must be a positive value"
	}
	return errs
}

func (m ProductModel) Insert(p *Product) error {
	query := `INSERT INTO products (name, category, description, price) 
              VALUES ($1, $2, $3, $4) RETURNING id, created_at`

	return m.DB.QueryRow(query, p.Name, p.Category, p.Description, p.Price).Scan(&p.ID, &p.CreatedAt)
}

func (m ProductModel) Get(id int64) (*Product, error) {
	var p Product
	query := `SELECT id, name, description, category, price, created_at FROM products WHERE id = $1`
	err := m.DB.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (m ProductModel) GetAll() ([]*Product, error) {
	query := `SELECT id, name, description, category, price, created_at FROM products`
	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initialize with {} so it returns [] instead of null
	products := []*Product{}

	for rows.Next() {
		var p Product
		// check for errors inside the loop
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.Price, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}
	return products, nil
}

// Update uses a pointer (*Product) to modify the record in memory and return new values
func (m ProductModel) Update(p *Product) error {
	query := `UPDATE products 
              SET name = $1, category = $2, description = $3, price = $4, updated_at = now()
              WHERE id = $5 RETURNING updated_at`

	args := []any{p.Name, p.Category, p.Description, p.Price, p.ID}

	// Execute the query
	err := m.DB.QueryRow(query, args...).Scan(&p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("edit failed: record not found")
		}
		return err
	}

	return nil
}

func (m ProductModel) Delete(id int64) error {
	query := `DELETE FROM products WHERE id = $1`
	result, err := m.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("record not found")
	}

	return nil
}
