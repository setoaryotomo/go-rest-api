package handlers

import (
	"database/sql"
	"go-rest-api/models"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	DB       *sql.DB
	validate *validator.Validate
}

type UserResponse struct {
	Code   int         `json:"code"`
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{
		DB:       db,
		validate: validator.New(),
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user models.User

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(user); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				field := e.Field()
				tag := e.Tag()

				switch {
				case field == "Email" && tag == "email":
					c.JSON(http.StatusBadRequest, UserResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Invalid email format",
					})
					return
				case field == "Name" && (tag == "min" || tag == "max"):
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Name must be between 3 and 100 characters",
					})
					return
				}
			}
		}
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	query := "INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id"
	var id int
	err = h.DB.QueryRow(query, user.Name, user.Email).Scan(&id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, UserResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to create user: " + err.Error(),
		})
		return
	}

	user.ID = id
	c.JSON(http.StatusCreated, UserResponse{
		Code:   http.StatusCreated,
		Status: "success",
		Data: gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	rows, err := h.DB.Query("SELECT id, name, email FROM users ORDER BY id ASC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, UserResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to fetch users",
		})
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			c.JSON(http.StatusInternalServerError, UserResponse{
				Code:   http.StatusInternalServerError,
				Status: "error",
				Error:  "Failed to scan user",
			})
			return
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, UserResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   users,
	})
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	var req models.UserIDRequest

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	var user models.User
	err = h.DB.QueryRow("SELECT id, name, email FROM users WHERE id = $1", req.ID).
		Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, UserResponse{
				Code:   http.StatusNotFound,
				Status: "error",
				Error:  "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, UserResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to fetch user",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   user,
	})
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	var user models.User

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(user); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				field := e.Field()
				tag := e.Tag()

				switch {
				case field == "Email" && tag == "email":
					c.JSON(http.StatusBadRequest, UserResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Invalid email format",
					})
					return
				case field == "Name" && (tag == "min" || tag == "max"):
					c.JSON(http.StatusBadRequest, ProductResponse{
						Code:   http.StatusBadRequest,
						Status: "error",
						Error:  "Name must be between 3 and 200 characters",
					})
					return
				}
			}
		}
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	query := "UPDATE users SET name = $1, email = $2 WHERE id = $3"
	result, err := h.DB.Exec(query, user.Name, user.Email, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, UserResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to update user: " + err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, UserResponse{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   user,
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	var req models.UserIDRequest

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil || len(bodyBytes) == 0 {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Request body is empty",
		})
		return
	}

	c.Request.Body = io.NopCloser(strings.NewReader(string(bodyBytes)))

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  "Invalid JSON format",
		})
		return
	}

	if err := h.validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, UserResponse{
			Code:   http.StatusBadRequest,
			Status: "error",
			Error:  err.Error(),
		})
		return
	}

	result, err := h.DB.Exec("DELETE FROM users WHERE id = $1", req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, UserResponse{
			Code:   http.StatusInternalServerError,
			Status: "error",
			Error:  "Failed to delete user",
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, UserResponse{
			Code:   http.StatusNotFound,
			Status: "error",
			Error:  "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, UserResponse{
		Code:   http.StatusOK,
		Status: "success",
		Data:   gin.H{"message": "User deleted successfully"},
	})
}
