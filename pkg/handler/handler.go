package handler

import (
	"github.com/KosovAndrey/todo/pkg/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"

	_ "github.com/KosovAndrey/todo/docs"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{services: services}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/sign-up", h.signUp)
			auth.POST("/sign-in", h.signIn)
		}

		api := v1.Group("", h.userIdentity)
		{
			lists := api.Group("/lists")
			{
				lists.POST("/", h.createList)
				lists.GET("/", h.getAllLists)
				lists.GET("/:id", h.getListById)
				lists.PUT("/:id", h.updateList)
				lists.DELETE("/:id", h.deleteList)

				items := lists.Group(":id/items")
				{
					items.POST("/", h.createItem)
					items.GET("/", h.getAllItems)
				}
			}

			items := api.Group("/items")
			{
				items.GET("/:id", h.getItemById)
				items.PUT("/:id", h.updateItem)
				items.DELETE("/:id", h.deleteItem)
			}
		}
	}

	return router
}
