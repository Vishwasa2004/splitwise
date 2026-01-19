package repository

import (
	"database/sql"
	"fmt"
	"splitwise/interfaces"
	"splitwise/models"
	"time"
)

type balanceRepository struct {
	db *sql.DB
}

func NewBalanceRepository(db *sql.DB) interfaces.BalanceRepository {
	return &balanceRepository{db: db}
}

func (r *balanceRepository) GetByGroupAndUser(groupID, userID int) (*models.Balance, error) {
	query := `
		SELECT id, group_id, user_id, net_balance, updated_at 
		FROM balances 
		WHERE group_id = $1 AND user_id = $2`

	balance := &models.Balance{}
	err := r.db.QueryRow(query, groupID, userID).Scan(
		&balance.ID, &balance.GroupID, &balance.UserID, &balance.NetBalance, &balance.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("balance not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	return balance, nil
}

func (r *balanceRepository) GetByGroup(groupID int) ([]models.Balance, error) {
	query := `
		SELECT id, group_id, user_id, net_balance, updated_at 
		FROM balances 
		WHERE group_id = $1 
		ORDER BY net_balance DESC`

	rows, err := r.db.Query(query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}
	defer rows.Close()

	var balances []models.Balance
	for rows.Next() {
		var balance models.Balance
		if err := rows.Scan(&balance.ID, &balance.GroupID, &balance.UserID,
			&balance.NetBalance, &balance.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan balance: %w", err)
		}
		balances = append(balances, balance)
	}

	return balances, nil
}

func (r *balanceRepository) GetByUser(userID int) ([]models.Balance, error) {
	query := `
		SELECT id, group_id, user_id, net_balance, updated_at 
		FROM balances 
		WHERE user_id = $1 
		ORDER BY updated_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}
	defer rows.Close()

	var balances []models.Balance
	for rows.Next() {
		var balance models.Balance
		if err := rows.Scan(&balance.ID, &balance.GroupID, &balance.UserID,
			&balance.NetBalance, &balance.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan balance: %w", err)
		}
		balances = append(balances, balance)
	}

	return balances, nil
}

func (r *balanceRepository) UpdateBalance(groupID, userID int, amount float64) error {
	query := `
		INSERT INTO balances (group_id, user_id, net_balance, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (group_id, user_id) 
		DO UPDATE SET 
			net_balance = balances.net_balance + $3,
			updated_at = $4`

	_, err := r.db.Exec(query, groupID, userID, amount, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	return nil
}

func (r *balanceRepository) UpsertBalance(balance *models.Balance) error {
	query := `
		INSERT INTO balances (group_id, user_id, net_balance, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (group_id, user_id) 
		DO UPDATE SET 
			net_balance = $3,
			updated_at = $4
		RETURNING id`

	balance.UpdatedAt = time.Now()
	err := r.db.QueryRow(query, balance.GroupID, balance.UserID, balance.NetBalance, balance.UpdatedAt).
		Scan(&balance.ID)
	if err != nil {
		return fmt.Errorf("failed to upsert balance: %w", err)
	}
	return nil
}

