package auth

type RequestOTPPayload struct {
	Phone string `json:"phone" validate:"required"`
}

type VerifyOTPPayload struct {
	Phone string `json:"phone" validate:"required"`
	Code  string `json:"code" validate:"required,len=6"`
}

type VerifyOTPResponse struct {
	AccessToken       string `json:"access_token,omitempty"`
	RefreshToken      string `json:"refresh_token,omitempty"`
	RegistrationToken string `json:"registration_token,omitempty"`
	Customer          any    `json:"customer,omitempty"`
	IsNew             bool   `json:"is_new"`
}

type RegisterPayload struct {
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name"`
	Email     string `json:"email,omitempty" validate:"omitempty,email"`
	Birthday  string `json:"birthday,omitempty"`
}

type RegisterResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Customer     any    `json:"customer"`
}

type AdminLoginPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AdminLoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Admin        any    `json:"admin"`
}

type RefreshPayload struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"` // seconds until access_token expires
}
