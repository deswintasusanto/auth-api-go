package dto

type RegisterRequest struct {
    Username string `json:"username" binding:"required"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
	RoleID   int    `json:"role_id" binding:"required"`
}
