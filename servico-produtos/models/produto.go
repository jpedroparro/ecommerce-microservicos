package models

import "time"

type Produto struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Nome      string    `json:"nome"`
	Descricao string    `json:"descricao"`
	Preco     float64   `json:"preco"`
	Estoque   int       `json:"estoque"`
	Categoria string    `json:"categoria"`
	CriadoEm  time.Time `json:"criado_em"`
}
