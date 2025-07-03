package main

import (
	apperror "chat_backend/internal/aperror"
	"chat_backend/internal/config"
	groupHandler "chat_backend/internal/group"
	groupDB "chat_backend/internal/group/db"
	fileUploadHandler "chat_backend/internal/handlers"
	userHandler "chat_backend/internal/user"
	userStorage "chat_backend/internal/user/db"
	"chat_backend/internal/websocket"
	websocketDB "chat_backend/internal/websocket/db"
	"chat_backend/pkg/client/postgresql"
	"chat_backend/pkg/logging"
	"context"
	"fmt"
	"github.com/julienschmidt/httprouter"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

func main() {
	logger := logging.GetLogger()
	logger.Infof("Создание роутера")
	router := httprouter.New()

	cfg := config.GetConfig()

	postgreSQLClient, err := postgresql.NewClient(context.TODO(), 3, cfg.Storage)
	if err != nil {
		logger.Fatalf("%v", err)
	}

	// Инициализация слоев User
	userStorage := userStorage.NewStorage(postgreSQLClient, logger)
	userService := userHandler.NewService(userStorage, logger)
	userHandler := userHandler.NewHandler(userService, logger)

	logger.Info("Регистрация пользователя")
	userHandler.Register(router)

	// Инициализация слоев WebSocket
	wsStorage := websocketDB.NewStorage(postgreSQLClient)
	wsService := websocket.NewService(wsStorage, logger)
	hub := websocket.NewHub(userService, wsService)
	go hub.Run()

	wsHandler := websocket.NewHandler(logger, hub, userService, wsService)
	router.HandlerFunc(http.MethodGet, "/ws", wsHandler.ServeWs)
	router.HandlerFunc(http.MethodGet, "/messages", apperror.Middleware(wsHandler.GetMessages))

	// Инициализация слоев Group
	groupStorage := groupDB.NewStorage(postgreSQLClient)
	groupService := groupHandler.NewService(groupStorage, userService, logger)
	groupHandler := groupHandler.NewHandler(groupService, logger)

	logger.Info("Регистрация групп")
	groupHandler.Register(router)

	// Инициализация обработчика загрузки файлов
	fileUploadHandler := fileUploadHandler.NewFileUploadHandler(logger)
	logger.Info("Регистрация обработчика загрузки файлов")
	fileUploadHandler.Register(router)

	router.ServeFiles("/images/*filepath", http.Dir("images"))
	start(router, cfg)
}

func start(router *httprouter.Router, cfg *config.Config) {
	logger := logging.GetLogger()
	logger.Info("start application")

	handler := apperror.CORS(router)
	var listener net.Listener
	var listenErr error

	if cfg.Listen.Type == "sock" {
		logger.Info("detect app path")
		appDir, err := filepath.Abs(filepath.Dir(os.Args[0]))
		if err != nil {
			logger.Fatal(err)
		}
		logger.Info("create socket")
		socketPath := path.Join(appDir, "app.sock")

		logger.Info("create unix socket")
		listener, listenErr = net.Listen("unix", socketPath)
		logger.Infof("server is listening unix socket: %s", socketPath)
	} else {
		logger.Info("create tcp")
		listener, listenErr = net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Listen.BindIP, cfg.Listen.Port))
		logger.Infof("server is listening port %s:%s", cfg.Listen.BindIP, cfg.Listen.Port)
	}

	if listenErr != nil {
		logger.Fatal(listenErr)
	}

	server := &http.Server{
		Handler:      handler,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	logger.Fatal(server.Serve(listener))
}
