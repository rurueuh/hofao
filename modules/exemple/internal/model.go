package exemple

type Exemple struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	email    string `gorm:"index" json:"email"`
	username string `gorm:"index" json:"username"`
	password string `json:"-"`
}
