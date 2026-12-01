package service

import "testing"

func TestValidateRegisterInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		email    string
		password string
		wantErr  bool
	}{
		{"valid input", "Farrel", "farrel@mail.com", "password123", false},
		{"name too short", "Fa", "farrel@mail.com", "password123", true},
		{"invalid email", "Farrel", "bukan-email", "password123", true},
		{"password too short", "Farrel", "farrel@mail.com", "123", true},
		{"all invalid", "F", "bukan-email", "123", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRegisterInput(tt.input, tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRegisterInput() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateLoginInput(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{"valid input", "farrel@mail.com", "password123", false},
		{"invalid email", "bukan-email", "password123", true},
		{"empty password", "farrel@mail.com", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateLoginInput(tt.email, tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateLoginInput() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"  Farrel@MAIL.com  ", "farrel@mail.com"},
		{"ALREADY@LOWER.com", "already@lower.com"},
	}

	for _, tt := range tests {
		got := NormalizeEmail(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
