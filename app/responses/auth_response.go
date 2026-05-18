package responses

// UserResponse represents the user data in API responses
type UserResponse struct {
	ID    uint   `json:"id"`
	UID   string `json:"uid"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// LoginResponse represents the login response
type LoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}
