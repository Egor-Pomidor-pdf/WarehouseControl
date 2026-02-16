package handler

import (
	"net/http"

	"github.com/Egor-Pomidor-pdf/WarehouseControl/warehouseControl/internal/middleware"
	"github.com/wb-go/wbf/ginext"
)

func NewRouter(hdl *Handler) *ginext.Engine {
	router := ginext.New("release")
	router.Use(ginext.Logger())
	router.Use(ginext.Recovery())
	router.Use(middleware.CORS())

	router.StaticFS("/assets", http.FS(assetsFS))
	router.GET("/", hdl.ServeIndex)
	router.POST("/auth/login", hdl.Login)
	apiRouter := router.Group("/api", middleware.JWTAuth(hdl.cfg.JWTSecret))

	// auth
	apiRouter.GET("/auth/me", hdl.GetCurrentUser)
	

	// users
	apiRouter.GET("/users", hdl.ListUsers)
	
	// items
	apiRouter.GET("/items", hdl.ListItems)
	apiRouter.POST("/items", hdl.CreateItem)
	apiRouter.GET("/items/:id", hdl.GetItem)
	apiRouter.PUT("/items/:id", hdl.UpdateItem)
	apiRouter.DELETE("/items/:id", hdl.DeleteItem)
	apiRouter.GET("/items/:id/history", hdl.GetItemHistory)

	return router
}


