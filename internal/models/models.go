package models

import "time"

type Gender struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type User struct {
	ID        int        `json:"id"`
	FIO       string     `json:"fio"`
	Birthday  *string    `json:"birthday,omitempty"`
	GenderID  int        `json:"gender_id"`
	Email     string     `json:"email"`
	Password  string     `json:"-"` // Don't serialize password
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Category struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	ParentID  *int       `json:"parent_id,omitempty"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Country struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Film struct {
	ID            int        `json:"id"`
	Name          string     `json:"name"`
	CountryID     int        `json:"country_id"`
	Duration      *int       `json:"duration,omitempty"`
	YearOfIssue   int        `json:"year_of_issue"`
	Age           *int       `json:"age,omitempty"`
	LinkImg       *string    `json:"link_img,omitempty"`
	LinkKinopoisk *string    `json:"link_kinopoisk,omitempty"`
	LinkVideo     string     `json:"link_video"`
	CreatedAt     time.Time  `json:"created_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
	// Additional fields for responses
	Country     *Country   `json:"country,omitempty"`
	Categories  []Category `json:"categories,omitempty"`
	RatingAvg   *float64   `json:"rating_avg,omitempty"`
	ReviewCount *int       `json:"review_count,omitempty"`
}

type Review struct {
	ID         int        `json:"id"`
	FilmID     int        `json:"film_id"`
	UserID     int        `json:"user_id"`
	Message    string     `json:"message"`
	CreatedAt  time.Time  `json:"created_at"`
	IsApproved bool       `json:"is_approved"`
	DeletedAt  *time.Time `json:"deleted_at,omitempty"`
	// Additional for responses
	User *User `json:"user,omitempty"`
	Film *Film `json:"film,omitempty"`
}

type Rating struct {
	ID        int       `json:"id"`
	FilmID    int       `json:"film_id"`
	UserID    int       `json:"user_id"`
	Ball      int       `json:"ball"`
	CreatedAt time.Time `json:"created_at"`
	// Additional for responses
	User *User `json:"user,omitempty"`
	Film *Film `json:"film,omitempty"`
}
