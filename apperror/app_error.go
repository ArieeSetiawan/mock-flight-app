package apperror

import (
	"flight-search/apperror/locales"
	"log"
	"math/rand"
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v2"
)

// AppError represents a standardized API error response.
// It includes an HTTP status code, localized message, and a unique error ID for tracing.
type AppError struct {
	Code    int    `json:"-"`
	Message string `json:"error"`
	ErrorId string `json:"error_id"`
}

func (e AppError) Error() string {
	return e.Message
}

// Send creates and sends a standardized error response.
//
// Behavior:
//   - Generates a unique error ID for tracing
//   - Resolves localized error message based on Accept-Language header
//   - Logs error details including stack trace
//   - Returns a JSON response with error message and error ID
//
// Params:
//   - c: Fiber context
//   - code: HTTP status code
//   - key: localization key for error message
//
// Response format:
//
//	{
//	  "error": "localized message",
//	  "error_id": "unique identifier"
//	}
func Send(c *fiber.Ctx, code int, key string) error {
	errorID := RandomString(9) // 7-char random string
	lang := c.Get("Accept-Language", "id")
	msg := locales.T(lang, key)
	log.Printf("ErrorID: %s | Code: %d | Message: %s | Stack:\n%s",
		errorID,
		code,
		msg,
		debug.Stack(),
	)
	return c.Status(code).JSON(AppError{
		Code:    code,
		Message: msg,
		ErrorId: errorID,
	})
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func init() {
	rand.Seed(time.Now().UnixNano())
}

func RandomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
