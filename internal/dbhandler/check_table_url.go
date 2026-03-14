package dbhandler

import (
	"database/sql"
	"log"
)

func CheckTableUrl(db *sql.DB) {
	query := `
CREATE TABLE IF NOT EXISTS urls (
	shorturl TEXT NOT NULL,
	longurl TEXT NOT NULL
)
`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatalf("\nErro ao criar a tabela 'urls': %s\n", err)
	}
}
