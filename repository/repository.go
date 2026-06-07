package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Konstantin-code-dv/weatherbot/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo {
	return &Repo{
		db: db,
	}
}

// получить город пользователя
func (r *Repo) GetUserCity(ctx context.Context, userID int64) (string, error) {
	var city string
	//Получение данных с БД - QueryRow
	row := r.db.QueryRow(ctx, "SELECT coalesce(city,'') FROM users WHERE id=$1", userID)
	err := row.Scan(&city)
	if err != nil {
		return "", fmt.Errorf("Ошибка произошла в GetUserCity.QueryRow", err)
	}
	return city, nil
}

// создание пользователя
func (r *Repo) CreatUser(ctx context.Context, userID int64) error {
	//Для записи в БД - Exec
	_, err := r.db.Exec(ctx, "INSERT INTO users(id)VALUES ($1)", userID)
	if err != nil {
		return fmt.Errorf("Ошибка произошла в CreatUser.Exec", err)
	}
	return nil
}

// изменить город юзера
func (r *Repo) UpdateCity(ctx context.Context, userID int64, city string) error {
	_, err := r.db.Exec(ctx, "UPDATE users SET city = $1 WHERE id = $2", city, userID)
	if err != nil {
		return fmt.Errorf("Ошибка произошла в UpdateCity.Exec", err)
	}
	return nil
}

// получение или создание пользователя
func (r *Repo) GetUser(ctx context.Context, userID int64) (*models.User, error) {
	user := models.User{}

	// Исправленный запрос: добавил created_at в SELECT
	row := r.db.QueryRow(ctx, "SELECT id, coalesce(city, ''), created_at FROM users WHERE id=$1", userID)

	// Передаем УКАЗАТЕЛИ на поля структуры
	err := row.Scan(&user.ID, &user.City, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("Ошибка произошла в GetUser.QueryRow: %w", err)
	}
	return &user, nil
}
