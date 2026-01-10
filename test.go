package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/static", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Je suis une route fixe"})
	})

	// Simule un chargement de plugin après 5 secondes
	go func() {
		time.Sleep(5 * time.Second)
		fmt.Println("[PLUGIN] Tentative d'ajout de la route /dynamic...")

		r.GET("/dynamic", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Je suis une route chargée dynamiquement !"})
		})

		fmt.Println("[PLUGIN] Route ajoutée. Essayez : curl http://localhost:8080/dynamic")
		go func() {
			time.Sleep(5 * time.Second)
			fmt.Println("[PLUGIN] Tentative d'ajout de la route /dynamic...")

			r.GET("/dynamic", func(c *gin.Context) {
				c.JSON(200, gin.H{"message": "Je suis une route chargée dynamiquement !"})
			})

			fmt.Println("[PLUGIN] Route ajoutée. Essayez : curl http://localhost:8080/dynamic")
		}()
	}()

	r.Run(":8080")
}
