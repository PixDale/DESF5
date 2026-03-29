package entity

type Cliente struct {
	ID       int64  `json:"id"`
	Nome     string `json:"nome"`
	Email    string `json:"email"`
	Telefone string `json:"telefone"`
}

func (c *Cliente) Validate() error {
	if c.Nome == "" {
		return NewValidationError("nome", "nome is required")
	}
	if c.Email == "" {
		return NewValidationError("email", "email is required")
	}
	return nil
}
