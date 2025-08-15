package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var app ApplicationConfig

func main() {
	godotenv.Load(".env")
	port := os.Getenv("PORT")
	dbPwd := os.Getenv("DATABASE_PASSWORD")

	portNumber, _ := strconv.Atoi(port)

	app.DevelopmentFrontendLink = "localhost:8450"
	app.Port = portNumber
	app.DBDSN = fmt.Sprintf("host=postgresql-raptor.alwaysdata.net dbname=raptor_html_creator port=5432 user=raptor password=%s", dbPwd)
	app.InProduction = false

	
}
