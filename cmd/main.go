package main

import (
	"context"
	"fmt"
	"github.com/KosovAndrey/todo"
	"github.com/KosovAndrey/todo/pkg/handler"
	"github.com/KosovAndrey/todo/pkg/repository"
	"github.com/KosovAndrey/todo/pkg/service"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

// @title Todo App API
// @version 1.0
// @description REST API Server for TodoList Application
// @contact.name   Kosov Andrey
// @contact.email  contact@kosovandrey.ru

// @host localhost:8000
// @BasePath /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

func main() {
	logrus.SetFormatter(new(logrus.JSONFormatter))

	if err := initConfig(); err != nil {
		logrus.Fatalf("error initializing configs: %s", err.Error())
	}

	_ = godotenv.Load()

	getEnvOrConfig := func(envKey, configKey string) string {
		if val := os.Getenv(envKey); val != "" {
			return val
		}
		return viper.GetString(configKey)
	}

	db, err := repository.NewPostgresDB(repository.Config{
		Host:     getEnvOrConfig("DB_HOST", "db.host"),
		Port:     getEnvOrConfig("DB_PORT", "db.port"),
		Username: getEnvOrConfig("DB_USER", "db.username"),
		DBName:   getEnvOrConfig("DB_NAME", "db.dbname"),
		SSLMode:  getEnvOrConfig("DB_SSLMODE", "db.sslmode"),
		Password: os.Getenv("DB_PASSWORD"),
	})
	if err != nil {
		logrus.Fatalf("failed to initialize db: %s", err.Error())
	}

	repos := repository.NewRepository(db)
	services := service.NewService(repos)
	handlers := handler.NewHandler(services)

	srv := new(todo.Server)
	port := getEnvOrConfig("PORT", "port")
	go func() {
		if err := srv.Run(port, handlers.InitRoutes()); err != nil {
			logrus.Fatalf("error occured while running http server: %s", err.Error())
		}
	}()

	logrus.Print("TodoApp Started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	logrus.Print("TodoApp Shutting Down")

	if err := srv.Shutdown(context.Background()); err != nil {
		logrus.Errorf("error occured on server shutting down: %s", err.Error())
	}

	if err := db.Close(); err != nil {
		logrus.Errorf("error occured on db connection close: %s", err.Error())
	}
}

func initConfig() error {
	const op = "main.initConfig"

	viper.AddConfigPath("config")
	viper.SetConfigName("config")

	if err := viper.ReadInConfig(); err != nil {
		logrus.Warnf("config file not found, using environment variables: %s", fmt.Errorf("%s: %w", op, err).Error())
	}
	return nil
}
