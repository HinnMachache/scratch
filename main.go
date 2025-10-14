package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"//Environment Variables
	"github.com/go-chi/chi/v5"//Server set-up
	"github.com/go-chi/cors" //Handler set up
)

func main() {
	//fmt.Println("Hello World")

	godotenv.Load()
	portString := os.Getenv("PORT")

	if portString == "" {
		log.Fatal("PORT not found in the environment") // prints the message and exits
		// the program immediately with a non-zero status.
	}

	router := chi.NewRouter() // Main Router; Handles Routes and Middleware

	router.Use(cors.Handler(cors.Options{	// Cors handler configuration, allow browser requests
		AllowedOrigins:		[]string{"https://*", "http://*"},
		AllowedMethods:		[]string{"GET", "POST", "PUT", "DELETE", "UPDATE", "OPTIONS"},
		AllowedHeaders:		[]string{"*"},
		ExposedHeaders:		[]string{"Link"},
		AllowCredentials:	false,
		MaxAge:				300,
	}))

	v1router := chi.NewRouter() // /V1 Sub-router, Handles Routes and Middleware
	v1router.Get("/healthz", handlerReadiness)	// Handle `/healthz` sub-router
	v1router.Get("/err", handleErr)	// Handle `/err` sub-router

	router.Mount("/v1", v1router) // Mounts `v1` sub-router to `router(main)` router

	
	srv := &http.Server{		// Connect router to server
		Handler: router,
		Addr:	":" + portString,
	}

	log.Printf("Server Staring on port %v", portString)
	err := srv.ListenAndServe()	// Start the server
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Port:", portString)
}
