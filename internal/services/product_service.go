package services

import (
	"github.com/Junior9/shop-grpc-go/internal/domain"
	"github.com/Junior9/shop-grpc-go/internal/utils/mappers"
	pb "github.com/Junior9/shop-grpc-go/proto"
	"gorm.io/gorm"
)

func CreateProduct(productToAdd domain.Product, db *gorm.DB) (pb.GetProductResponse, error) {
	db.Create(&productToAdd)
	return mappers.ConvertProductToResponseProduct(productToAdd), nil
}

func GetProductById(id int, db *gorm.DB) (pb.GetProductResponse, error) {
	product := domain.Product{}
	db.Find(&product, id)
	return mappers.ConvertProductToResponseProduct(product), nil
}

func GetProductAll(db *gorm.DB) (pb.GetProducstResponse, error) {
	products := []domain.Product{}
	db.Find(&products)
	return mappers.ConvertProductToResponseProducts(products), nil
}
