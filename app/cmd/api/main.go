package main

import (
	"app/internal/infra"
	"app/internal/shared"
	"app/internal/usecase"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "app/docs"
)

// @title Orders API
// @version 1.0
// @description API para gerenciamento de pedidos e usuários
// @host localhost:8000
// @BasePath /
func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Erro ao carregar .env")
	}

	connStr := os.Getenv("POSTGRES_CONN")
	if connStr == "" {
		log.Fatal("POSTGRES_CONN não definido no .env")
	}

	db, err := infra.NewPostgresDB(connStr)
	if err != nil {
		panic(err)
	}

	if err := infra.InitSchema(db); err != nil {
		panic(err)
	}

	userRepo := infra.NewPostgresUserRepository(db)
	orderRepo := infra.NewPostgresOrderRepository(db)
	createUserUC := usecase.CreateUserUseCase{UserRepo: userRepo}
	getUserByEmailUC := usecase.GetUserByEmailUseCase{UserRepo: userRepo}
	placeOrderUC := usecase.PlaceOrderUseCase{UserRepo: userRepo, OrderRepo: orderRepo}

	r := gin.Default()

	r.POST("/users", CreateUserHandler(createUserUC))
	r.POST("/orders", PlaceOrderHandler(placeOrderUC))
	r.GET("/users/:email", GetUserByEmailHandler(getUserByEmailUC))
	r.GET("/health", HealthHandler)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":8000")
}

// CreateUserHandler godoc
// @Summary Cria um novo usuário
// @Description Cria um usuário com nome, email e senha
// @Tags users
// @Accept json
// @Produce json
// @Param input body usecase.CreateUserInput true "Dados do usuário"
// @Success 200 {object} shared.ValidationResultList
// @Failure 422 {object} shared.ValidationResultList
// @Failure 400 {object} shared.ValidationResultList
// @Router /users [post]
func CreateUserHandler(createUserUC usecase.CreateUserUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input usecase.CreateUserInput
		if err := c.ShouldBindJSON(&input); err != nil {
			vr := shared.NewValidationResultList()
			vr.AddError("input", 400001)
			c.JSON(vr.GetHTTPStatus(), vr)
			return
		}

		result := createUserUC.Execute(&input)
		c.JSON(result.GetHTTPStatus(), result)
	}
}

// GetUserByEmail godoc
// @Summary Busca usuário por email
// @Description Retorna os dados de um usuário a partir do email informado
// @Tags users
// @Produce json
// @Param email path string true "Email do usuário"
// @Success 200 {object} usecase.GetUserByEmailOutput
// @Failure 400 {object} shared.ValidationResultList
// @Failure 422 {object} shared.ValidationResultList
// @Failure 404 {object} shared.ValidationResultList
// @Router /users/{email} [get]
func GetUserByEmailHandler(getUserByEmailUC usecase.GetUserByEmailUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := c.Param("email")
		result := getUserByEmailUC.Execute(email)
		c.JSON(result.GetHTTPStatus(), result)
	}
}

// PlaceOrderHandler godoc
// @Summary Cria um novo pedido
// @Description Cria um pedido associado a um usuário existente
// @Tags orders
// @Accept json
// @Produce json
// @Param input body usecase.PlaceOrderInput true "Dados do pedido"
// @Success 200 {object} usecase.PlaceOrderOutput
// @Failure 400 {object} shared.ValidationResultList
// @Failure 422 {object} shared.ValidationResultList
// @Failure 404 {object} shared.ValidationResultList
// @Router /orders [post]
func PlaceOrderHandler(placeOrderUC usecase.PlaceOrderUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input usecase.PlaceOrderInput
		if err := c.ShouldBindJSON(&input); err != nil {
			vr := shared.NewValidationResultList()
			vr.AddError("input", 400001)
			c.JSON(vr.GetHTTPStatus(), vr)
			return
		}

		result := placeOrderUC.Execute(&input)
		c.JSON(result.GetHTTPStatus(), result)
	}
}

// HealthHandler godoc
// @Summary Healthcheck da API
// @Description Verifica se a API está online
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
