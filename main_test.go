package onyx

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	profileOverride = profileTrueColor
	os.Exit(m.Run())
}
