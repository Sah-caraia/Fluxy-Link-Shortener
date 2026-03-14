package errs

import "shortener/internal/models"

var (
	URLNotFound = &models.AltError{
		Code: 404,
		Message: "URL Not Found!",
	}

	DBUrlInsert = &models.AltError{
		Code: 500,
		Message: "The URL Could Not Be Saved.",
	}
)
