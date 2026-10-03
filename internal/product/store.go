package product

import (
	"context"
	"log/slog"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

type StoreProduct struct {
	db *pgxpool.Pool
}

func NewStoreProduct(db *pgxpool.Pool) *StoreProduct {
	return &StoreProduct{db: db}
}

func (s *StoreProduct) GetProducts(ctx context.Context) (*[]Product, error) {
	var products []Product
	rows, err := s.db.Query(ctx, "SELECT id, name, price, description, category, liters, product_img, status, size, related_id FROM products")
	if err != nil {
		slog.Error("error querying products", "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var product Product
		err := rows.Scan(&product.Id, &product.Name, &product.Price,
			&product.Description, &product.Category,
			&product.Liters, &product.ProductImg, &product.Status, &product.Size, &product.RelatedId)
		if err != nil {
			slog.Error("error scanning row", "error", err)
			return nil, err
		}
		products = append(products, product)
	}
	return &products, nil
}

func (s *StoreProduct) GetProductById(ctx context.Context, productId string) (*Product, error) {
	var product Product
	row := s.db.QueryRow(ctx, "SELECT id, name, price, description, category, liters, product_img, status, size, related_id FROM products WHERE id=$1", productId)
	err := row.Scan(&product.Id, &product.Name, &product.Price, &product.Description, &product.Category, &product.Liters, &product.ProductImg, &product.Status, &product.Size, &product.RelatedId)
	if err != nil {
		slog.Error("error scanning row", "error", err)
		return nil, err
	}
	return &product, nil
}

// GetProductsByIds devuelve un mapa id -> status para los productos dados.
func (s *StoreProduct) GetProductsByIds(ctx context.Context, ids []string) (map[string]bool, error) {
	products := make(map[string]bool)
	rows, err := s.db.Query(ctx, "SELECT id, status FROM products WHERE id = ANY($1)", ids)
	if err != nil {
		slog.Error("error querying products by ids", "error", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var status bool
		if err := rows.Scan(&id, &status); err != nil {
			slog.Error("error scanning product", "error", err)
			return nil, err
		}
		products[id] = status
	}
	return products, nil
}

func (s *StoreProduct) CreateProduct(ctx context.Context, product *Product) (string, error) {

	id := slugify(product.Name)
	_, err := s.db.Exec(ctx, "INSERT INTO products (id, name, price, description, category, liters, product_img, status, size) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)",
		id, product.Name, product.Price, product.Description, product.Category, product.Liters, product.ProductImg, product.Status, product.Size)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error creating product", err
	}
	return "Product created successfully", nil
}

func (s *StoreProduct) RelationateProducts(ctx context.Context, product *RelationateProduct) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE products SET related_id = $1 WHERE id=$2",
		product.Related_id, product.Id)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating product", err
	}
	return "Product updated successfully", nil
}

func (s *StoreProduct) UpdateProduct(ctx context.Context, product *Product, productId string) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE products SET name=$1, price=$2, description=$3, category=$4, liters=$5, product_img=$6, status=$7, size=$8 WHERE id=$9",
		product.Name, product.Price, product.Description, product.Category, product.Liters, product.ProductImg, product.Status, product.Size, productId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating product", err
	}
	return "Product updated successfully", nil
}

func (s *StoreProduct) DeleteProduct(ctx context.Context, productId string) (string, error) {
	_, err := s.db.Exec(ctx, "DELETE FROM products WHERE id=$1", productId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error deleting product", err
	}
	return "Product deleted successfully", nil
}

func (s *StoreProduct) UpdateProductStatus(ctx context.Context, productId string, status bool) (string, error) {
	_, err := s.db.Exec(ctx, "UPDATE products SET status=$1 WHERE id=$2", status, productId)
	if err != nil {
		slog.Error("error executing query", "error", err)
		return "Error updating product status", err
	}
	return "Product status updated successfully", nil
}

// slugify genera el id del producto: nombre en minúsculas, sin acentos
// (ñ → n), con espacios reemplazados por guiones, más "-" + tamaño.
func slugify(name string) string {
	t := transform.Chain(norm.NFD, transform.RemoveFunc(func(r rune) bool {
		return unicode.Is(unicode.Mn, r)
	}))
	normalized, _, err := transform.String(t, name)
	if err != nil {
		normalized = name
	}
	id := strings.ToLower(normalized)
	return strings.ReplaceAll(id, " ", "-")
}
