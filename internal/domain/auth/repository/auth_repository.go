package repository

import (
    "database/sql"
    "errors"
    "api-my-project/internal/domain/auth/model"
)

type AuthRepository interface {
    CreateUser(user model.User) error
    FindByEmail(email string) (model.User, error)
	GetUserByUsername(username string) (model.User, error)
}

type authRepository struct {
    db *sql.DB
}

func NewAuthRepository(db *sql.DB) AuthRepository {
    return &authRepository{db: db}
}

func (r *authRepository) CreateUser(user model.User) error {
    query := `INSERT INTO users (username, email, password, role_id, status)
              VALUES ($1, $2, $3, $4, 'active')`
    _, err := r.db.Exec(query, user.Username, user.Email, user.Password, user.RoleID)
    return err
}

func (r *authRepository) FindByEmail(email string) (model.User, error) {
    var user model.User
    query := `SELECT id_user, username, email, password, role_id FROM users WHERE email = $1`
    row := r.db.QueryRow(query, email)
    err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.RoleID)
    if err != nil {
        if err == sql.ErrNoRows {
            return user, errors.New("user not found")
        }
        return user, err
    }
    return user, nil
}

func (r *authRepository) GetUserByUsername(username string) (model.User, error) {
    var user model.User
    query := `SELECT id_user, username, email, password, role_id FROM users WHERE username = $1`
    row := r.db.QueryRow(query, username)
    err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.RoleID)
    if err != nil {
        if err == sql.ErrNoRows {
            return user, errors.New("user not found")
        }
        return user, err
    }
    return user, nil
}
