package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Group struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   int       `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type GroupMember struct {
	GroupID  int       `json:"group_id"`
	UserID   int       `json:"user_id"`
	JoinedAt time.Time `json:"joined_at"`
}

type Expense struct {
	ID          int       `json:"id"`
	GroupID     int       `json:"group_id"`
	PaidBy      int       `json:"paid_by"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type ExpenseSplit struct {
	ID          int     `json:"id"`
	ExpenseID   int     `json:"expense_id"`
	UserID      int     `json:"user_id"`
	ShareAmount float64 `json:"share_amount"`
}

type Balance struct {
	ID         int       `json:"id"`
	GroupID    int       `json:"group_id"`
	UserID     int       `json:"user_id"`
	NetBalance float64   `json:"net_balance"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Settlement struct {
	ID         int       `json:"id"`
	GroupID    int       `json:"group_id"`
	PayerID    int       `json:"payer_id"`
	ReceiverID int       `json:"receiver_id"`
	Amount     float64   `json:"amount"`
	SettledAt  time.Time `json:"settled_at"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedBy   int    `json:"created_by"`
}

type AddGroupMemberRequest struct {
	GroupID int `json:"group_id"`
	UserID  int `json:"user_id"`
}

type CreateExpenseRequest struct {
	GroupID     int                `json:"group_id"`
	PaidBy      int                `json:"paid_by"`
	Amount      float64            `json:"amount"`
	Description string             `json:"description"`
	SplitAmong  []ExpenseSplitInfo `json:"split_among"`
}

type ExpenseSplitInfo struct {
	UserID      int     `json:"user_id"`
	ShareAmount float64 `json:"share_amount"`
}

type CreateSettlementRequest struct {
	GroupID    int     `json:"group_id"`
	PayerID    int     `json:"payer_id"`
	ReceiverID int     `json:"receiver_id"`
	Amount     float64 `json:"amount"`
}

type BalanceResponse struct {
	UserID     int    `json:"user_id"`
	UserName   string `json:"user_name"`
	GroupID    int    `json:"group_id"`
	GroupName  string `json:"group_name"`
	NetBalance string `json:"net_balance"`
}
