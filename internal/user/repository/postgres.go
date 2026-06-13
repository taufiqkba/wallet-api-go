package repository

import (
	"context"
	"errors"

	"github.com/taufiqkba/wallet-api/internal/user/domain"
	"gorm.io/gorm"
)

type postgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{
		db: db,
	}
}

func (r *postgresUserRepository) Create(ctx context.Context, user *domain.User) error {
	// query := `INSERT INTO users (id, name, email, password, crated_At) VALUES ($1, $2, $3, $4, $5)`

	// _, err := r.db.ExecContext(ctx, query, user.ID, user.Name, user.Email, user.Password)
	// if err != nil {
	// 	return err
	// }
	// return nil
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *postgresUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	// query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
	// user := &domain.User{}

	// err := r.db.QueryRowContext(ctx, query, id).Scan(
	// 	&user.ID,
	// 	&user.Name,
	// 	&user.Email,
	// 	&user.CreatedAt,
	// )

	// if err != nil {
	// 	if errors.Is(err, sql.ErrNoRows) {
	// 		return nil, errors.New("user not found")
	// 	}
	// 	return nil, err
	// }
	// return user, nil

	user := &domain.User{}
	err := r.db.WithContext(ctx).First(user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (r *postgresUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	// query := `SELECT id, name, email, password, created_at FROM users WHERE email = $1`

	// user := &domain.User{}
	// err := r.db.QueryRowContext(ctx, query, email).Scan(
	// 	&user.ID,
	// 	&user.Name,
	// 	&user.Email,
	// 	&user.Password,
	// 	&user.CreatedAt,
	// )

	// if err != nil {
	// 	if errors.Is(err, sql.ErrNoRows) {
	// 		return nil, errors.New("user not found")
	// 	}
	// 	return nil, err
	// }
	// return user, nil
	user := &domain.User{}
	err := r.db.WithContext(ctx).Where("email = ?", email).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	return user, nil
}
