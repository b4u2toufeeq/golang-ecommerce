package main

import (
	"go-ecommerce-app/config"
	"go-ecommerce-app/internal/api"
	"log"
)

func main() {
	cfg, err := config.SetupEnv()
	if err != nil {

		log.Fatalf("Config fiel isnot loadded properly, %v", err)
	}

	api.StartServer(cfg)
	//fmt.Println("SubhanAllah")
	//app := fiber.New()

	//MyHelperFunction()
	//appConfig.LoadAppSettings()
	// routes

	//var age int
	//var height float64
	//var firstName string
	//var isEmployed bool

	//age := 29
	//height := 138.5
	//firstName := "Ya Rabbi"
	//isEmployed := false

	//fmt.Println(age, height, firstName, isEmployed)
	//fmt.Printf("Age: %d\n", age)
	//fmt.Printf("height: %f\n", height)
	//fmt.Printf("firstName: %s\n", firstName)
	//fmt.Printf("isEmployed: %t\n", isEmployed)
	////app.Listen("localhost:9000")
}
