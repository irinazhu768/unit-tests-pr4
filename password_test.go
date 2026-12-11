package password

import "testing"

// Кожен тест побудовано за схемою AAA: Arrange — Act — Assert.

func TestValidPasswordIsAccepted(t *testing.T) {
	// Arrange
	pwd := "Odesa2026"
	// Act
	ok, reason := PasswordOK(pwd)
	// Assert
	if !ok || reason != ReasonOK {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (true, \"\")", pwd, ok, reason)
	}
}

func TestSevenCharsIsRejectedAsTooShort(t *testing.T) {
	pwd := "abc1234" // 7 символів
	ok, reason := PasswordOK(pwd)
	if ok || reason != ReasonTooShort {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (false, %q)", pwd, ok, reason, ReasonTooShort)
	}
}

func TestEightCharsOnLowerBoundIsAccepted(t *testing.T) {
	pwd := "abcd1234" // рівно 8 символів — межа входить
	ok, reason := PasswordOK(pwd)
	if !ok || reason != ReasonOK {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (true, \"\")", pwd, ok, reason)
	}
}

func TestPasswordWithSpaceIsRejected(t *testing.T) {
	pwd := "pass word1"
	ok, reason := PasswordOK(pwd)
	if ok || reason != ReasonHasSpace {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (false, %q)", pwd, ok, reason, ReasonHasSpace)
	}
}

func TestPasswordWithoutDigitIsRejected(t *testing.T) {
	pwd := "OnlyLetters"
	ok, reason := PasswordOK(pwd)
	if ok || reason != ReasonNoDigit {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (false, %q)", pwd, ok, reason, ReasonNoDigit)
	}
}

func TestPasswordWithoutLetterIsRejected(t *testing.T) {
	pwd := "1234567890"
	ok, reason := PasswordOK(pwd)
	if ok || reason != ReasonNoLetter {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (false, %q)", pwd, ok, reason, ReasonNoLetter)
	}
}

// Межі верхньої довжини: 32 приймається, 33 — ні.
func TestUpperLengthBound(t *testing.T) {
	cases := []struct {
		name   string
		pwd    string
		ok     bool
		reason string
	}{
		{"32 символи на межі приймаються", "a1234567890123456789012345678901", true, ReasonOK},
		{"33 символи відхиляються як задовгі", "a12345678901234567890123456789012", false, ReasonTooLong},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, reason := PasswordOK(c.pwd)
			if ok != c.ok || reason != c.reason {
				t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (%v, %q)", c.pwd, ok, reason, c.ok, c.reason)
			}
		})
	}
}

func TestCyrillicLettersCountAsLetters(t *testing.T) {
	pwd := "Пароль2026" // 10 символів кирилицею і цифрами
	ok, reason := PasswordOK(pwd)
	if !ok || reason != ReasonOK {
		t.Fatalf("PasswordOK(%q) = (%v, %q), очікувалось (true, \"\")", pwd, ok, reason)
	}
}
