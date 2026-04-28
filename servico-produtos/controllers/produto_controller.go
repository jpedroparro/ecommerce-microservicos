package controllers

import (
	"net/http"
	"servico-produtos/database"
	"servico-produtos/models"

	"github.com/gin-gonic/gin"
)

func ListarProdutos(c *gin.Context) {
	var produtos []models.Produto
	database.DB.Find(&produtos)
	c.JSON(http.StatusOK, produtos)
}

func BuscarProduto(c *gin.Context) {
	var produto models.Produto
	id := c.Param("id")
	result := database.DB.First(&produto, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}
	c.JSON(http.StatusOK, produto)
}

func CriarProduto(c *gin.Context) {
	var produto models.Produto
	if err := c.ShouldBindJSON(&produto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	database.DB.Create(&produto)
	c.JSON(http.StatusCreated, produto)
}

func AtualizarProduto(c *gin.Context) {
	var produto models.Produto
	id := c.Param("id")
	if result := database.DB.First(&produto, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}
	if err := c.ShouldBindJSON(&produto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"erro": err.Error()})
		return
	}
	database.DB.Save(&produto)
	c.JSON(http.StatusOK, produto)
}

func DeletarProduto(c *gin.Context) {
	var produto models.Produto
	id := c.Param("id")
	if result := database.DB.First(&produto, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"erro": "Produto não encontrado"})
		return
	}
	database.DB.Delete(&produto)
	c.JSON(http.StatusOK, gin.H{"mensagem": "Produto deletado com sucesso"})
}
