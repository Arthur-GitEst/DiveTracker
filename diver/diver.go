package diver

import (
	"errors"
	"strings"
)

type Diver struct {
	CPF  string
	Name string
	Role Role
}

func New(cpf, name string, role Role) (*Diver, error) {
	cpf = cleanCPF(cpf)
	name = strings.TrimSpace(name)
	if cpf == "" || name == "" || role == "" {
		return nil, errors.New("cpf, name, and role cannot be empty")
	}

	if !IsCPFValid(cpf) {
		return nil, errors.New("invalid cpf format")
	}

	return &Diver{CPF: cpf, Name: name, Role: role}, nil
}
