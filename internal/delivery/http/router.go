package http

import (
	"log"
	"attendance-system/internal/config"
	"attendance-system/internal/delivery/http/handler"
	customMiddleware "attendance-system/internal/delivery/http/middleware"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	attendanceHandler *handler.AttendanceHandler,
	jwtConfig config.JWTConfig,
) *echo.Echo {
	
	e := echo.New()

	// Global middleware
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		LogMethod:   true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				log.Printf("[%s] %s %s - Status: %d", v.Method, v.URI, c.RealIP(), v.Status)
			} else {
				log.Printf("[%s] %s %s - Status: %d - Error: %v", v.Method, v.URI, c.RealIP(), v.Status, v.Error)
			}
			return nil
		},
	}))
	e.Use(middleware.Recover())

	// no authentication
	e.POST("/api/auth/register", authHandler.Register)
	e.POST("/api/auth/login", func(c echo.Context) error {
		return authHandler.Login(c,jwtConfig)
	})

	// JWT Protected routes
	api := e.Group("/api")
	api.Use(customMiddleware.JWTMiddleware(jwtConfig))

	// User routes
	api.DELETE("/users/:id", userHandler.Delete)

	// Attendance routes
	api.POST("/attendances", attendanceHandler.Create)
	api.PUT("/attendances/checkout", attendanceHandler.CheckOut)
	api.DELETE("/attendances/:id", attendanceHandler.Delete)

	return e
}
