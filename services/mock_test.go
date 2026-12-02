package services

import (
	"assisko/models"
	"context"
)

type mockStore struct {
	// поля для SimpleSaveAtDB
	saveErr    error
	saveID     int
	savedHuman models.Human
	saveCalled bool

	//поля для GetByID
	getHuman models.Human // заготовка: что вернет мок
	getErr   error        // заготовка: какую ошибку вернет мок
	getIDArg int          // запомнили, какой ID запросили у мока

	// поля для GetUserByUsername
	getUser        models.User
	getUserErr     error
	getUsernameArg string

	// для GetAll(){}
	getAllHumans []models.Human
	getAllErr    error
	getAllCalled bool

	// для CreateUser
	createUser         int
	createUserErr      error
	createUserUserName string
	createUserPassword string
}

func (m *mockStore) SimpleSaveAtDB(ctx context.Context, p models.Human) (int, error) {
	m.savedHuman = p
	m.saveCalled = true
	return m.saveID, m.saveErr
}
func (m *mockStore) GetByID(ctx context.Context, id int) (models.Human, error) {
	m.getIDArg = id
	return m.getHuman, m.getErr
}
func (m *mockStore) GetAll(ctx context.Context) ([]models.Human, error) {
	m.getAllCalled = true
	return m.getAllHumans, m.getAllErr
}
func (m *mockStore) CreateUser(ctx context.Context, username, password string) (int, error) {
	m.createUserUserName = username
	m.createUserPassword = password
	return m.createUser, m.createUserErr
}
func (m *mockStore) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	m.getUsernameArg = username
	return m.getUser, m.getUserErr
}

// мок для очереди
type mockQueue struct {
	tasks []Task
	err   error
}

func (m *mockQueue) Enqueue(task Task) error {
	m.tasks = append(m.tasks, task)
	return m.err
}
