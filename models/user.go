package models

type User struct {
	ID          int  `json:"id"`
	Answer      bool `json:"answer"`
	RandomDelay int  `json:"randomDelay"`
}
