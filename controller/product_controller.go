package controller

import (
	"net/http"
	"strconv"
	"xpanca/helper"
	"xpanca/models"
	"xpanca/service"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	Service *service.ProductService
}

func NewProductController(service *service.ProductService) *ProductController {
	return &ProductController{Service: service}
}

// GET /products
func (c *ProductController) GetAll(ctx *gin.Context) {
	products, err := c.Service.GetAllProducts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, helper.FailedResponse1(
			http.StatusInternalServerError, "Failed to fetch products", nil))
		return
	}
	ctx.JSON(http.StatusOK, helper.SuccessfulResponse1(products))
}

// GET /products/:id
func (c *ProductController) GetByID(ctx *gin.Context) {
    id, err := strconv.Atoi(ctx.Param("id"))
    if err != nil {
        ctx.JSON(http.StatusBadRequest, helper.FailedResponse1(
            http.StatusBadRequest, "Invalid ID format", nil))
        return
    }

    product, err := c.Service.GetProductByID(uint(id))
    if err != nil || product.ID == 0 {
        ctx.JSON(http.StatusNotFound, helper.FailedResponse1(
            http.StatusNotFound, "Product not found", nil))
        return
    }

    response := gin.H{
        "id":          product.ID,
        "name":        product.Name,
        "price":       product.Price,
        "image":       product.Image,
        "description": product.Description,
        "wa_link":     helper.GenerateWhatsAppLink(product.Name, product.Price),
    }

    ctx.JSON(http.StatusOK, helper.SuccessfulResponse1(response))
}

// POST /products
func (c *ProductController) Create(ctx *gin.Context) {
    var product models.Product

    product.Name = ctx.PostForm("name")
    price, _ := strconv.ParseFloat(ctx.PostForm("price"), 64)
    product.Price = price
    product.Description = ctx.PostForm("description")

    // ambil file
    file, err := ctx.FormFile("image")
    if err != nil {
        ctx.JSON(http.StatusBadRequest, gin.H{"error": "Image is required"})
        return
    }

    // simpan file
    path := "uploads/" + file.Filename
    if err := ctx.SaveUploadedFile(file, path); err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
        return
    }

    product.Image = path

    if err := c.Service.CreateProduct(&product); err != nil {
        ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
        return
    }

    ctx.JSON(http.StatusCreated, gin.H{"message": "Product created successfully"})
}

// PUT /products/:id
func (c *ProductController) Update(ctx *gin.Context) {
    // Ambil ID dari param
    id, err := strconv.Atoi(ctx.Param("id"))
    if err != nil {
        ctx.JSON(http.StatusBadRequest, helper.FailedResponse1(
            http.StatusBadRequest, "Invalid ID format", nil))
        return
    }

    // Ambil field text dari form-data
    var product models.Product
    product.Name = ctx.PostForm("name")

    priceStr := ctx.PostForm("price")
    if priceStr != "" {
        price, err := strconv.ParseFloat(priceStr, 64)
        if err == nil {
            product.Price = price
        }
    }

	product.Description = ctx.PostForm("description")

    // Cek file image
    file, err := ctx.FormFile("image")
    if err == nil {
        // simpan file ke folder uploads/
        path := "uploads/" + file.Filename
        if err := ctx.SaveUploadedFile(file, path); err != nil {
            ctx.JSON(http.StatusInternalServerError, helper.FailedResponse1(
                http.StatusInternalServerError, "Failed to save file", nil))
            return
        }
        product.Image = path
    }

    // Update product
    err = c.Service.UpdateProduct(uint(id), &product)
    if err != nil {
        ctx.JSON(http.StatusInternalServerError, helper.FailedResponse1(
            http.StatusInternalServerError, "Failed to update product", nil))
        return
    }

    ctx.JSON(http.StatusOK, helper.SuccessfulResponse1("Product updated successfully"))
}

// DELETE /products/:id
func (c *ProductController) Delete(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, helper.FailedResponse1(
			http.StatusBadRequest, "Invalid ID format", nil))
		return
	}

	existingProduct, err := c.Service.GetProductByID(uint(id))
	if err != nil || existingProduct.ID == 0 {
		ctx.JSON(http.StatusNotFound, helper.FailedResponse1(
			http.StatusNotFound, "Product not found", nil))
		return
	}

	err = c.Service.DeleteProduct(uint(id))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, helper.FailedResponse1(
			http.StatusInternalServerError, "Failed to delete product", nil))
		return
	}

	ctx.JSON(http.StatusOK, helper.SuccessfulResponse1("Product deleted successfully"))
}
