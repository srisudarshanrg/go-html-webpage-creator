package main

import "database/sql"

type ApplicationConfig struct {
	DevelopmentFrontendLink string
	ProductionFrontendLink  string
	DBDSN                   string
	DB                      *sql.DB
	InProduction            bool
	Port                    int
}
