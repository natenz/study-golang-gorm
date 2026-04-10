// package models

// type User struct {
// 	ID       int       `json:"id"`
// 	Name     string    `json:"name"`
// 	Email    string    `json:"email"`
// 	UserData *UserData `json:"user_data,omitempty"`
// }

// type Product struct {
// 	ID      int     `json:"id"`
// 	Name    string  `json:"name"`
// 	Price   float64 `json:"price"`
// 	Details string  `json:"details"`
// }

// type UserData struct {
// 	UserDataID     int    `json:"user_data_id"`
// 	UserID         int    `json:"user_id"`
// 	UserDataAlamat string `json:"user_data_alamat"`
// 	UserDataKantor string `json:"user_data_kantor"`

// 	User *User `json:"user,omitempty"`
// }

package models

type User struct {
	ID       uint      `json:"id" gorm:"primaryKey"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Password string    `json:"-"`
	UserData *UserData `json:"user_data,omitempty"`
}

type UserData struct {
	UserDataID     uint   `json:"user_data_id" gorm:"primaryKey;column:user_data_id"`
	UserID         uint   `json:"user_id" gorm:"column:user_data_id_id"`
	UserDataAlamat string `json:"user_data_alamat"`
	UserDataKantor string `json:"user_data_kantor"`
}