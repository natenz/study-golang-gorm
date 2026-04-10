package handlers

import (
	"net/http"

	"go-gin-postgres/repositories"

	"github.com/gin-gonic/gin"

	"strconv"
)

func toInt(s string) int {
    i, _ := strconv.Atoi(s)
    return i
}

func GetUsers(c *gin.Context) {
    users, err := repositories.GetUsers()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, users)
}

func CreateUser(c *gin.Context) {
    var body struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }

    if err := c.BindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := repositories.CreateUser(body.Name, body.Email)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "User created"})
}

func UpdateUser(c *gin.Context) {
    id := c.Param("id")

    var body struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }

    if err := c.BindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := repositories.UpdateUser(toInt(id), body.Name, body.Email)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "User updated"})
}

func DeleteUser(c *gin.Context) {
    id := c.Param("id")

    err := repositories.DeleteUser(toInt(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

// func GetProducts(c *gin.Context) {
//     products, err := repositories.GetProducts()
//     if err != nil {
//         c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
//         return
//     }
//     c.JSON(http.StatusOK, products)
// }