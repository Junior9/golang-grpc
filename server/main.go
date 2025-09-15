package main

import (
	"context"
	"net"

	"github.com/Junior9/shop-grpc-go/internal/services"
	"github.com/Junior9/shop-grpc-go/internal/utils/mappers"
	pb "github.com/Junior9/shop-grpc-go/proto"
	"google.golang.org/grpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type server struct {
	pb.UnimplementedUserProtoServiceServer
	pb.UnimplementedProductProtoServiceServer
	DB *gorm.DB
}

func (s *server) CreateUser(c context.Context, r *pb.CreateUserRequest) (*pb.GetUserResponse, error) {
	userToAdd := mappers.ConvertCreateUserRequestToUser(r)
	userCreated, err := services.CreateUser(userToAdd, s.DB)
	if err != nil {
		panic("Error to create user : " + err.Error())
	}
	return &userCreated, nil
}

func (s *server) GetUserById(c context.Context, r *pb.GetUserIdRequest) (*pb.GetUserResponse, error) {
	user, err := services.GetUserById(r.Id, s.DB)
	if err != nil {
		panic("Error to get user : " + err.Error())
	}
	return &user, nil
}

func (s *server) DeleteUserById(c context.Context, r *pb.GetUserIdRequest) (*pb.DeleteUserIdResponse, error) {
	status, err := services.DeleteUserById(r.Id, s.DB)
	if err != nil {
		panic("Error to delete user : " + err.Error())
	}
	return &status, nil
}

func (s *server) CreateProduct(c context.Context, r *pb.CreateProductRequest) (*pb.GetProductResponse, error) {

	productToAdded := mappers.ConvertCreateProductRequestToProduct(r)
	product, err := services.CreateProduct(productToAdded, s.DB)
	if err != nil {
		panic("Error to create product : " + err.Error())
	}
	return &product, nil
}

func main() {
	lister, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic("Can not create connection : " + err.Error())
	}

	// Configuração da string de conexão
	dsn := "root:adm@tcp(127.0.0.1:3306)/shop-online"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("falha ao conectar no banco: " + err.Error())
	}

	serv := grpc.NewServer()
	pb.RegisterUserProtoServiceServer(serv, &server{DB: db})
	if err = serv.Serve(lister); err != nil {
		panic("Can not create server : " + err.Error())
	}

}
