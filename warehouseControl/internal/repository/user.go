package repository

import (
	"context"
	"fmt"

	appErrors "github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/errors"
	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/models"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"
)

type userRepo struct {
	db  *dbpg.DB
}

func NewUserRepository(db *dbpg.DB) UserRepository {
	return &userRepo{
		db:  db,
	}
}

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	const query = `
		SELECT id, email, name, role, created_at
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", appErrors.ErrItemNotFound, err)
	}

	return user, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	const query = `
		SELECT id, email, name, role, created_at
		FROM users
		WHERE email = $1
	`

	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", appErrors.ErrItemNotFound, err)
	}

	return user, nil
}

func (r *userRepo) GetAll(ctx context.Context, limit, offset int) ([]*models.User, error) {
	const query = `
		SELECT id, email, name, role, created_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", appErrors.ErrDatabaseQuery, err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		if err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Name,
			&user.Role,
			&user.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", appErrors.ErrDatabaseQuery, err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", appErrors.ErrDatabaseQuery, err)
	}

	return users, nil
}
