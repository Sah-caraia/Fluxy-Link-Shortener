package errs

import "shortener/internal/models"

var (
	UnknownError = &models.AltError{
		Code: 500,
		Message: "An Error Has Been Ocurred!",
	}
)
