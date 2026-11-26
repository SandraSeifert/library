package main

import "testing"

func TestValidateISBN13(t *testing.T) {
	tests := []struct {
		name    string
		isbn    string
		wantErr bool
	}{
		{"gültig", "9783421070562", false},
		{"leer ist erlaubt", "", false},
		{"falsche Prüfziffer", "9783421070563", true},
		{"zu kurz", "123", true},
		{"Buchstabe mittendrin", "97834210705X2", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateISBN13(tc.isbn)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateISBN13(%q): Fehler = %v, wantErr = %v", tc.isbn, err, tc.wantErr)
			}
		})
	}
}

func TestNormalizeISBN(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"13-stellig unverändert", "9783421070562", "9783421070562", false},
		{"13-stellig mit Bindestrichen", "978-3-421-07056-2", "9783421070562", false},
		{"ISBN-10 wird umgerechnet", "0-306-40615-2", "9780306406157", false},
		{"ISBN-10 mit X", "080442957X", "9780804429573", false},
		{"ISBN-10 mit kleinem x", "080442957x", "9780804429573", false},
		{"leer bleibt leer", "", "", false},
		{"ISBN-10 falsche Prüfsumme", "0306406153", "", true},
		{"ISBN-13 falsche Prüfziffer", "9783421070563", "", true},
		{"falsche Länge", "12345", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeISBN(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NormalizeISBN(%q): Fehler = %v, wantErr = %v", tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("NormalizeISBN(%q) = %q, erwartet %q", tc.in, got, tc.want)
			}
		})
	}
}
