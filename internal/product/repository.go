package product

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	List(ctx context.Context, filter ListFilter) ([]Product, int, error)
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
