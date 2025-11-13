package repository

import (
	"database/sql"
	"errors"
	"github.com/KosovAndrey/todo"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/require"
)

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock, *sqlx.DB) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	sqlxDB := sqlx.NewDb(db, "postgres")
	return db, mock, sqlxDB
}

func TestAuthPostgres_CreateUser(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewAuthPostgres(sqlxDB)

	user := todo.User{
		Name:     "Test User",
		Username: "testuser",
		Password: "hashed_password",
	}

	query := `INSERT INTO users \(name, username, password_hash\) values \(\$1, \$2, \$3\) RETURNING id`

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(user.Name, user.Username, user.Password).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

		id, err := repo.CreateUser(user)
		require.NoError(t, err)
		require.Equal(t, 1, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(user.Name, user.Username, user.Password).
			WillReturnError(errors.New("database error"))

		id, err := repo.CreateUser(user)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestAuthPostgres_GetUser(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewAuthPostgres(sqlxDB)

	username := "testuser"
	password := "hashed_password"
	query := `SELECT id FROM users WHERE username=\$1 AND password_hash=\$2`

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(username, password).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

		user, err := repo.GetUser(username, password)
		require.NoError(t, err)
		require.Equal(t, 1, user.Id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("user_not_found", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(username, password).
			WillReturnError(sql.ErrNoRows)

		user, err := repo.GetUser(username, password)
		require.Error(t, err)
		require.Equal(t, 0, user.Id)
		require.ErrorIs(t, err, ErrUserNotFound)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(username, password).
			WillReturnError(errors.New("database error"))

		user, err := repo.GetUser(username, password)
		require.Error(t, err)
		require.Equal(t, 0, user.Id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
