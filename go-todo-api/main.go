package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"go-todo-api/config"
	"go-todo-api/handlers"
	"go-todo-api/repository"
	"go-todo-api/services"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	fmt.Println("Iniciando la API de Tareas Go con validación, persistencia y logging estructurado...")

	dbConfig := config.DefaultDBConfig()
	connStr := dbConfig.DSN()

	dbPool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		logger.Error("No se pudo conectar a la base de datos", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(context.Background()); err != nil {
		logger.Error("No se pudo hacer ping a la base de datos", "error", err)
		os.Exit(1)
	}
	fmt.Println("Conexión a PostgreSQL establecida con éxito")

	taskRepo := repository.NewPostgresTaskRepository(dbPool)

	if err := taskRepo.EnsureSchema(); err != nil {
		logger.Error("Falló al asegurar el esquema de la base de datos", "error", err)
		os.Exit(1)
	}

	taskService := services.NewTaskService(taskRepo)

	taskHandlers := handlers.NewTaskHandlers(taskService, logger)

	router := mux.NewRouter()

	router.HandleFunc("/tasks", taskHandlers.CreateTaskHandler).Methods("POST")
	router.HandleFunc("/tasks", taskHandlers.GetAllTasksHandler).Methods("GET")
	router.HandleFunc("/tasks/{id}", taskHandlers.GetTaskByIDHandler).Methods("GET")
	router.HandleFunc("/tasks/{id}", taskHandlers.UpdateTaskHandler).Methods("PUT")
	router.HandleFunc("/tasks/{id}", taskHandlers.DeleteTaskHandler).Methods("DELETE")

	port := ":8080"
	fmt.Printf("Servidor escuchando en http://localhost%s\n", port)

	log.Fatal(http.ListenAndServe(port, nil))
}
