package repository

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/KosovAndrey/todo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestTodoItemPostgres_Create(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoItemPostgres(sqlxDB)

	listId := 1
	item := todo.TodoItem{
		Title:       "Test Item",
		Description: "Test Description",
		Done:        false,
	}

	t.Run("success", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_items \(title, description\) values \(\$1, \$2\) RETURNING id`).
			WithArgs(item.Title, item.Description).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectExec(`INSERT INTO lists_items \(list_id, item_id\) values \(\$1, \$2\)`).
			WithArgs(listId, 1).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		id, err := repo.Create(listId, item)
		require.NoError(t, err)
		require.Equal(t, 1, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("begin_transaction_error", func(t *testing.T) {
		mock.ExpectBegin().WillReturnError(errors.New("begin error"))

		id, err := repo.Create(listId, item)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insert_item_error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_items \(title, description\) values \(\$1, \$2\) RETURNING id`).
			WithArgs(item.Title, item.Description).
			WillReturnError(errors.New("insert error"))
		mock.ExpectRollback()

		id, err := repo.Create(listId, item)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insert_lists_items_error", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectQuery(`INSERT INTO todo_items \(title, description\) values \(\$1, \$2\) RETURNING id`).
			WithArgs(item.Title, item.Description).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectExec(`INSERT INTO lists_items \(list_id, item_id\) values \(\$1, \$2\)`).
			WithArgs(listId, 1).
			WillReturnError(errors.New("insert error"))
		mock.ExpectRollback()

		id, err := repo.Create(listId, item)
		require.Error(t, err)
		require.Equal(t, 0, id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoItemPostgres_GetAll(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoItemPostgres(sqlxDB)

	userId := 1
	listId := 1
	query := `SELECT ti\.id, ti\.title, ti\.description, ti\.done FROM todo_items ti INNER JOIN lists_items li on li\.item_id = ti\.id\s+INNER JOIN users_lists ul on ul\.list_id = li\.list_id WHERE li\.list_id = \$1 AND ul\.user_id = \$2`

	t.Run("success", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "title", "description", "done"}).
			AddRow(1, "Item 1", "Description 1", false).
			AddRow(2, "Item 2", "Description 2", true)

		mock.ExpectQuery(query).
			WithArgs(listId, userId).
			WillReturnRows(rows)

		items, err := repo.GetAll(userId, listId)
		require.NoError(t, err)
		require.Len(t, items, 2)
		require.Equal(t, 1, items[0].Id)
		require.Equal(t, "Item 1", items[0].Title)
		require.False(t, items[0].Done)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty_result", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "title", "description", "done"})

		mock.ExpectQuery(query).
			WithArgs(listId, userId).
			WillReturnRows(rows)

		items, err := repo.GetAll(userId, listId)
		require.NoError(t, err)
		require.Len(t, items, 0)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(listId, userId).
			WillReturnError(errors.New("database error"))

		items, err := repo.GetAll(userId, listId)
		require.Error(t, err)
		require.Nil(t, items)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoItemPostgres_GetById(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoItemPostgres(sqlxDB)

	userId := 1
	itemId := 1
	query := `SELECT ti\.id, ti\.title, ti\.description, ti\.done FROM todo_items ti INNER JOIN lists_items li on li\.item_id = ti\.id\s+INNER JOIN users_lists ul on ul\.list_id = li\.list_id WHERE ti\.id = \$1 AND ul\.user_id = \$2`

	t.Run("success", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(itemId, userId).
			WillReturnRows(sqlmock.NewRows([]string{"id", "title", "description", "done"}).
				AddRow(1, "Test Item", "Test Description", false))

		item, err := repo.GetById(userId, itemId)
		require.NoError(t, err)
		require.Equal(t, 1, item.Id)
		require.Equal(t, "Test Item", item.Title)
		require.False(t, item.Done)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("item_not_found", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(itemId, userId).
			WillReturnError(sql.ErrNoRows)

		item, err := repo.GetById(userId, itemId)
		require.Error(t, err)
		require.Equal(t, 0, item.Id)
		require.ErrorIs(t, err, ErrItemNotFound)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectQuery(query).
			WithArgs(itemId, userId).
			WillReturnError(errors.New("database error"))

		item, err := repo.GetById(userId, itemId)
		require.Error(t, err)
		require.Equal(t, 0, item.Id)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoItemPostgres_Delete(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoItemPostgres(sqlxDB)

	userId := 1
	itemId := 1
	query := `DELETE FROM todo_items ti USING lists_items li, users_lists ul\s+WHERE ti\.id = li\.item_id AND li\.list_id = ul\.list_id AND ul\.user_id = \$1 AND ti\.id = \$2`

	t.Run("success", func(t *testing.T) {
		mock.ExpectExec(query).
			WithArgs(userId, itemId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Delete(userId, itemId)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectExec(query).
			WithArgs(userId, itemId).
			WillReturnError(errors.New("database error"))

		err := repo.Delete(userId, itemId)
		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestTodoItemPostgres_Update(t *testing.T) {
	db, mock, sqlxDB := newMockDB(t)
	defer db.Close()

	repo := NewTodoItemPostgres(sqlxDB)

	userId := 1
	itemId := 1
	title := "Updated Title"
	input := todo.UpdateItemInput{
		Title: &title,
	}

	t.Run("success_update_title", func(t *testing.T) {
		mock.ExpectExec(`UPDATE todo_items ti SET title=\$1 FROM lists_items li, users_lists ul\s+WHERE ti\.id = li\.item_id AND li\.list_id = ul\.list_id AND ul\.user_id = \$2 AND ti\.id = \$3`).
			WithArgs(title, userId, itemId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(userId, itemId, input)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success_update_done", func(t *testing.T) {
		done := true
		input := todo.UpdateItemInput{
			Done: &done,
		}

		mock.ExpectExec(`UPDATE todo_items ti SET done=\$1 FROM lists_items li, users_lists ul\s+WHERE ti\.id = li\.item_id AND li\.list_id = ul\.list_id AND ul\.user_id = \$2 AND ti\.id = \$3`).
			WithArgs(done, userId, itemId).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := repo.Update(userId, itemId, input)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database_error", func(t *testing.T) {
		mock.ExpectExec(`UPDATE todo_items ti SET title=\$1 FROM lists_items li, users_lists ul\s+WHERE ti\.id = li\.item_id AND li\.list_id = ul\.list_id AND ul\.user_id = \$2 AND ti\.id = \$3`).
			WithArgs(title, userId, itemId).
			WillReturnError(errors.New("database error"))

		err := repo.Update(userId, itemId, input)
		require.Error(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
