package routes

import (
	"commerce/controllers"
	adminControllers "commerce/controllers/admin"
	publicControllers "commerce/controllers/public"
	"commerce/helpers"
	"commerce/middlewares"
	ws "commerce/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     helpers.GetCorsOrigin(),
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := router.Group("/app")
	{
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)

		api.GET("/ws/notifications", ws.HandleWebSocket)

		admin := api.Group("/admin")
		admin.Use(middlewares.AuthMiddleware())
		{
			lov := admin.Group("/lov")
			{
				lov.GET("/permissions", adminControllers.GetAllPermissions)
				lov.GET("/roles", adminControllers.GetAllRoles)
				lov.GET("/categories", adminControllers.GetAllCategories)
			}

			// ----------------------------
			// Permissions
			// ----------------------------
			admin.GET("/permissions", middlewares.Permission("permissions-index"), adminControllers.FindPermission)
			admin.POST("/permissions", middlewares.Permission("permissions-create"), adminControllers.CreatePermission)
			admin.PUT("/permissions/:id", middlewares.Permission("permissions-edit"), adminControllers.UpdatePermission)
			admin.GET("/permissions/:id", middlewares.Permission("permissions-show"), adminControllers.FindPermissionById)
			admin.DELETE("/permissions/:id", middlewares.Permission("permissions-delete"), adminControllers.DeletePermission)

			// ----------------------------
			// Roles
			// ----------------------------
			admin.GET("/roles", middlewares.Permission("roles-index"), adminControllers.FindRoles)
			admin.POST("/roles", middlewares.Permission("roles-create"), adminControllers.CreateRole)
			admin.PUT("/roles/:id", middlewares.Permission("roles-edit"), adminControllers.UpdateRole)
			admin.GET("/roles/:id", middlewares.Permission("roles-show"), adminControllers.FindRoleById)
			admin.DELETE("/roles/:id", middlewares.Permission("roles-delete"), adminControllers.DeleteRole)

			// ----------------------------
			// Users
			// ----------------------------
			admin.GET("/users", middlewares.Permission("users-index"), adminControllers.FindUsers)
			admin.POST("/users", middlewares.Permission("users-create"), adminControllers.CreateUser)
			admin.PUT("/users/:id", middlewares.Permission("users-edit"), adminControllers.UpdateUser)
			admin.GET("/users/:id", middlewares.Permission("users-show"), adminControllers.FindUserById)
			admin.DELETE("/users/:id", middlewares.Permission("users-delete"), adminControllers.DeleteUser)

			// ----------------------------
			// Categories
			// ----------------------------
			admin.GET("/categories", middlewares.Permission("categories-index"), adminControllers.FindCategories)
			admin.POST("/categories", middlewares.Permission("categories-create"), adminControllers.CreateCategory)
			admin.PUT("/categories/:id", middlewares.Permission("categories-edit"), adminControllers.UpdateCategory)
			admin.GET("/categories/:id", middlewares.Permission("categories-show"), adminControllers.FindCategoryById)
			admin.DELETE("/categories/:id", middlewares.Permission("categories-delete"), adminControllers.DeleteCategory)

			// ----------------------------
			// Sliders
			// ----------------------------
			admin.GET("/sliders", middlewares.Permission("slider-index"), adminControllers.FindSlider)
			admin.POST("/sliders", middlewares.Permission("slider-create"), adminControllers.CreateSlider)
			admin.DELETE("/sliders/:id", middlewares.Permission("slider-delete"), adminControllers.DeleteSlider)

			// ----------------------------
			// Sliders
			// ----------------------------
			admin.GET("/products", middlewares.Permission("products-index"), adminControllers.FindProducts)
			admin.POST("/products", middlewares.Permission("products-create"), adminControllers.CreateProduct)
			admin.GET("/products/:id", middlewares.Permission("products-show"), adminControllers.FindProductById)
			admin.PUT("/products/:id", middlewares.Permission("products-edit"), adminControllers.UpdateProduct)
			admin.DELETE("/products/:id", middlewares.Permission("products-delete"), adminControllers.DeleteProduct)

			// ----------------------------
			// Customers
			// ----------------------------
			admin.GET("/customers", middlewares.Permission("customers-index"), adminControllers.FindCustomers)

			// ----------------------------
			// Orders
			// ----------------------------
			admin.GET("/orders", middlewares.Permission("orders-index"), adminControllers.FindOrders)
			admin.GET("/orders/:id", middlewares.Permission("orders-show"), adminControllers.FindOrderById)

			// ----------------------------
			// Reports
			// ----------------------------
			admin.GET("/reports/sales", middlewares.Permission("reports-index"), adminControllers.GetSalesReport)
			admin.GET("/reports/orders", middlewares.Permission("reports-index"), adminControllers.GetOrdersReport)
		}

		public := api.Group("/public")
		{
			public.GET("/sliders", publicControllers.GetSliders)
			public.GET("/categories", publicControllers.GetCategories)
			public.GET("/categories/:slug", publicControllers.GetCategoryBySlug)
			public.GET("/products", publicControllers.GetProducts)
			public.GET("/products/:slug", publicControllers.GetProductBySlug)
		}

		userProtected := api.Group("/api")
		userProtected.Use(middlewares.AuthMiddleware())
		{
			userProtected.GET("/carts", publicControllers.GetCarts)
			userProtected.POST("/carts", publicControllers.AddToCart)
			userProtected.PUT("/carts/:id", publicControllers.UpdateCart)
			userProtected.DELETE("/carts/:id", publicControllers.RemoveCart)

			userProtected.GET("/address", publicControllers.GetAddress)
			userProtected.POST("/address", publicControllers.CreateAddress)
			userProtected.PUT("/address/:id", publicControllers.UpdateAddress)
			userProtected.DELETE("/address/:id", publicControllers.DeleteAddress)

			userOrders := api.Group("/orders")
			{
				userOrders.POST("/checkout", publicControllers.Checkout)
				userOrders.GET("/", publicControllers.GetMyOrders)
				userOrders.GET("/:id", publicControllers.GetOrderDetail)
			}

			userReviews := userProtected.Group("/reviews")
			{
				userReviews.POST("/", publicControllers.CreateReview)
				userReviews.GET("/:id", publicControllers.GetReviewByProduct)
			}
		}

	}

	router.Static("/uploads", "./public/uploads")

	return router
}
