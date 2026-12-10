package Random

// THIS IS AI AND YOU CAN CRY ABOUT IT YOU LITTLE SHIT.
// THIS IS AI AND YOU CAN CRY ABOUT IT YOU LITTLE SHIT.
// THIS IS AI AND YOU CAN CRY ABOUT IT YOU LITTLE SHIT.

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Connect() {
	var err error

	DB, err = sql.Open("mysql", "root:bee@tcp(127.0.0.1:3306)/fortnite")

	if err != nil {
		log.Fatal(err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to MySQL")
}

func CreateAccount(username string, accountID string, email string) error {
	_, err := DB.Exec(
		"INSERT INTO accounts (username, account_id, email) VALUES (?, ?, ?)",
		username,
		accountID,
		email,
	)

	return err
}

func GetAccount(accountID string) {
	var username string
	var email string

	err := DB.QueryRow(
		"SELECT username, email FROM accounts WHERE account_id = ?",
		accountID,
	).Scan(&username, &email)

	if err != nil {
		log.Println(err)
		return
	}

	log.Println(username)
	log.Println(email)
}
