package output

import (
	"encoding/json"
	"fmt"
	"os"
)

func JSON(v interface{}) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}

func Error(message string) {
	JSON(map[string]string{
		"status":  "error",
		"message": message,
	})
}

func TokenExpired(message string) {
	JSON(map[string]string{
		"status":  "token_expired",
		"message": message,
	})
	os.Exit(2)
}

func Fail(message string) {
	Error(message)
	os.Exit(1)
}

func Failf(format string, args ...interface{}) {
	Fail(fmt.Sprintf(format, args...))
}
