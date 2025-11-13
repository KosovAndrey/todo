package repository

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/KosovAndrey/todo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestTodoListPostgres_Create(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoListPostgres(sqlxDB)

	userId := 1
	list := todo.TodoList{
		Title:       "Test List",
		Description: "Test Description",
	}

	t.Run("success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_lists \(title, description\) VALUES \(\$1, \$2\) RETURNING id`).
			WithArgs(list.Title, list.Description).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectExec(`INSERT INTO users_lists \(user_id, list_id\) VALUES \(\$1, \$2\)`).
			WithArgs(userId, 1).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		id, err := repo.Create(userId, list)
		require.NoError(t, err)
		require.Equal(t, 1, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("begin_transaction_error", func(t *testing.T) {
		mock.ExpectBegin().WillReturnError(errors.New("begin error"))

		id, err := repo.Create(userId, list)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insert_list_error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_lists \(title, description\) VALUES \(\$1, \$2\) RETURNING id`).
			WithArgs(list.Title, list.Description).
			WillReturnError(errors.New("insert error"))
		mock.ExpectRollback()

		id, err := repo.Create(userId, list)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insert_users_lists_error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_lists \(title, description\) VALUES \(\$1, \$2\) RETURNING id`).
			WithArgs(list.Title, list.Description).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectExec(`INSERT INTO users_lists \(user_id, list_id\) VALUES \(\$1, \$2\)`).
			WithArgs(userId, 1).
			WillReturnError(errors.New("insert error"))
		mock.ExpectRollback()

		id, err := repo.Create(userId, list)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoListPostgres_GetAll(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoListPostgres(sqlxDB)

	userId := 1
	query := `SELECT tl.id, tl.title, tl.description FROM todo_lists tl INNER JOIN users_lists ul on tl.id = ul.list_id WHERE ul.user_id = \$1`

	t.Run("success", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "title", "description"}).
			AddRow(1, "List 1", "Description 1").
			AddRow(2, "List 2", "Description 2")

		mock.ExpectQuery(query).
			WithArgs(userId).
			WillReturnRows(rows)

		lists, err := repo.GetAll(userId)
		require.NoError(t, err)
		require.Len(t, lists, 2)
		require.Equal(t, 1, lists[0].Id)
		require.Equal(t, "List 1", lists[0].Title)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty_result", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "title", "description"})

		mock.ExpectQuery(query).
			WithArgs(userId).
			WillReturnRows(rows)

		lists, err := repo.GetAll(userId)
		require.NoError(t, err)
		require.Len(t, lists, 0)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(userId).
			WillReturnError(errors.New("database error"))

		lists, err := repo.GetAll(userId)
		require.Error(t, err)
		require.Nil(t, lists)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoListPostgres_GetById(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoListPostgres(sqlxDB)

	userId := 1
	listId := 1
	query := `SELECT tl\.id, tl\.title, tl\.description FROM todo_lists tl\s+INNER JOIN users_lists ul on tl\.id = ul\.list_id WHERE ul\.user_id = \$1 AND ul\.list_id = \$2`

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(userId, listId).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "description"}).
				AddRow(1, "Test List", "Test Description"))

		list, err := repo.GetById(userId, listId)
		require.NoError(t, err)
		require.Equal(t, 1, list.Id)
		require.Equal(t, "Test List", list.Title)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("list_not_found", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(userId, listId).
			WillReturnError(sql.ErrNoRows)

		list, err := repo.GetById(userId, listId)
		require.Error(t, err)
		require.Equal(t, 0, list.Id)
		require.ErrorIs(t, err, ErrListNotFound)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(userId, listId).
			WillReturnError(errors.New("database error"))

		list, err := repo.GetById(userId, listId)
		require.Error(t, err)
		require.Equal(t, 0, list.Id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoListPostgres_Delete(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoListPostgres(sqlxDB)

	userId := 1
	listId := 1
	query := `DELETE FROM todo_lists tl USING users_lists ul WHERE tl.id = ul.list_id AND ul.user_id=\$1 AND ul.list_id=\$2`

	t.Run("success", func(t *testing.T) {
		mock.ExpectExec(query).
			WithArgs(userId, listId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Delete(userId, listId)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectExec(query).
			WithArgs(userId, listId).
			WillReturnError(errors.New("database error"))

		err := repo.Delete(userId, listId)
		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoListPostgres_Update(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoListPostgres(sqlxDB)

	userId := 1
	listId := 1
	title := "Updated Title"
	input := todo.UpdateListInput{
		Title: &title,
	}

	t.Run("success", func(t *testing.T) {
		mock.ExpectExec(`UPDATE todo_lists tl SET title=\$1 FROM users_lists ul WHERE tl.id = ul.list_id AND ul.list_id=\$2 AND ul.user_id=\$3`).
			WithArgs(title, listId, userId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(userId, listId, input)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("update_description", func(t *testing.T) {
		description := "Updated Description"
		input := todo.UpdateListInput{
			Description: &description,
		}

		mock.ExpectExec(`UPDATE todo_lists tl SET description=\$1 FROM users_lists ul WHERE tl.id = ul.list_id AND ul.list_id=\$2 AND ul.user_id=\$3`).
			WithArgs(description, listId, userId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(userId, listId, input)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectExec(`UPDATE todo_lists tl SET title=\$1 FROM users_lists ul WHERE tl.id = ul.list_id AND ul.list_id=\$2 AND ul.user_id=\$3`).
			WithArgs(title, listId, userId).
			WillReturnError(errors.New("database error"))

		err := repo.Update(userId, listId, input)
		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
