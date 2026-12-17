package dal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"userapp/internal/userapp/logic"

	"github.com/jmoiron/sqlx"
)

type MySQLUserRepository struct {
	db *sqlx.DB
}

func newMySQLUserRepository(
	db *sqlx.DB,
) *MySQLUserRepository {
	return &MySQLUserRepository{
		db: db,
	}
}

type userMySQLRow struct {
	ID         int       `db:"id"`
	FirstName  string    `db:"first_name"`
	MiddleName *string   `db:"middle_name"`
	LastName   string    `db:"last_name"`
	Age        int       `db:"age"`
	Email      string    `db:"email"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

func (r *MySQLUserRepository) GetByID(ctx context.Context, id int) (*logic.User, error) {
	const query = `SELECT * FROM users WHERE id=?`

	var row userMySQLRow
	err := r.db.QueryRowxContext(ctx, query, id).StructScan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, logic.SetEndUserMsg(logic.ErrUserNotFound, "User not found!")
	}
	if err != nil {
		return nil, fmt.Errorf("select: %w", err)
	}

	return &logic.User{
		ID:         row.ID,
		FirstName:  row.FirstName,
		MiddleName: row.MiddleName,
		LastName:   row.LastName,
		Age:        row.Age,
		Email:      row.Email,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}, nil
}

func (r *MySQLUserRepository) CheckExistsByEmail(ctx context.Context, email string) (bool, error) {
	const query = "SELECT COUNT(*) FROM users WHERE email=?"

	var count int
	err := r.db.QueryRowContext(ctx, query, email).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("select: %w", err)
	}

	return count > 0, nil
}

func (r *MySQLUserRepository) Create(ctx context.Context, user *logic.NewUser) (int, error) {
	const query = `
		INSERT INTO users (
			first_name,
			middle_name,
			last_name,
			age,
			email
		) VALUES (?, ?, ?, ?, ?)`

	args := []any{
		user.FirstName,
		user.MiddleName,
		user.LastName,
		user.Age,
		user.Email,
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("insert: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get last insert id: %w", err)
	}

	return int(id), nil
}
