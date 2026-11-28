package auth

import "golang.org/x/crypto/bcrypt"

// bcrypt só considera os primeiros 72 bytes; quem chama deve limitar o tamanho.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
