package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-backend-task/db/sqlc"
	"go-backend-task/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
)

type MockUserRepository struct {
	users      map[int32]db.User
	nextID     int32
	shouldFail bool
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:  make(map[int32]db.User),
		nextID: 1,
	}
}

func (m *MockUserRepository) CreateUser(ctx context.Context, name string, dob time.Time) (db.User, error) {
	if m.shouldFail {
		return db.User{}, errors.New("database error")
	}
	u := db.User{
		ID:   m.nextID,
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	}
	m.users[u.ID] = u
	m.nextID++
	return u, nil
}

func (m *MockUserRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	if m.shouldFail {
		return db.User{}, errors.New("database error")
	}
	u, exists := m.users[id]
	if !exists {
		return db.User{}, errors.New("no rows in result set")
	}
	return u, nil
}

func (m *MockUserRepository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (db.User, error) {
	if m.shouldFail {
		return db.User{}, errors.New("database error")
	}
	u, exists := m.users[id]
	if !exists {
		return db.User{}, errors.New("no rows in result set")
	}
	u.Name = name
	u.Dob = pgtype.Date{Time: dob, Valid: true}
	m.users[id] = u
	return u, nil
}

func (m *MockUserRepository) DeleteUser(ctx context.Context, id int32) error {
	if m.shouldFail {
		return errors.New("database error")
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) ListUsers(ctx context.Context, limit, offset int32) ([]db.User, error) {
	if m.shouldFail {
		return nil, errors.New("database error")
	}
	var res []db.User
	var keys []int32
	for k := range m.users {
		keys = append(keys, k)
	}

	// Simple sort
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	start := int(offset)
	end := start + int(limit)
	if start >= len(keys) {
		return []db.User{}, nil
	}
	if end > len(keys) {
		end = len(keys)
	}

	for _, k := range keys[start:end] {
		res = append(res, m.users[k])
	}
	return res, nil
}

func (m *MockUserRepository) CountUsers(ctx context.Context) (int64, error) {
	if m.shouldFail {
		return 0, errors.New("database error")
	}
	return int64(len(m.users)), nil
}

func TestCreateUser(t *testing.T) {
	repo := NewMockUserRepository()
	svc := NewUserService(repo)

	// Test case 1: Valid User Creation
	req := models.CreateUserRequest{
		Name: "Alice",
		DOB:  "1990-05-10",
	}
	res, err := svc.CreateUser(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if res.Name != "Alice" || res.DOB != "1990-05-10" || res.ID != 1 {
		t.Errorf("Unexpected user response: %+v", res)
	}

	// Test case 2: Invalid DOB Format
	reqBadDOB := models.CreateUserRequest{
		Name: "Bob",
		DOB:  "10-05-1990",
	}
	_, err = svc.CreateUser(context.Background(), reqBadDOB)
	if !errors.Is(err, ErrInvalidDOB) {
		t.Errorf("Expected ErrInvalidDOB, got %v", err)
	}

	// Test case 3: Future DOB
	tomorrowStr := time.Now().Add(24 * time.Hour).Format("2006-01-02")
	reqFutureDOB := models.CreateUserRequest{
		Name: "Charlie",
		DOB:  tomorrowStr,
	}
	_, err = svc.CreateUser(context.Background(), reqFutureDOB)
	if !errors.Is(err, ErrFutureDOB) {
		t.Errorf("Expected ErrFutureDOB, got %v", err)
	}
}

func TestGetUserByID(t *testing.T) {
	repo := NewMockUserRepository()
	svc := NewUserService(repo)

	// Seed user
	req := models.CreateUserRequest{
		Name: "Alice",
		DOB:  "1990-05-10",
	}
	created, _ := svc.CreateUser(context.Background(), req)

	// Test case 1: Retrieve User & Calculate Age
	res, err := svc.GetUserByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if res.Name != "Alice" || res.DOB != "1990-05-10" {
		t.Errorf("Unexpected user: %+v", res)
	}
	// Verify age is calculated and is > 0
	if res.Age <= 0 {
		t.Errorf("Expected positive age calculation, got %d", res.Age)
	}

	// Test case 2: Not Found
	_, err = svc.GetUserByID(context.Background(), 999)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestUpdateUser(t *testing.T) {
	repo := NewMockUserRepository()
	svc := NewUserService(repo)

	// Seed user
	req := models.CreateUserRequest{
		Name: "Alice",
		DOB:  "1990-05-10",
	}
	created, _ := svc.CreateUser(context.Background(), req)

	// Test case 1: Successful Update
	updateReq := models.UpdateUserRequest{
		Name: "Alice Updated",
		DOB:  "1991-03-15",
	}
	res, err := svc.UpdateUser(context.Background(), created.ID, updateReq)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if res.Name != "Alice Updated" || res.DOB != "1991-03-15" {
		t.Errorf("Unexpected updated response: %+v", res)
	}

	// Test case 2: Update Non-existent User
	_, err = svc.UpdateUser(context.Background(), 999, updateReq)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestDeleteUser(t *testing.T) {
	repo := NewMockUserRepository()
	svc := NewUserService(repo)

	// Seed user
	req := models.CreateUserRequest{
		Name: "Alice",
		DOB:  "1990-05-10",
	}
	created, _ := svc.CreateUser(context.Background(), req)

	// Test case 1: Successful Delete
	err := svc.DeleteUser(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify deleted
	_, err = svc.GetUserByID(context.Background(), created.ID)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected user to be deleted, but found or got err %v", err)
	}

	// Test case 2: Delete Non-existent User
	err = svc.DeleteUser(context.Background(), 999)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected ErrUserNotFound, got %v", err)
	}
}

func TestListUsers(t *testing.T) {
	repo := NewMockUserRepository()
	svc := NewUserService(repo)

	// Seed multiple users
	_, _ = svc.CreateUser(context.Background(), models.CreateUserRequest{Name: "User 1", DOB: "1990-01-01"})
	_, _ = svc.CreateUser(context.Background(), models.CreateUserRequest{Name: "User 2", DOB: "1991-02-02"})
	_, _ = svc.CreateUser(context.Background(), models.CreateUserRequest{Name: "User 3", DOB: "1992-03-03"})

	// Test case 1: Paginated Listing - Page 1 Limit 2
	res, err := svc.ListUsers(context.Background(), 1, 2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res.Data) != 2 {
		t.Errorf("Expected 2 users, got %d", len(res.Data))
	}
	if res.Page != 1 || res.Limit != 2 || res.Total != 3 || res.TotalPages != 2 {
		t.Errorf("Unexpected pagination metadata: %+v", res)
	}
	if res.Data[0].Name != "User 1" || res.Data[1].Name != "User 2" {
		t.Errorf("Unexpected user order or data: %+v", res.Data)
	}

	// Test case 2: Paginated Listing - Page 2 Limit 2
	res2, err := svc.ListUsers(context.Background(), 2, 2)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res2.Data) != 1 {
		t.Errorf("Expected 1 user, got %d", len(res2.Data))
	}
	if res2.Data[0].Name != "User 3" {
		t.Errorf("Unexpected user: %+v", res2.Data)
	}
}
