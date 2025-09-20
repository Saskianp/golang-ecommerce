package helper

import (
	"fmt"
	"net/url"
	"xpanca/config"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status int         `json:"status"`
	Data   interface{} `json:"data"`
}

func APIresponse(status int, data interface{}) Response {
	response := Response{
		Status: status,
		Data:   data,
	}
	return response
}

func FormatValidationError(err error) []string {
	var errors []string

	for _, e := range err.(validator.ValidationErrors) {
		errors = append(errors, e.Error())
	}
	return errors
}

// GenerateWhatsAppLink generates a WhatsApp link with a pre-filled message
func GenerateWhatsAppLink(productName string, price float64) string {
	message := fmt.Sprintf("Halo, saya mau beli %s dengan harga Rp %.2f", productName, price)
	return fmt.Sprintf("https://wa.me/%s?text=%s", config.WhatsAppNumber, url.QueryEscape(message))
}
