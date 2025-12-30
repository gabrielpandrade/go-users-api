package user

import "database/sql"

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(name string) (int64, error) {
	result, err := r.db.Exec(
		"INSERT INTO users(name) VALUES (?)",
		name,
	)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *Repository) Count() (int, error) {
	var count int

	err := r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	
	return count, err
}