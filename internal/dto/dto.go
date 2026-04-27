package dto

// Auth DTOs
type SignUpRequest struct {
	FIO      string  `json:"fio" validate:"required,min=1,max=150"`
	Birthday *string `json:"birthday,omitempty" validate:"omitempty,datetime=2006-01-02"`
	GenderID int     `json:"gender_id" validate:"required,min=1"`
	Email    string  `json:"email" validate:"required,email,max=50"`
	Password string  `json:"password" validate:"required,min=6"`
}

type SignInRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// User DTOs
type UserResponse struct {
	ID        int     `json:"id"`
	FIO       string  `json:"fio"`
	Birthday  *string `json:"birthday,omitempty"`
	GenderID  int     `json:"gender_id"`
	Email     string  `json:"email"`
	CreatedAt string  `json:"created_at"`
}

type UpdateUserRequest struct {
	FIO      string  `json:"fio" validate:"required,min=1,max=150"`
	Birthday *string `json:"birthday,omitempty" validate:"omitempty,datetime=2006-01-02"`
	GenderID int     `json:"gender_id" validate:"required,min=1"`
}

// Film DTOs
type FilmResponse struct {
	ID            int                `json:"id"`
	Name          string             `json:"name"`
	Country       *CountryResponse   `json:"country,omitempty"`
	Duration      *int               `json:"duration,omitempty"`
	YearOfIssue   int                `json:"year_of_issue"`
	Age           *int               `json:"age,omitempty"`
	LinkImg       *string            `json:"link_img,omitempty"`
	LinkKinopoisk *string            `json:"link_kinopoisk,omitempty"`
	LinkVideo     string             `json:"link_video"`
	Categories    []CategoryResponse `json:"categories,omitempty"`
	RatingAvg     *float64           `json:"rating_avg,omitempty"`
	ReviewCount   *int               `json:"review_count,omitempty"`
	CreatedAt     string             `json:"created_at"`
}

type FilmListResponse struct {
	Films      []FilmResponse `json:"films"`
	TotalCount int            `json:"total_count"`
	Page       int            `json:"page"`
	Size       int            `json:"size"`
}

type FilmFilters struct {
	CategoryID *int    `json:"category_id,omitempty"`
	CountryID  *int    `json:"country_id,omitempty"`
	Search     *string `json:"search,omitempty"`
	SortBy     *string `json:"sort_by,omitempty"`    // name, year, rating
	SortOrder  *string `json:"sort_order,omitempty"` // asc, desc
	Page       int     `json:"page" validate:"min=1"`
	Size       int     `json:"size" validate:"min=1,max=100"`
}

// Category DTOs
type CategoryResponse struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID *int   `json:"parent_id,omitempty"`
}

type GenderResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Country DTOs
type CountryResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Review DTOs
type ReviewResponse struct {
	ID         int           `json:"id"`
	FilmID     int           `json:"film_id"`
	User       *UserResponse `json:"user,omitempty"`
	Message    string        `json:"message"`
	CreatedAt  string        `json:"created_at"`
	IsApproved bool          `json:"is_approved"`
}

type CreateReviewRequest struct {
	FilmID  int    `json:"film_id" validate:"required,min=1"`
	Message string `json:"message" validate:"required,min=1,max=1000"`
}

type ReviewListResponse struct {
	Reviews    []ReviewResponse `json:"reviews"`
	TotalCount int              `json:"total_count"`
	Page       int              `json:"page"`
	Size       int              `json:"size"`
}

// Rating DTOs
type RatingResponse struct {
	ID     int `json:"id"`
	FilmID int `json:"film_id"`
	Ball   int `json:"ball"`
}

type CreateRatingRequest struct {
	FilmID int `json:"film_id" validate:"required,min=1"`
	Ball   int `json:"ball" validate:"required,min=0,max=10"`
}

type RatingListResponse struct {
	Ratings    []RatingResponse `json:"ratings"`
	TotalCount int              `json:"total_count"`
	Page       int              `json:"page"`
	Size       int              `json:"size"`
}

// Pagination DTOs
type PaginationRequest struct {
	Page int `json:"page" validate:"min=1"`
	Size int `json:"size" validate:"min=1,max=100"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
}
