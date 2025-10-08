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

	router := chi.NewRouter() // Creater a router

	router.Use(cors.Handler(cors.Options{	// Cors handler configuration, allow browser requests
		AllowedOrigins:		[]string{"https://*", "http://*"},
		AllowedMethods:		[]string{"GET", "POST", "PUT", "DELETE", "UPDATE", "OPTIONS"},
		AllowedHeaders:		[]string{"*"},
		ExposedHeaders:		[]string{"Link"},
		AllowCredentials:	false,
		MaxAge:				300,
	}))

	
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
