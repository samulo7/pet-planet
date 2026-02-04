package main

import (
	"fmt"
	"log"
	"time"

	"pet-planet/internal/config"
	"pet-planet/internal/database"
	"pet-planet/internal/handler"
	"pet-planet/internal/middleware"
	"pet-planet/internal/pkg/logger"
	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/queue"
	"pet-planet/internal/repository"
	"pet-planet/internal/service"

	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func main() {
	//启动时创建 tmp 目录
	if err := os.MkdirAll("./tmp", 0755); err != nil {
		panic("创建 tmp 目录失败: " + err.Error())
	}
	// 1. 加载配置
	cfg, err := config.LoadConfig("./config")
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// 初始化redis
	redisAddr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	if err := redis.Init(redisAddr, cfg.Redis.Password, cfg.Redis.DB); err != nil {
		log.Fatalf("Redis连接失败: %v", err)
	}
	log.Println("Redis连接成功")

	// 2. 初始化日志
	log, err := logger.InitLogger(cfg.Log.Level)
	if err != nil {
		panic(fmt.Sprintf("Failed to init logger: %v", err))
	}
	defer log.Sync()

	logger.Info("Config loaded successfully")

	// 3. 连接数据库
	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect database", zap.Error(err))
	}
	logger.Info("Database connected successfully")

	// 4. 创建路由
	r := setupRouter(db, log, cfg)

	// 5. 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 6. 启动服务器
	addr := ":" + cfg.Server.Port
	logger.Info("Server starting", zap.String("addr", addr))
	if err := r.Run(addr); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}

// cmd/server/main.go

