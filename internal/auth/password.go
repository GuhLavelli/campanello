package auth

import "golang.org/x/crypto/bcrypt"

const (
	MinPasswordLen = 8
	MaxPasswordLen = 72
	bcryptCost     = 12
)

func Hash(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

func Verify(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
