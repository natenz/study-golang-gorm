// package repositories

// import (
// 	"context"
// 	"go-gin-postgres/config"
// 	"go-gin-postgres/models"
// )

// func GetUsers() ([]models.User, error) {
// 	rows, err := config.DB.Query(
// 		context.Background(),
// 		`
// 		SELECT
// 			u.id,
// 			u.name,
// 			u.email,
// 			ud.user_data_id,
// 			ud.user_data_id_id,
// 			ud.user_data_alamat,
// 			ud.user_data_kantor
// 		FROM users u
// 		LEFT JOIN user_data ud
// 			ON ud.user_data_id_id = u.id
// 		`,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var users []models.User

// 	for rows.Next() {
// 		var user models.User

// 		// nullable fields dari LEFT JOIN
// 		var userDataID *int
// 		var userID *int
// 		var alamat *string
// 		var kantor *string

// 		err := rows.Scan(
// 			&user.ID,
// 			&user.Name,
// 			&user.Email,
// 			&userDataID,
// 			&userID,
// 			&alamat,
// 			&kantor,
// 		)
// 		if err != nil {
// 			return nil, err
// 		}

// 		// attach relation hanya jika user_data ada
// 		if userDataID != nil {
// 			user.UserData = &models.UserData{
// 				UserDataID:     *userDataID,
// 				UserID:         *userID,
// 				UserDataAlamat: *alamat,
// 				UserDataKantor: *kantor,
// 			}
// 		}

// 		users = append(users, user)
// 	}

// 	return users, nil
// }

// func GetProducts() ([]models.Product, error) {
//     rows, err := config.DB.Query(context.Background(), "SELECT id, name, price, details FROM products")
//     if err != nil {
//         return nil, err
//     }
//     defer rows.Close()

//     var products []models.Product

//     for rows.Next() {
//         var product models.Product
//         err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Details)
//         if err != nil {
//             return nil, err
//         }
//         products = append(products, product)
//     }

//     if err := rows.Err(); err != nil {
//         return nil, err
//     }

//     return products, nil
// }

// func CreateUser(name string, email string) error {
//     _, err := config.DB.Exec(context.Background(),
//         "INSERT INTO users (name, email) VALUES ($1, $2)",
//         name, email,
//     )
//     return err
// }

// func UpdateUser(id int, name string, email string) error {
//     _, err := config.DB.Exec(context.Background(),
//         "UPDATE users SET name=$1, email=$2 WHERE id=$3",
//         name, email, id,
//     )
//     return err
// }

// func DeleteUser(id int) error {
//     _, err := config.DB.Exec(context.Background(),
//         "DELETE FROM users WHERE id=$1",
//         id,
//     )
//     return err
// }

package repositories

import (
	"go-gin-postgres/config"
	"go-gin-postgres/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func GetUsers() ([]models.User, error) {
	var users []models.User

	err := config.DB.Transaction(func(tx *gorm.DB) error {

		err := tx.
			Preload("UserData").
			Find(&users).Error

		if err != nil {
			return err // rollback
		}

		return nil // commit
	})

	return users, err
}

// func GetProducts() ([]models.Product, error) {
// 	var products []models.Product

// 	err := config.DB.Find(&products).Error
// 	return products, err
// }

func CreateUser(name string, email string, password string) error {

	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}

	return config.DB.Create(&user).Error
}

func UpdateUser(id int, name string, email string) error {
	return config.DB.Model(&models.User{}).
		Where("id = ?", id).
		Updates(models.User{
			Name:  name,
			Email: email,
		}).Error
}

func DeleteUser(id int) error {
	return config.DB.Delete(&models.User{}, id).Error
}

func GetUserByEmail(email string) (*models.User, error) {
	var user models.User

	err := config.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}