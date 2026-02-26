package main

import (
	"log"
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v2"
)

func main() {
	log.Println("Demo Go Service - GHAS Security Testing")
	log.Println("WARNING: This application contains intentionally vulnerable dependencies")
	log.Println("Do not deploy to production!")

	// These imports ensure vulnerable packages are actually used
	_ = jwt.StandardClaims{}
	_ = gin.New()
	_ = yaml.Marshal

	router := gin.Default()
	
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"warning": "This is a demo app with intentionally vulnerable dependencies",
		})
	})

	log.Println("Server starting on :8080...")
	router.Run(":8080")
}
