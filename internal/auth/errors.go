package auth

import "errors"

var (
	ErrInvalidCredentials = errors.New("auth: credenciais inválidas")
	ErrUserNotFound       = errors.New("auth: usuário não encontrado")
	ErrWeakPassword       = errors.New("auth: senha não atende aos requisitos mínimos")
	ErrSamePassword       = errors.New("auth: nova senha igual à atual")
)