func setupRouter(db *gorm.DB, logger *zap.Logger, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // React 前端地址
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	// 初始化 OSS Uploader
	uploader, err := upload.NewOSSUploader(
		cfg.OSS.Endpoint,
		cfg.OSS.AccessKey,
		cfg.OSS.SecretKey,
		cfg.OSS.Bucket,
	)
	if err != nil {
		logger.Fatal("Failed to init OSS uploader", zap.Error(err))
	}

	// 初始化 Repository
	userRepo := repository.NewUserRepository(db)
	videoRepo := repository.NewVideoRepository(db)
	imageRepo := repository.NewImageRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	collectionRepo := repository.NewCollectionRepository(db)
	followRepo := repository.NewUserFollowRepository(db)
	usercatRepo := repository.NewUserCatRepository(db)
	catfoodRepo := repository.NewCatfoodRepository(db)
	catfoodRecommendationRepo := repository.NewCatfoodRecommendationRepository(db)
	catfoodReviewRepo := repository.NewCatfoodReviewRepository(db)
	danmuRepo := repository.NewDanmuRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	experienceRepo := repository.NewExperienceRepository(db)

	// 初始化 Service
	reputationService := service.NewReputationService(userRepo, videoRepo, imageRepo, catfoodReviewRepo)
	userService := service.NewUserService(userRepo, videoRepo, imageRepo, reputationService)
	videoService := service.NewVideoService(videoRepo, uploader)
	imageService := service.NewImageService(imageRepo, uploader)
	likeService := service.NewLikeService(likeRepo, videoRepo, commentRepo)
	commentService := service.NewCommentService(commentRepo, videoRepo)
	collectionService := service.NewCollectionService(collectionRepo, videoRepo)
	followService := service.NewUserFollowService(followRepo, userRepo)
	usercatService := service.NewUserCatService(usercatRepo)
	catfoodService := service.NewCatfoodService(catfoodRepo, catfoodRecommendationRepo, usercatRepo)
	danmuService := service.NewDanmuService(danmuRepo, redis.Client)
	catfoodReviewService := service.NewCatfoodReviewService(catfoodReviewRepo, catfoodRepo, userRepo, reputationService)
	notificationService := service.NewNotificationService(notificationRepo, userRepo)
	experienceService := service.NewExperienceService(experienceRepo, userRepo)
	//go videoService.StartTranscodeWorkerDebug()
	// 初始化 Handler
	userHandler := handler.NewUserHandler(userService, uploader)
	videoHandler := handler.NewVideoHandler(videoService, likeService)
	imageHandler := handler.NewImageHandler(imageService)
	likeHandler := handler.NewLikeHandler(likeService, notificationService, videoService, imageService, commentService)
	commentHandler := handler.NewCommentHandler(commentService, notificationService, videoService, imageService, likeService)
	collectionHandler := handler.NewCollectionHandler(collectionService)
	followHandler := handler.NewUserFollowHandler(followService, notificationService)
	usercatHandler := handler.NewUserCatHandler(usercatService)
	catfoodHandler := handler.NewCatfoodHandler(catfoodService, catfoodReviewService)
	danmuHandler := handler.NewDanmuHandler(danmuService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	experienceHandler := handler.NewExperienceHandler(experienceService)
	go queue.StartWorker(videoRepo, uploader)
	// ==================== 注册路由 ====================
	api := r.Group("/api/v1")

	// ==================== 认证相关 ====================
	auth := api.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login", userHandler.Login)
	}

	// ==================== 用户相关 ====================
	users := api.Group("/users")
	{
		// 公开接口(无需登录)
		users.GET("/:id/stats", userHandler.GetUserStats) // 用户统计 (修改这里,应该用 userHandler)
		users.GET("/:id/followers", followHandler.GetUserFollowers)
		users.GET("/:id/following", followHandler.GetUserFollowing)
		users.GET("/:id", userHandler.GetUserProfile) // 用户主页
	}

	// 需要登录的用户接口
	usersAuth := api.Group("/users")
	usersAuth.Use(middleware.AuthMiddleware())
	{
		// 个人信息
		usersAuth.GET("/me", userHandler.GetCurrentUser)
		usersAuth.PUT("/me", userHandler.UpdateProfile)
		usersAuth.POST("/me/avatar", userHandler.UploadAvatar)
		usersAuth.POST("/me/reputation/refresh", userHandler.RefreshReputation)
		// ⭐ "我的"关注/粉丝列表（没有 :id）
		usersAuth.GET("/following", followHandler.GetMyFollowing) // 我的关注
		usersAuth.GET("/followers", followHandler.GetMyFollowers) // 我的粉丝

		// 关注操作
		usersAuth.POST("/:id/follow", followHandler.ToggleFollow)
		usersAuth.GET("/:id/follow/status", followHandler.CheckFollowing)

		// 我的收藏
		usersAuth.GET("/me/collections", collectionHandler.MyCollections)

		// 推荐历史 (补充)
		usersAuth.GET("/me/recommendations", catfoodHandler.GetRecommendations)

		// 猫咪档案
		cats := usersAuth.Group("/me/cats")
		{
			cats.POST("", usercatHandler.Create)
			cats.GET("", usercatHandler.GetList)
			cats.GET("/:id", usercatHandler.GetDetail)
			cats.PUT("/:id", usercatHandler.Update)
			cats.DELETE("/:id", usercatHandler.Delete)
			cats.PUT("/:id/primary", usercatHandler.SetPrimary)
		}
	}
	// ==================== 消息通知相关 ====================
	notifications := api.Group("/notifications")
	notifications.Use(middleware.AuthMiddleware())
	{
		notifications.GET("", notificationHandler.GetList)                     // 获取通知列表
		notifications.PUT("/read", notificationHandler.MarkAsRead)             // 标记已读
		notifications.GET("/unread-count", notificationHandler.GetUnreadCount) // 未读数
		notifications.DELETE("/:id", notificationHandler.Delete)               // 删除通知
	}
	// ==================== 视频相关 ====================
	videos := api.Group("/videos")
	{
		// 公开接口(无需登录)
		videos.GET("", videoHandler.List)
		videos.GET("/:id", middleware.OptionalAuth(), videoHandler.GetDetail)
		videos.POST("/:id/view", videoHandler.RecordView) // 记录播放
		videos.GET("/:id/stats", videoHandler.GetStats)   // 统计数据
		videos.GET("/:id/like/count", likeHandler.GetLikeCount)
		videos.GET("/:id/collection/count", collectionHandler.GetCollectionCount)
		videos.GET("/:id/danmu", danmuHandler.GetList) // 弹幕列表
	}

	// 需要登录的视频接口
	videosAuth := api.Group("/videos")
	videosAuth.Use(middleware.AuthMiddleware())
	{
		videosAuth.POST("/upload", videoHandler.Upload)
		videosAuth.POST("/publish", videoHandler.Publish)
		videosAuth.GET("/my", videoHandler.MyVideos)
		videosAuth.DELETE("/:id", videoHandler.Delete)
		videosAuth.POST("/:id/like", likeHandler.ToggleLike)
		videosAuth.GET("/:id/like/status", likeHandler.CheckLiked)
		videosAuth.POST("/:id/collection", collectionHandler.ToggleCollection)
		videosAuth.GET("/:id/collection/status", collectionHandler.CheckCollected)
		videosAuth.POST("/:id/danmu", danmuHandler.Send)
	}

	// ==================== 图片相关 ====================
	images := api.Group("/images")
	{
		// 公开接口(无需登录)
		images.GET("", imageHandler.List)
		images.GET("/search", imageHandler.SearchByTag)
		images.GET("/:id/like/count", likeHandler.GetImageLikeCount) // 补充
		images.GET("/:id", imageHandler.GetDetail)
	}

	// 需要登录的图片接口
	imagesAuth := api.Group("/images")
	imagesAuth.Use(middleware.AuthMiddleware())
	{
		imagesAuth.POST("/upload", imageHandler.Upload)
		imagesAuth.POST("/publish", imageHandler.Publish)
		imagesAuth.GET("/my", imageHandler.MyImages)
		imagesAuth.DELETE("/:id", imageHandler.Delete)
		imagesAuth.POST("/:id/tags", imageHandler.AddTag)
		imagesAuth.DELETE("/:id/tags/:tag", imageHandler.DeleteTag)
		imagesAuth.POST("/:id/like", likeHandler.ToggleImageLike)       // 补充
		imagesAuth.GET("/:id/like/status", likeHandler.CheckImageLiked) // 补充
	}

	// ==================== 评论相关 ====================
	comments := api.Group("/comments")
	{
		// 公开接口(无需登录)
		comments.GET("", middleware.OptionalAuth(), commentHandler.ListByTarget)
		comments.GET("/:id/replies", commentHandler.ListReplies)
		comments.GET("/count", commentHandler.GetCommentCount)
		comments.GET("/:id/like/count", middleware.OptionalAuth(), likeHandler.GetCommentLikeCount)
	}

	// 需要登录的评论接口
	commentsAuth := api.Group("/comments")
	commentsAuth.Use(middleware.AuthMiddleware())
	{
		commentsAuth.POST("", commentHandler.Create)
		commentsAuth.DELETE("/:id", commentHandler.Delete)
		commentsAuth.POST("/:id/like", likeHandler.ToggleCommentLike)
	}

	// ==================== 猫粮相关 ====================
	catfoods := api.Group("/catfoods")
	{
		// 公开接口(无需登录)
		catfoods.GET("", catfoodHandler.GetList)
		catfoods.GET("/:id", catfoodHandler.GetDetail)
		catfoods.GET("/:id/nutrients", catfoodHandler.GetNutrients)
		catfoods.GET("/:id/reviews", catfoodHandler.GetReviews)
	}

	// 需要登录的猫粮接口
	catfoodsAuth := api.Group("/catfoods")
	catfoodsAuth.Use(middleware.AuthMiddleware())
	{
		catfoodsAuth.POST("/recommend", catfoodHandler.Recommend)
		catfoodsAuth.POST("/:id/reviews", catfoodHandler.CreateReview)
		catfoodsAuth.PUT("/:id/reviews/:reviewId", catfoodHandler.UpdateReview)
		catfoodsAuth.DELETE("/:id/reviews/:reviewId", catfoodHandler.DeleteReview)
	}

	// ==================== 经验分享相关 ====================
	experiences := api.Group("/experiences")
	{
		// 公开接口(无需登录)
		experiences.GET("", experienceHandler.GetList)                  // 获取列表
		experiences.GET("/tags", experienceHandler.GetPopularTags)      // 热门标签
		experiences.GET("/categories", experienceHandler.GetCategories) // 分类列表
		experiences.GET("/:id", experienceHandler.GetDetail)            // 获取详情
	}

	// 需要登录的接口
	experiencesAuth := api.Group("/experiences")
	experiencesAuth.Use(middleware.AuthMiddleware())
	{
		experiencesAuth.POST("", experienceHandler.Create)       // 发布
		experiencesAuth.PUT("/:id", experienceHandler.Update)    // 更新
		experiencesAuth.DELETE("/:id", experienceHandler.Delete) // 删除
	}

	return r
}
