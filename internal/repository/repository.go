package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/BenBera/crud-api/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, p *domain.Product) error
	GetByID(ctx context.Context, id int64) (*domain.Product, error)
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]domain.Product, error)
}

type repository struct {
	db    *sql.DB
	redis *redis.Client
}

func NewRepository(db *sql.DB, rdb *redis.Client) Repository {
	return &repository{db: db, redis: rdb}
}

func (r *repository) Create(ctx context.Context, p *domain.Product) error {
	query := `INSERT INTO products (name, description, price, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	
	result, err := r.db.ExecContext(ctx, query, p.Name, p.Description, p.Price, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}
	
	p.ID, err = result.LastInsertId()
	return err
}

func (r *repository) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	// Try Redis first
	cacheKey := fmt.Sprintf("product:%d", id)
	val, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var p domain.Product
		if err := json.Unmarshal([]byte(val), &p); err == nil {
			return &p, nil
		}
	}

	// Database fallback
	query := `SELECT id, name, description, price, created_at, updated_at FROM products WHERE id = ?`
	var p domain.Product
	err = r.db.QueryRowContext(ctx, query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Update cache
	if data, err := json.Marshal(p); err == nil {
		r.redis.Set(ctx, cacheKey, data, time.Hour)
	}

	return &p, nil
}

func (r *repository) Update(ctx context.Context, p *domain.Product) error {
	query := `UPDATE products SET name = ?, description = ?, price = ?, updated_at = ? WHERE id = ?`
	p.UpdatedAt = time.Now()
	
	_, err := r.db.ExecContext(ctx, query, p.Name, p.Description, p.Price, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%d", p.ID)
	r.redis.Del(ctx, cacheKey)
	
	return nil
}

func (r *repository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM products WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	// Invalidate cache
	cacheKey := fmt.Sprintf("product:%d", id)
	r.redis.Del(ctx, cacheKey)
	
	return nil
}

func (r *repository) List(ctx context.Context) ([]domain.Product, error) {
	query := `SELECT id, name, description, price, created_at, updated_at FROM products`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}
