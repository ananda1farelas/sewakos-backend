package service

import (
	"github.com/ananda1farelas/sewakos-backend/app/model"
	"reflect"
	"testing"
)

func TestNormalizeFacilities(t *testing.T) {
	got := NormalizeFacilities([]string{" WiFi ", "wifi", "AC", ""})
	want := []string{"WiFi", "AC"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
func TestValidateRoom(t *testing.T) {
	v := &model.Room{Code: "A-01", Name: "Kamar A", GenderType: "putra", PricePerMonth: 100000}
	if err := ValidateRoom(v); err != nil {
		t.Fatal(err)
	}
	v.PricePerMonth = 0
	if ValidateRoom(v) == nil {
		t.Fatal("expected invalid price")
	}
}
func TestCanDeleteRoom(t *testing.T) {
	if CanDeleteRoom(true) {
		t.Fatal("room with active rental must not be deleted")
	}
	if !CanDeleteRoom(false) {
		t.Fatal("room without active rental should be deletable")
	}
}