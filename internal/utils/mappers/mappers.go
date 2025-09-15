package mappers

import (
	"fmt"

	"github.com/Junior9/shop-grpc-go/internal/domain"
	pb "github.com/Junior9/shop-grpc-go/proto"
)

func ConvertCreateUserRequestToUser(userToAdd *pb.CreateUserRequest) domain.User {
	return domain.User{
		Name:     userToAdd.Name,
		Email:    userToAdd.Email,
		Password: userToAdd.Password,
	}
}

func ConvertCreateProductRequestToProduct(productToAdd *pb.CreateProductRequest) domain.Product {
	return domain.Product{
		Title:       productToAdd.Title,
		Description: productToAdd.Description,
		Price:       productToAdd.Price,
		Amount:      int(productToAdd.Amount),
	}
}

func ConvertProductToResponseProducts(products []domain.Product) pb.GetProducstResponse {

	productsRes := []pb.GetProductResponse{}

	for _, p := range products {
		productsRes = append(productsRes, pb.GetProductResponse{
			Title:       p.Title,
			Description: p.Description,
			Price:       p.Price,
			Amount:      int32(p.Amount),
		})

	}
	fmt.Println(productsRes)
	return pb.GetProducstResponse{
		Products: []*pb.GetProductResponse{},
	}
}

func ConvertProductToResponseProduct(product domain.Product) pb.GetProductResponse {
	return pb.GetProductResponse{
		Title:       product.Title,
		Description: product.Description,
		Price:       product.Price,
		Amount:      int32(product.Amount),
	}
}
