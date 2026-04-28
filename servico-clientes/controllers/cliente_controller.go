package controllers

import (
	"net/http"
	"servico-clientes/database"
	"servico-clientes/models"

	"github.com/gin-gonic/gin"
)

func ListarClientes(c *gin.Context) {
	var clientes []models.Cliente
	database.DB.Find(&clientes)
	c.JSON(http.StatusOK, clientes)
}

func BuscarCliente(c *gin.Context) {
	var cliente models.Cliente
	id := c.Param("id")
	result := database.DB.First(&cliente, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado"})
		return
	}
	c.JSON(http.StatusOK, cliente)
}

func CriarCliente(c *gin.Context) {
	var cliente models.Cliente
	if err := c.ShouldBindJSON(&cliente); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	database.DB.Create(&cliente)
	c.JSON(http.StatusCreated, cliente)
}

func AtualizarCliente(c *gin.Context) {
	var cliente models.Cliente
	id := c.Param("id")
	if result := database.DB.First(&cliente, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado"})
		return
	}
	if err := c.ShouldBindJSON(&cliente); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	database.DB.Save(&cliente)
	c.JSON(http.StatusOK, cliente)
}

func DeletarCliente(c *gin.Context) {
	var cliente models.Cliente
	id := c.Param("id")
	if result := database.DB.First(&cliente, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Cliente não encontrado"})
		return
	}
	database.DB.Delete(&cliente)
	c.JSON(http.StatusOK, gin.H{"mensagem": "Cliente deletado com sucesso"})
}
