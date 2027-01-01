package product

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProductNotFound = errors.New("product not found")

type Repository interface {
	List(ctx context.Context, filter ListFilter) ([]Product, int, error)
	Create(ctx context.Context, sellerID string, input CreateInput) (Product, error)
	Delete(ctx context.Context, id string) error
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) List(ctx context.Context, filter ListFilter) ([]Product, int, error) {
	const countQuery = `
		SELECT COUNT(*)
		FROM products
		WHERE status = 'active'
		  AND ($1 = '' OR product_type = $1)
	`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, filter.ProductType).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	const listQuery = `
		SELECT
			id,
			seller_id,
			title,
			description,
			product_type,
			price_paise,
			condition,
			location,
			status,
			image_urls,
			created_at,
			updated_at
		FROM products
		WHERE status = 'active'
		  AND ($1 = '' OR product_type = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, listQuery, filter.ProductType, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID,
			&p.SellerID,
			&p.Title,
			&p.Description,
			&p.ProductType,
			&p.PricePaise,
			&p.Condition,
			&p.Location,
			&p.Status,
			&p.ImageURLs,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan product: %w", err)
		}

		if p.ImageURLs == nil {
			p.ImageURLs = []string{}
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate products: %w", err)
	}

	return products, total, nil
}

func (r *PostgresRepository) Create(ctx context.Context, sellerID string, input CreateInput) (Product, error) {
	const query = `
		INSERT INTO products (
			seller_id,
			title,
			description,
			product_type,
			price_paise,
			condition,
			location,
			image_urls
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING
			id
	`

	var p Product
	if err := r.pool.QueryRow(
		ctx,
		query,
		sellerID,
		input.Title,
		input.Description,
		input.ProductType,
		*input.PricePaise,
		input.Condition,
		input.Location,
		input.ImageURLs,
	).Scan(
		&p.ID,
		&p.SellerID,
		&p.Title,
		&p.Description,
		&p.ProductType,
		&p.PricePaise,
		&p.Condition,
		&p.Location,
		&p.Status,
		&p.ImageURLs,
		&p.CreatedAt,
		&p.UpdatedAt,
	); err != nil {
		return Product{}, fmt.Errorf("insert product: %w", err)
	}

	if p.ImageURLs == nil {
		p.ImageURLs = []string{}
	}

	return p, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id string) error {
	const query = `
		UPDATE products
		SET status = 'archived', updated_at = NOW()
		WHERE id = $1
		  AND status != 'archived'
	`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("archive product: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrProductNotFound
	}

	return nil
}
