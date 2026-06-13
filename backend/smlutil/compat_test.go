package smlutil

import (
	"testing"

	"github.com/arloliu/go-secs/sml"
)

func TestNormalizeCompatBoolAlias(t *testing.T) {
	input := `S2F37 W
<L
	<Bool False>
	<Bool[1] True>
	<A "<Bool False>">
>.`

	got := NormalizeCompat(input)
	want := `S2F37 W
<L
	<BOOLEAN False>
	<BOOLEAN[1] True>
	<A "<Bool False>">
>.`
	if got != want {
		t.Fatalf("NormalizeCompat() mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestNormalizeCompatBoolAliasParses(t *testing.T) {
	input := `S2F37 W
<L
	<Bool False>
	<L>
>.`

	msgs, err := sml.ParseHSMS(NormalizeCompat(input))
	if err != nil {
		t.Fatalf("ParseHSMS(NormalizeCompat(input)) error = %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("ParseHSMS(NormalizeCompat(input)) messages = %d, want 1", len(msgs))
	}
}
