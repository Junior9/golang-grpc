package services

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Junior9/shop-grpc-go/internal/domain"
	pb "github.com/Junior9/shop-grpc-go/proto"
	"gorm.io/gorm"
)

func CreateUser(userToAdd domain.User, db *gorm.DB) (pb.GetUserResponse, error) {
	userToAdd.CreateAt = time.Now()
	result := db.Create(&userToAdd)
	if result.Error != nil {
		return pb.GetUserResponse{}, fmt.Errorf("query error")
	}
	id := strconv.Itoa(userToAdd.ID)
	fmt.Println(userToAdd)
	return pb.GetUserResponse{
		Id:    id,
		Name:  userToAdd.Name,
		Email: userToAdd.Email,
	}, nil
}

func GetUserById(id string, db *gorm.DB) (pb.GetUserResponse, error) {
	user := domain.User{}
	db.Find(&user, id)
	idS := strconv.Itoa(user.ID)
	return pb.GetUserResponse{
		Id:    idS,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func DeleteUserById(id string, db *gorm.DB) (pb.DeleteUserIdResponse, error) {
	user := domain.User{}
	db.Find(&user, id)
	db.Delete(&user)
	return pb.DeleteUserIdResponse{
		Status: "OK",
	}, nil
}
