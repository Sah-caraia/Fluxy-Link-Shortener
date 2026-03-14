package dbhandler

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"shortener/internal/errs"
	"shortener/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

func GetLongURL(url string) (string, *models.AltError) {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Fatalf("\nErro ao abrir a conexão com o database: %s\n", err)
	}
	CheckTableUrl(db)
	res := models.DBResponse{}
	query := `
SELECT longurl FROM urls WHERE shorturl = ?
`
	err = db.QueryRow(query, url).Scan(&res.UrlOriginal)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", errs.URLNotFound
		}
		fmt.Println(err)
		return "", errs.UnknownError
	}
	return res.UrlOriginal, nil
}
