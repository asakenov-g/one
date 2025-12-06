package pgsql

import "database/sql"

type User struct {
	ID    int
	Name  string
	Email string
}

func CreateUser(db *sql.DB, u *User) error {
	_, err := db.Exec(
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		u.Name,
		u.Email,
	)
	return err
}

func GetUser(db *sql.DB, id int) (User, error) {
	var u User
	row := db.QueryRow("SELECT id,name,email FROM users WHERE id = $1", id)
	err := row.Scan(&u.ID, &u.Name, &u.Email)
	return u, err
}
