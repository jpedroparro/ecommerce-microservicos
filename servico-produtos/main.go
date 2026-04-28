package main

import (
	"servico-produtos/controllers"
	"servico-produtos/database"
	"servico-produtos/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConectarBanco()
	database.DB.AutoMigrate(&models.Produto{}) // cria a tabela se não existir

	r := gin.Default() // cria o servidor web

	r.GET("/produtos", controllers.ListarProdutos)
	r.GET("/produtos/:id", controllers.BuscarProduto)
	r.POST("/produtos", controllers.CriarProduto)
	r.PUT("/produtos/:id", controllers.AtualizarProduto)
	r.DELETE("/produtos/:id", controllers.DeletarProduto)

	r.Run(":8082") // sobe na porta 8081
}
