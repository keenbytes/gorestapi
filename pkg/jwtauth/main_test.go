package jwtauth

import (
	"os"
	"testing"

	"go.miko.gs/gocrud/pkg/gocrudtest"
)

func TestMain(m *testing.M) {
	os.Exit(gocrudtest.CheckLeaks(m.Run()))
}
