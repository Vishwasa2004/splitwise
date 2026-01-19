package repository

import (
	"database/sql"
	"fmt"
	"splitwise/interfaces"
	"splitwise/models"
)

type expenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) interfaces.ExpenseRepository {
	return &expenseRepository{db: db}
}

func (r *expenseRepository) Create(expense *models.Expense, splits []models.ExpenseSplitInfo) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO expenses (group_id, paid_by, amount, description) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, created_at`

	err = tx.QueryRow(query, expense.GroupID, expense.PaidBy, expense.Amount, expense.Description).
		Scan(&expense.ID, &expense.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create expense: %w", err)
	}

	splitQuery := `INSERT INTO expense_splits (expense_id, user_id, share_amount) VALUES ($1, $2, $3)`
	for _, split := range splits {
		_, err := tx.Exec(splitQuery, expense.ID, split.UserID, split.ShareAmount)
		if err != nil {
			return fmt.Errorf("failed to create split: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *expenseRepository) GetByID(id int) (*models.Expense, error) {
	query := `
		SELECT id, group_id, paid_by, amount, description, created_at 
		FROM expenses 
		WHERE id = $1`

	expense := &models.Expense{}
	err := r.db.QueryRow(query, id).Scan(
		&expense.ID, &expense.GroupID, &expense.PaidBy, &expense.Amount,
		&expense.Description, &expense.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("expense not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get expense: %w", err)
	}
	return expense, nil
}

func (r *expenseRepository) GetByGroupID(groupID int) ([]models.Expense, error) {
	query := `
		SELECT id, group_id, paid_by, amount, description, created_at 
		FROM expenses 
		WHERE group_id = $1 
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get expenses: %w", err)
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var expense models.Expense
		if err := rows.Scan(&expense.ID, &expense.GroupID, &expense.PaidBy, &expense.Amount,
			&expense.Description, &expense.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan expense: %w", err)
		}
		expenses = append(expenses, expense)
	}

	return expenses, nil
}

func (r *expenseRepository) GetSplits(expenseID int) ([]models.ExpenseSplit, error) {
	query := `
		SELECT id, expense_id, user_id, share_amount 
		FROM expense_splits 
		WHERE expense_id = $1`

	rows, err := r.db.Query(query, expenseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get splits: %w", err)
	}
	defer rows.Close()

	var splits []models.ExpenseSplit
	for rows.Next() {
		var split models.ExpenseSplit
		if err := rows.Scan(&split.ID, &split.ExpenseID, &split.UserID, &split.ShareAmount); err != nil {
			return nil, fmt.Errorf("failed to scan split: %w", err)
		}
		splits = append(splits, split)
	}

	return splits, nil
}

func (r *expenseRepository) Delete(id int) error {
	query := `DELETE FROM expenses WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("expense not found")
	}

	return nil
}