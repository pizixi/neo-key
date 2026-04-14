package util

import "golang.org/x/crypto/bcrypt"

type PasswordUtil struct {
	plain bool
}

func NewPasswordUtil(plain bool) *PasswordUtil {
	return &PasswordUtil{plain: plain}
}

func (p *PasswordUtil) Encode(raw string) (string, error) {
	if p.plain {
		return raw, nil
	}
	encoded, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

func (p *PasswordUtil) Matches(raw, encoded string) bool {
	if p.plain {
		return raw == encoded
	}
	return bcrypt.CompareHashAndPassword([]byte(encoded), []byte(raw)) == nil
}
