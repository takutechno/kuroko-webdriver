package cmd

import (
	"log"
	"os"
)

var cmdDebug = os.Getenv("KWD_DEBUG") == "1"

func debugf(format string, args ...any) {
	if !cmdDebug {
		return
	}
	log.Printf("[kwd/cmd] "+format, args...)
}
