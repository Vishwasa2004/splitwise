package services

import (
	"fmt"
	"splitwise/interfaces"
	"splitwise/models"
)

type UserService struct {
	repo interfaces.UserRepository
}

func NewUserService(repo interfaces.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(req models.CreateUserRequest) (*models.User, error) {
	if req.Name == "" || req.Email == "" {
		return nil, fmt.Errorf("name and email are required")
	}

	user := &models.User{
		Name:  req.Name,
		Email: req.Email,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetUser(id int) (*models.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) DeleteUser(id int) error {
	return s.repo.Delete(id)
}

type GroupService struct {
	groupRepo interfaces.GroupRepository
	userRepo  interfaces.UserRepository
}

func NewGroupService(groupRepo interfaces.GroupRepository, userRepo interfaces.UserRepository) *GroupService {
	return &GroupService{
		groupRepo: groupRepo,
		userRepo:  userRepo,
	}
}

func (s *GroupService) CreateGroup(req models.CreateGroupRequest) (*models.Group, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("group name is required")
	}

	if _, err := s.userRepo.GetByID(req.CreatedBy); err != nil {
		return nil, fmt.Errorf("creator user not found")
	}

	group := &models.Group{
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   req.CreatedBy,
	}

	if err := s.groupRepo.Create(group); err != nil {
		return nil, err
	}

	if err := s.groupRepo.AddMember(group.ID, req.CreatedBy); err != nil {
		return nil, fmt.Errorf("failed to add creator as member: %w", err)
	}

	return group, nil
}

func (s *GroupService) GetGroup(id int) (*models.Group, error) {
	return s.groupRepo.GetByID(id)
}

func (s *GroupService) GetAllGroups() ([]models.Group, error) {
	return s.groupRepo.GetAll()
}

func (s *GroupService) DeleteGroup(id int) error {
	return s.groupRepo.Delete(id)
}

func (s *GroupService) AddMember(groupID, userID int) error {
	if _, err := s.groupRepo.GetByID(groupID); err != nil {
		return fmt.Errorf("group not found")
	}

	if _, err := s.userRepo.GetByID(userID); err != nil {
		return fmt.Errorf("user not found")
	}

	return s.groupRepo.AddMember(groupID, userID)
}

func (s *GroupService) RemoveMember(groupID, userID int) error {
	return s.groupRepo.RemoveMember(groupID, userID)
}

func (s *GroupService) GetMembers(groupID int) ([]models.User, error) {
	return s.groupRepo.GetMembers(groupID)
}

type ExpenseService struct {
	expenseRepo interfaces.ExpenseRepository
	balanceRepo interfaces.BalanceRepository
	groupRepo   interfaces.GroupRepository
}

func NewExpenseService(expenseRepo interfaces.ExpenseRepository, balanceRepo interfaces.BalanceRepository, groupRepo interfaces.GroupRepository) *ExpenseService {
	return &ExpenseService{
		expenseRepo: expenseRepo,
		balanceRepo: balanceRepo,
		groupRepo:   groupRepo,
	}
}

func (s *ExpenseService) CreateExpense(req models.CreateExpenseRequest) (*models.Expense, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	if req.Description == "" {
		return nil, fmt.Errorf("description is required")
	}

	if len(req.SplitAmong) == 0 {
		return nil, fmt.Errorf("split information is required")
	}

	isMember, err := s.groupRepo.IsMember(req.GroupID, req.PaidBy)
	if err != nil || !isMember {
		return nil, fmt.Errorf("payer must be a group member")
	}

	var totalSplit float64
	for _, split := range req.SplitAmong {
		totalSplit += split.ShareAmount
	}

	if totalSplit != req.Amount {
		return nil, fmt.Errorf("split amounts must sum to total amount")
	}

	expense := &models.Expense{
		GroupID:     req.GroupID,
		PaidBy:      req.PaidBy,
		Amount:      req.Amount,
		Description: req.Description,
	}

	if err := s.expenseRepo.Create(expense, req.SplitAmong); err != nil {
		return nil, err
	}

	if err := s.balanceRepo.UpdateBalance(req.GroupID, req.PaidBy, req.Amount); err != nil {
		return nil, fmt.Errorf("failed to update payer balance: %w", err)
	}

	for _, split := range req.SplitAmong {
		if err := s.balanceRepo.UpdateBalance(req.GroupID, split.UserID, -split.ShareAmount); err != nil {
			return nil, fmt.Errorf("failed to update split balance: %w", err)
		}
	}

	return expense, nil
}

func (s *ExpenseService) GetExpense(id int) (*models.Expense, error) {
	return s.expenseRepo.GetByID(id)
}

func (s *ExpenseService) GetGroupExpenses(groupID int) ([]models.Expense, error) {
	return s.expenseRepo.GetByGroupID(groupID)
}

func (s *ExpenseService) GetExpenseSplits(expenseID int) ([]models.ExpenseSplit, error) {
	return s.expenseRepo.GetSplits(expenseID)
}

type BalanceService struct {
	repo interfaces.BalanceRepository
}

func NewBalanceService(repo interfaces.BalanceRepository) *BalanceService {
	return &BalanceService{repo: repo}
}

func (s *BalanceService) GetGroupBalances(groupID int) ([]models.Balance, error) {
	return s.repo.GetByGroup(groupID)
}

func (s *BalanceService) GetUserBalances(userID int) ([]models.Balance, error) {
	return s.repo.GetByUser(userID)
}

type SettlementService struct {
	settlementRepo interfaces.SettlementRepository
	balanceRepo    interfaces.BalanceRepository
}

func NewSettlementService(settlementRepo interfaces.SettlementRepository, balanceRepo interfaces.BalanceRepository) *SettlementService {
	return &SettlementService{
		settlementRepo: settlementRepo,
		balanceRepo:    balanceRepo,
	}
}

func (s *SettlementService) CreateSettlement(req models.CreateSettlementRequest) (*models.Settlement, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	if req.PayerID == req.ReceiverID {
		return nil, fmt.Errorf("payer and receiver must be different")
	}

	settlement := &models.Settlement{
		GroupID:    req.GroupID,
		PayerID:    req.PayerID,
		ReceiverID: req.ReceiverID,
		Amount:     req.Amount,
	}

	if err := s.settlementRepo.Create(settlement); err != nil {
		return nil, err
	}

	if err := s.balanceRepo.UpdateBalance(req.GroupID, req.PayerID, req.Amount); err != nil {
		return nil, fmt.Errorf("failed to update payer balance: %w", err)
	}

	if err := s.balanceRepo.UpdateBalance(req.GroupID, req.ReceiverID, -req.Amount); err != nil {
		return nil, fmt.Errorf("failed to update receiver balance: %w", err)
	}

	return settlement, nil
}

func (s *SettlementService) GetGroupSettlements(groupID int) ([]models.Settlement, error) {
	return s.settlementRepo.GetByGroup(groupID)
}

func (s *SettlementService) GetUserSettlements(userID int) ([]models.Settlement, error) {
	return s.settlementRepo.GetByUser(userID)
}
