package handlers

import (
	"context"
	"go-rest-api/database"
	"go-rest-api/models"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ProductHandler struct {
	MongoDB  *database.MongoDB
	validate *validator.Validate
}

type ProductResponse struct {
	Code   int         `json:"code"`
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func NewProductHandler(mongoDB *database.MongoDB) *ProductHandler {
	return &ProductHandler{
		MongoDB:  mongoDB,
		validate: validator.New(),
	}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product models.Product

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(product); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				field := e.Field()
				tag := e.Tag()

				switch {
				case field == "Name" && (tag == "min" || tag == "max"):
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Name must be between 3 and 200 characters",
					})
					return
				case field == "Price" && tag == "gt":
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Product price must be greater than 0",
					})
					return
				}
			}
		}
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.MongoDB.Collection.InsertOne(ctx, product)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ProductResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to create product",
		})
		return
	}

	product.ID = result.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusCreated, ProductResponse{
		Code:   http.StatusCreated,
		Status: "success",
		Data: gin.H{
			"id":    product.ID,
			"name":  product.Name,
			"price": product.Price,
		},
	})
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := h.MongoDB.Collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, ProductResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to fetch products",
		})
		return
	}
	defer cursor.Close(ctx)

	var products []models.Product
	if err := cursor.All(ctx, &products); err != nil {
		c.JSON(http.StatusInternalServerError, ProductResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to decode products",
		})
		return
	}

	if products == nil {
		products = []models.Product{}
	}

	c.JSON(http.StatusOK, ProductResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   products,
	})
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	var req models.ProductIDRequest

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	objectID, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid product ID format",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var product models.Product
	err = h.MongoDB.Collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&product)
	if err != nil {
		c.JSON(http.StatusNotFound, ProductResponse{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   product,
	})
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	var product models.Product

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(product); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				field := e.Field()
				tag := e.Tag()

				switch {
				case field == "Name" && (tag == "min" || tag == "max"):
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Name must be between 3 and 200 characters",
					})
					return
				case field == "Price" && tag == "gt":
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Product price must be greater than 0",
					})
					return
				}
			}
		}
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"name":  product.Name,
			"price": product.Price,
		},
	}

	result, err := h.MongoDB.Collection.UpdateOne(
		ctx,
		bson.M{"_id": product.ID},
		update,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ProductResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to update product",
		})
		return
	}

	if result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, ProductResponse{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   product,
	})
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	var req models.ProductIDRequest

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	objectID, err := primitive.ObjectIDFromHex(req.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ProductResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid product ID format",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.MongoDB.Collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, ProductResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to delete product",
		})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, ProductResponse{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, ProductResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   gin.H{"message": "Product deleted successfully"},
	})
}
