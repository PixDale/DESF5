package entity

type Produto struct {
	ID        int64   `json:"id"`
	Nome      string  `json:"nome"`
	Descricao string  `json:"descricao"`
	Preco     float64 `json:"preco"`
}

func (p *Produto) Validate() error {
	if p.Nome == "" {
		return NewValidationError("nome", "nome is required")
	}
	if p.Preco <= 0 {
		return NewValidationError("preco", "preco must be greater than zero")
	}
	return nil
}
