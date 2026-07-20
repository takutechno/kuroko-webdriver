package browser

import (
	"log"
	"os"
)

var browserDebug = os.Getenv("KWD_DEBUG") == "1"

func debugf(format string, args ...any) {
	if !browserDebug {
		return
	}
	log.Printf("[kwd/browser] "+format, args...)
}
