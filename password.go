// Package password — практична робота № 4, варіант 4 «password_ok».
// Автор: Жуковська Ірина, група З-41, номер у журналі 14.
package password

import "unicode"

// Author — підпис автора модуля.
const Author = "Жуковська Ірина, З-41"

// Межі довжини пароля (включно).
const (
	MinLen = 8
	MaxLen = 32
)

// Причини відмови. Порожній рядок означає, що пароль прийнято.
const (
	ReasonOK       = ""
	ReasonTooShort = "закороткий: потрібно щонайменше 8 символів"
	ReasonTooLong  = "задовгий: допускається не більше 32 символів"
	ReasonHasSpace = "містить пробіл"
	ReasonNoLetter = "немає жодної літери"
	ReasonNoDigit  = "немає жодної цифри"
)

// PasswordOK перевіряє пароль за правилом варіанта 4:
// довжина 8…32 символи, є хоча б одна літера і одна цифра, немає пробілу.
// Повертає ok=true і порожню причину, якщо пароль прийнято,
// інакше ok=false і причину відмови.
func PasswordOK(password string) (ok bool, reason string) {
	runes := []rune(password)
	switch {
	case len(runes) < MinLen:
		return false, ReasonTooShort
	case len(runes) > MaxLen:
		return false, ReasonTooLong
	}
	hasLetter, hasDigit := false, false
	for _, r := range runes {
		if unicode.IsSpace(r) {
			return false, ReasonHasSpace
		}
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter {
		return false, ReasonNoLetter
	}
	if !hasDigit {
		return false, ReasonNoDigit
	}
	return true, ReasonOK
}
