package models

// CreateUserRequest defines the POST /users request body contract
type CreateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UpdateUserRequest defines the PUT /users/:id request body contract
type UpdateUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

// UserResponse defines the POST /users and PUT /users/:id success response contract (no age field)
type UserResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
}

// UserWithAgeResponse defines the GET /users/:id and GET /users success response contract
type UserWithAgeResponse struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age"`
}

// PaginatedUsersResponse defines the GET /users paginated response structure
type PaginatedUsersResponse struct {
	Page       int                   `json:"page"`
	Limit      int                   `json:"limit"`
	Total      int64                 `json:"total"`
	TotalPages int                   `json:"total_pages"`
	Data       []UserWithAgeResponse `json:"data"`
}

// ErrorResponse defines the standard error payload contract
type ErrorResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}
