package customers

type CreateCustomerPayload struct {
	Phone     string `json:"phone" validate:"required"`
	Email     string `json:"email"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name"`
	Birthday  string `json:"birthday"` // "2006-01-02" format
}

type UpdateCustomerPayload struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Birthday  string `json:"birthday"`
}

type AdjustPointsPayload struct {
	Delta  int64  `json:"delta" validate:"required"`
	Reason string `json:"reason" validate:"required"`
}
