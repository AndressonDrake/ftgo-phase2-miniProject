package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Deposit   float64   `json:"deposit"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Username string `json:"username" required:"true"`
	Email    string `json:"email"    required:"true"`
	Password string `json:"password" required:"true"`
}

type LoginRequest struct {
	Email    string `json:"email"    required:"true"`
	Password string `json:"password" required:"true"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type DepositRequest struct {
	Amount float64 `json:"amount"`
}
