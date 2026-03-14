package dbhandler

import (
	"database/sql"
	"shortener/internal/errs"
	"shortener/internal/models"
	"shortener/internal/utils"

	_ "github.com/mattn/go-sqlite3"
)

func InsertUrl(url string) (string, *models.AltError) {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		return "", errs.DBUrlInsert
	}
	CheckTableUrl(db)
	urlCurta := utils.GerarUrl()
	query := `
INSERT INTO urls (
	shorturl,
	longurl
) VALUES (?, ?)
`
	_, err = db.Exec(query, urlCurta, url)
	if err != nil {
		return "", errs.DBUrlInsert
	}
	return urlCurta, nil
}
