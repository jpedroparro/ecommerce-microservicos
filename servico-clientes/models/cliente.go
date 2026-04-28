package models

import "time"

type Cliente struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	Nome     string    `json:"nome"`
	Email    string    `json:"email"`
	Telefone string    `json:"telefone"`
	Endereco string    `json:"endereco"`
	CriadoEm time.Time `json:"criado_em"`
}
