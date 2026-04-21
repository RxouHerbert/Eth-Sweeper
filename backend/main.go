package main

import (
	"eth-sweeper/db"
	"eth-sweeper/handler"
	"eth-sweeper/middleware"
	"eth-sweeper/service"
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	if err := db.Connect(); err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Disconnect()

	etherscanClient := service.NewEtherscanClient()
	clientFactory := service.NewClientFactory()

	wsHub := service.NewWSHub(clientFactory)
	go wsHub.Run()
	go wsHub.StartPolling()

	wsHandler := handler.NewWSHandler(wsHub)

	graphService := service.NewGraphService(etherscanClient)
	authService := service.NewAuthService()
	userService := service.NewUserService()

	ensService := service.NewENSService(etherscanClient)
	csvService := service.NewCSVService(etherscanClient)
	gasService := service.NewGasService(etherscanClient)
	approvalsService := service.NewApprovalsService(etherscanClient)
	decodeService := service.NewDecodeService(etherscanClient)
	riskService := service.NewRiskService(etherscanClient)

	h := handler.NewHandler(clientFactory, graphService, ensService, csvService, gasService, approvalsService, decodeService, riskService)
	ah := handler.NewAuthHandler(authService)
	uh := handler.NewUserHandler(userService)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	r.GET("/ws", wsHandler.HandleWebSocket)

	api := r.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Chain info
		api.GET("/chains", h.GetChains)

		// Public routes
		api.POST("/scan", h.ScanAddress)
		api.POST("/graph", h.GetGraph)
		api.POST("/balance", h.GetBalance)

		// Auth routes
		api.GET("/auth/nonce", ah.GetNonce)
		api.POST("/auth/verify", ah.Verify)
		api.GET("/auth/me", middleware.JWTAuth(authService), ah.Me)

		// User data routes (require auth)
		user := api.Group("/user", middleware.JWTAuth(authService))
		{
			user.GET("/marks", uh.GetMarks)
			user.POST("/marks", uh.SetMark)
			user.DELETE("/marks", uh.DeleteAllMarks)
			user.GET("/names", uh.GetNames)
			user.POST("/names", uh.SetName)
			user.GET("/history", uh.GetHistory)
			user.POST("/history", uh.AddHistory)
		}

		api.POST("/resolve-ens", h.ResolveENS)
		api.POST("/export", h.ExportCSV)
		api.POST("/gas-analytics", h.GetGasAnalytics)
		api.POST("/token-approvals", h.GetTokenApprovals)
		api.POST("/risk-score", h.GetRiskScore)
		api.POST("/contract-decode", h.DecodeContract)
		api.POST("/top-holders", h.GetTopHolders)
		api.GET("/influencers", h.GetInfluencers)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
