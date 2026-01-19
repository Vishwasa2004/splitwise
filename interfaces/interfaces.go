package interfaces

import "splitwise/models"

type UserRepository interface {
	Create(user *models.User) error
	GetByID(id int) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetAll() ([]models.User, error)
	Delete(id int) error
}

type GroupRepository interface {
	Create(group *models.Group) error
	GetByID(id int) (*models.Group, error)
	GetAll() ([]models.Group, error)
	Delete(id int) error
	AddMember(groupID, userID int) error
	RemoveMember(groupID, userID int) error
	GetMembers(groupID int) ([]models.User, error)
	IsMember(groupID, userID int) (bool, error)
}

type ExpenseRepository interface {
	Create(expense *models.Expense, splits []models.ExpenseSplitInfo) error
	GetByID(id int) (*models.Expense, error)
	GetByGroupID(groupID int) ([]models.Expense, error)
	GetSplits(expenseID int) ([]models.ExpenseSplit, error)
	Delete(id int) error
}

type BalanceRepository interface {
	GetByGroupAndUser(groupID, userID int) (*models.Balance, error)
	GetByGroup(groupID int) ([]models.Balance, error)
	GetByUser(userID int) ([]models.Balance, error)
	UpdateBalance(groupID, userID int, amount float64) error
	UpsertBalance(balance *models.Balance) error
}

type SettlementRepository interface {
	Create(settlement *models.Settlement) error
	GetByID(id int) (*models.Settlement, error)
	GetByGroup(groupID int) ([]models.Settlement, error)
	GetByUser(userID int) ([]models.Settlement, error)
}
