package example

type Example struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Email    string `gorm:"index" json:"email"`
	Username string `gorm:"index" json:"username"`
	Password string `json:"-"`
}
