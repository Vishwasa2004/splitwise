package repository

import (
	"database/sql"
	"fmt"
	"splitwise/interfaces"
	"splitwise/models"
)

type groupRepository struct {
	db *sql.DB
}

func NewGroupRepository(db *sql.DB) interfaces.GroupRepository {
	return &groupRepository{db:db}
}

func (r *groupRepository) Create(group *models.Group) error {
	query := `
		INSERT INTO groups (name, description, created_by)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := r.db.QueryRow(query, group.Name, group.Description, group.CreatedBy).Scan(&group.ID, &group.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create group: %w", err)
	}
	return nil
}

func (r *groupRepository) GetByID(id int) (*models.Group, error) {
	query := `SELECT id, name, description, created_by, created_at FROM groups WHERE id = $1`

	group := &models.Group{}

	err:= r.db.QueryRow(query,id).Scan(
		&group.ID, &group.Name, &group.Description, &group.CreatedBy, &group.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("group not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get group: %w",err)
	}
	return group, nil
}

func (r *groupRepository) GetAll() ([]models.Group, error){
	query := `SELECT id, name, description, created_by, created_at FROM groups ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get groups:%w", err)
	}
	defer rows.Close()

	var groups []models.Group
	for rows.Next() {
		var group models.Group
		if  err:=rows.Scan(&group.ID, &group.Name, &group.Description, &group.CreatedBy, &group.CreatedAt); err != nil{
			return nil, fmt.Errorf("failed to scan group: %w", err)
		}
		groups = append(groups, group)
	}

	return groups, nil
}

func (r *groupRepository) Delete(id int) error{
	query := `Delete FROM groups WHERE id = $1`

	results, err := r.db.Exec(query, id);
	if err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}
	rows, err := results.RowsAffected()
	if err != nil{
		return fmt.Errorf("group not found")
	}

	if rows == 0 {
		return  fmt.Errorf("gourp not found")
	}

	return nil
}

func (r *groupRepository) AddMember(groupID, userID int) error {
	query := `INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`

	_, err := r.db.Exec(query, groupID, userID)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}
	return nil

}

func (r *groupRepository) RemoveMember(groupID, userID int) error{
	query := `DELETE FROM group_members WHERE group_id = $1 AND user_id = $2`

	result, err := r.db.Exec(query, groupID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0{
		return fmt.Errorf("member not found in group")
	}

	return nil
}


func (r *groupRepository) GetMembers(groupID int) ([]models.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.created_at 
		FROM users u
		INNER JOIN group_members gm ON u.id = gm.user_id
		WHERE gm.group_id = $1
		ORDER BY gm.joined_at`

	rows, err := r.db.Query(query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get members: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	return users, nil
}

func (r *groupRepository) IsMember(groupID, userID int) (bool,error) {
	query := `SELECT COUNT(*) FROM group_members WHERE group_id = $1 AND user_id = $2`

	var count int
	err := r.db.QueryRow(query, groupID, userID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check membership: %w", err)
	}
	return count > 0, nil
}