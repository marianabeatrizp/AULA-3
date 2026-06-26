package main

import (
	"fmt"
	"log"
	"net/http"
	"book-api/router"
	"github.com/joho/godotenv"
)

func main(){godotenv.Load();r:=router.NewRouter();fmt.Println("Servidor rodando na porta 8080");log.Fatal(http.ListenAndServe(":8080",r))}
