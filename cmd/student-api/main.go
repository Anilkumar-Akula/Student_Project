package main

import (
	"fmt"

	"github.com/Anilkumar-Akula/Student_Project/internal/config"
)

func init() {
	//load config
	cfg := config.MustLoad()
	fmt.Println("loaded config sucessfully", cfg)
}

func main() {

}
