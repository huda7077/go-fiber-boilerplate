package models

type User struct {
	ID    uint   `gorm:"primary_key;column:id"`
	Name  string `gorm:"column:name"`
	Email string `gorm:"column:email;unique"`
}

func (u *User) TableName() string {
	return "users"
}
