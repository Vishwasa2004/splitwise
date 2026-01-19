package repository

import (
	"database/sql"
	"fmt"
	"splitwise/interfaces"
	"splitwise/models"
)

type settlementRepository struct {
	db *sql.DB
}

func NewSettlementRepository(db *sql.DB) interfaces.SettlementRepository {
	return &settlementRepository{db: db}
}

func (r *settlementRepository) Create(settlement *models.Settlement) error {
	query := `
		INSERT INTO settlements (group_id, payer_id, receiver_id, amount) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, settled_at`

	err := r.db.QueryRow(query, settlement.GroupID, settlement.PayerID,
		settlement.ReceiverID, settlement.Amount).
		Scan(&settlement.ID, &settlement.SettledAt)
	if err != nil {
		return fmt.Errorf("failed to create settlement: %w", err)
	}
	return nil
}

func (r *settlementRepository) GetByID(id int) (*models.Settlement, error) {
	query := `
		SELECT id, group_id, payer_id, receiver_id, amount, settled_at 
		FROM settlements 
		WHERE id = $1`

	settlement := &models.Settlement{}
	err := r.db.QueryRow(query, id).Scan(
		&settlement.ID, &settlement.GroupID, &settlement.PayerID,
		&settlement.ReceiverID, &settlement.Amount, &settlement.SettledAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("settlement not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get settlement: %w", err)
	}
	return settlement, nil
}

func (r *settlementRepository) GetByGroup(groupID int) ([]models.Settlement, error) {
	query := `
		SELECT id, group_id, payer_id, receiver_id, amount, settled_at 
		FROM settlements 
		WHERE group_id = $1 
		ORDER BY settled_at DESC`

	rows, err := r.db.Query(query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get settlements: %w", err)
	}
	defer rows.Close()

	var settlements []models.Settlement
	for rows.Next() {
		var settlement models.Settlement
		if err := rows.Scan(&settlement.ID, &settlement.GroupID, &settlement.PayerID,
			&settlement.ReceiverID, &settlement.Amount, &settlement.SettledAt); err != nil {
			return nil, fmt.Errorf("failed to scan settlement: %w", err)
		}
		settlements = append(settlements, settlement)
	}

	return settlements, nil
}

func (r *settlementRepository) GetByUser(userID int) ([]models.Settlement, error) {
	query := `
		SELECT id, group_id, payer_id, receiver_id, amount, settled_at 
		FROM settlements 
		WHERE payer_id = $1 OR receiver_id = $1 
		ORDER BY settled_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get settlements: %w", err)
	}
	defer rows.Close()

	var settlements []models.Settlement
	for rows.Next() {
		var settlement models.Settlement
		if err := rows.Scan(&settlement.ID, &settlement.GroupID, &settlement.PayerID,
			&settlement.ReceiverID, &settlement.Amount, &settlement.SettledAt); err != nil {
			return nil, fmt.Errorf("failed to scan settlement: %w", err)
		}
		settlements = append(settlements, settlement)
	}

	return settlements, nil
}