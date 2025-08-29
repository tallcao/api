package routes

import (
	"api/handlers"
	"api/services/websocket"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine) {

	// r.Use(cors.Default())

	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		// AllowOrigins: []string{
		// 	"http://10.0.0.117:5173", // 你的本地前端开发服务器（如 React, Vue, Angular）
		// 	// "https://your-production-frontend.com", // 你的生产环境前端域名
		// 	// 如果有其他前端或子域名，请在此处添加
		// 	// "http://192.168.1.100:8081", // 例如：一个特定的 IP 和端口
		// },
		// 允许的 HTTP 方法。请确保包含你的 API 使用的所有方法。
		// "OPTIONS" 方法用于 CORS 预检请求 (Preflight Request)，务必包含。
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		// ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		// 预检请求 (OPTIONS 请求) 结果可以被浏览器缓存的时间。
		// 值越大，预检请求的次数越少。
		MaxAge: 12 * time.Hour, // 缓存 12 小时

		AllowWebSockets: true,
	}))

	r.POST("/api/login", handlers.Login)
	r.POST("/api/refresh-token", handlers.RefreshToken)

	r.GET("/api/ws", websocket.WebSocketHandler)

	auth := r.Group("/api")
	// auth.Use(middleware.JWTAuthMiddleware())

	// auth.GET("/ws", websocket.WebSocketHandler)

	automations := auth.Group("/automations")
	{
		automations.POST("", handlers.CreateAutomation)
		automations.GET("", handlers.ListAutomations)
		automations.GET("/:uuid", handlers.GetAutomation)
		automations.PUT("/:uuid", handlers.UpdateAutomation)
		automations.DELETE("/:uuid", handlers.DeleteAutomation)
	}

	locations := auth.Group("/locations")
	{
		locations.POST("", handlers.CreateLocation)
		locations.GET("", handlers.ListLocations)
		locations.GET("/:uuid", handlers.GetLocation)
		locations.PUT("/:uuid", handlers.UpdateLocation)
		locations.DELETE("/:uuid", handlers.DeleteLocation)
		locations.GET("/:uuid/devices", handlers.ListDevicesInLocation)

	}

	converters := auth.Group("/converters")
	{
		converters.GET("", handlers.ListConverters)
	}

	nodes := auth.Group("/nodes")
	{
		nodes.GET("", handlers.ListNodes)
		nodes.GET("/:uuid", handlers.GetNode)
		nodes.GET("/:uuid/serials", handlers.ListNodeSerials)
		nodes.GET("/:uuid/converters", handlers.ListNodeConverters)
		nodes.PUT("/:uuid/pairing", handlers.NodeLoraPairing)
	}

	devices := auth.Group("/devices")
	{
		devices.GET("", handlers.ListDevices)
		devices.POST("/serial", handlers.CreateSerialDevice)
		devices.POST("/converter", handlers.CreateConverterDevice)
		devices.GET("/:uuid", handlers.GetDevice)
		devices.PUT("/:uuid", handlers.UpdateDevice)
		devices.DELETE("/:uuid", handlers.DeleteDevice)
		devices.GET("/:uuid/lines", handlers.ListDeviceLines)

	}
	zigbee := auth.Group("/zigbee")
	{
		zigbee.GET("", handlers.ListZigbeeDevices)
		zigbee.PUT("/pairing", handlers.ZigbeePairing)

	}

	controllers := auth.Group("/controllers")
	{
		controllers.GET("", handlers.ListControllers)
		// controllers.GET("/:uuid", handlers.GetController)
		// controllers.GET("/keys/:key_uuid/actions", handlers.ListKeyActions)
		// controllers.PUT("/actions/:action_uuid", handlers.UpdateKeyAction)
	}

	commands := auth.Group("/commands")
	{
		commands.POST("", handlers.CreateCommand)

	}

	states := auth.Group("/states")
	{
		states.GET("/:uuid", handlers.GetDeviceState)
		states.GET("/", handlers.ListDeviceState)
	}
	models := auth.Group("/models")
	{
		models.GET("", handlers.ListDeviceModels)
		models.GET("/:uuid", handlers.GetDeviceModel)
		models.POST("", handlers.CreateDeviceModel)
		models.PUT("/:uuid", handlers.UpdateDeviceModel)
		models.DELETE("/:uuid", handlers.DeleteDeviceModel)
	}

	vendors := auth.Group("/vendors")
	{
		vendors.GET("", handlers.ListVendors)
		vendors.GET("/:uuid", handlers.GetVendor)
		vendors.POST("", handlers.CreateVendor)
		vendors.PUT("/:uuid", handlers.UpdateVendor)
		vendors.DELETE("/:uuid", handlers.DeleteVendor)

	}
	categories := auth.Group("/categories")
	{
		categories.GET("", handlers.ListCategories)
		categories.GET("/:uuid", handlers.GetCategory)
		categories.POST("", handlers.CreateCategory)
		categories.PUT("/:uuid", handlers.UpdateCategory)
		categories.DELETE("/:uuid", handlers.DeleteCategory)
	}

	scenes := auth.Group("/scenes")
	{
		scenes.GET("", handlers.ListScenes)
		scenes.GET("/:uuid", handlers.GetScene)
		scenes.POST("", handlers.CreateScene)
		scenes.PUT("/:uuid", handlers.UpdateScene)
		scenes.DELETE("/:uuid", handlers.DeleteScene)

		scenes.PUT("/:uuid/execute", handlers.ExecuteScene)

	}
}
