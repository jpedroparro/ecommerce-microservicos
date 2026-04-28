package main

import (
	"servico-clientes/controllers"
	"servico-clientes/database"
	"servico-clientes/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConectarBanco()
	database.DB.AutoMigrate(&models.Cliente{})

	r := gin.Default()

	r.GET("/clientes", controllers.ListarClientes)
	r.GET("/clientes/:id", controllers.BuscarCliente)
	r.POST("/clientes", controllers.CriarCliente)
	r.PUT("/clientes/:id", controllers.AtualizarCliente)
	r.DELETE("/clientes/:id", controllers.DeletarCliente)

	r.Run(":8081")
}
