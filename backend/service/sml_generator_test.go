package service

import (
	"testing"

	"hh_eap_simualator/models"
)

func TestBuildS2F37AllEventUsesEmptyList(t *testing.T) {
	got := buildS2F37(false)
	want := "S2F37 W\n<L\n\t<Bool False>\n\t<L\n\t>\n>."
	if got != want {
		t.Fatalf("buildS2F37(false) mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestBuildS1F3UsesAllMatchingVIDs(t *testing.T) {
	vids := []models.ChecklistVID{
		{VID: 1500, Name: "LP1AccessMode"},
		{VID: 1501, Name: "LP2AccesMode"},
		{VID: 1400, Name: "LP1TransferState"},
	}

	got := buildS1F3(filterVIDsByName(vids, "accessmode", "accesmode"), "U4")
	want := "S1F3 W\n<L\n\t<U4 1500>\n\t<U4 1501>\n>\n."
	if got != want {
		t.Fatalf("buildS1F3 access mode mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}
