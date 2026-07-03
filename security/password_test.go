package security

import (
	"fmt"
	"testing"
)

func TestHashPassword(t *testing.T) {
	pw := "SISWA_TEST"
	hash, err := HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(hash)
	t.Log(hash)
}
