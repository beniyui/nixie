package handler

import (
	"nixie/internal/config"
	"os"
)

// the operator
func Operation(c config.Context) {
	err := general(c)
	if err != nil {
		fatalError(err)
		os.Exit(1)
	}
}
