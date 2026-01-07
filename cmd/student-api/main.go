package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Anilkumar-Akula/Student_Project/internal/config"
	"github.com/Anilkumar-Akula/Student_Project/internal/db"
	"github.com/Anilkumar-Akula/Student_Project/internal/student"
)

func main() {
	//load config
	cfg := config.MustLoad()
	fmt.Println("loaded config sucessfully ", cfg)
	mysqlDB, err := db.NewMySQL(cfg.MYSQL)
	if err != nil {
		log.Fatal(err)
	}
	defer mysqlDB.Close()
	fmt.Println("Mysql connected sucessfully ")

	//setup router
	studentRepo := student.NewRepository(mysqlDB)

	studentHandler := student.NewHandler(studentRepo)
	mux := http.NewServeMux()
	mux.Handle("POST  /api/students", studentHandler.CreateStudent())
	server := &http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: mux,
	}
	done := make(chan os.Signal, 1)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start server ")
		}
	}()
	<-done
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Errorf("failed to shutdown server")
	}
	fmt.Println("server shutdown sucessfully ")

}
