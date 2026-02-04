package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"pet-planet/internal/model"
	"pet-planet/internal/pkg/ffmpeg"
	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/repository"

	"gorm.io/gorm"
)

type VideoService struct {
	videoRepo *repository.VideoRepository
	uploader  *upload.OSSUploader
}

func NewVideoService(videoRepo *repository.VideoRepository, uploader *upload.OSSUploader) *VideoService {
	return &VideoService{
		videoRepo: videoRepo,
		uploader:  uploader,
	}
}

// 清除视频列表相关缓存
func (s *VideoService) clearVideoListCache() {
	ctx := context.Background()

	// 删除总数缓存
	redis.Del(ctx, "videos:total")

	// 删除所有列表缓存（使用KEYS查找匹配的key）
	keys, err := redis.Client.Keys(ctx, "videos:list:*").Result()
	if err == nil && len(keys) > 0 {
		redis.Del(ctx, keys...)
	}
}

// 上传视频
func (s *VideoService) Upload(file *multipart.FileHeader, userID uint64) (*model.Video, error) {
	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".mp4": true, ".avi": true, ".mov": true}
	if !allowedExts[ext] {
		return nil, errors.New("不支持的视频格式")
	}

	// 验证文件大小（500MB）
	if file.Size > 500*1024*1024 {
		return nil, errors.New("视频文件过大，最大支持 500MB")
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 上传到 OSS
	videoURL, err := s.uploader.Upload(src, file.Filename, "video/mp4")
	if err != nil {
		return nil, err
	}

	// 创建视频记录
	video := &model.Video{
		UserID:   userID,
		Title:    file.Filename,
		VideoURL: videoURL,
		FileSize: file.Size,
		Status:   1,
	}

	if err := s.videoRepo.Create(video); err != nil {
		return nil, err
	}
	// 推送转码任务到 Redis 队列
	task := map[string]interface{}{
		"video_id":  video.ID,
		"video_url": video.VideoURL,
	}
	data, _ := json.Marshal(task)
	redis.Client.LPush(context.Background(), "video:transcode:queue", data)

	// 清除缓存,让下次查询重新加载
	s.clearVideoListCache()

	return video, nil
}

// 新增一个 Worker 方法
func (s *VideoService) StartTranscodeWorker() {
	ff := ffmpeg.NewFFmpeg("ffmpeg")
	ctx := context.Background()

	for {
		res, err := redis.Client.BRPop(ctx, 0, "video:transcode:queue").Result()
		if err != nil {
			fmt.Println("取任务失败:", err)
			continue
		}

		var task map[string]interface{}
		json.Unmarshal([]byte(res[1]), &task)

		videoID := uint64(task["video_id"].(float64))
		inputURL := task["video_url"].(string)

		// 下载原始视频到本地临时目录（伪代码）
		objectKey := upload.ParseObjectKey(inputURL) // 从完整的 OSS URL 提取出 objectKey
		inputPath, err := s.uploader.Download(objectKey, "./tmp")
		if err != nil {
			s.videoRepo.UpdateTranscodeStatus(videoID, 3) // 下载失败
			return
		}

		// 1. 转码
		outputPath := fmt.Sprintf("./tmp/%d_transcoded.mp4", videoID)
		if err := ff.Transcode(inputPath, outputPath); err != nil {
			s.videoRepo.UpdateTranscodeStatus(videoID, 3) // 转码失败
			continue
		}

		// 2. 上传转码后的视频
		transcodedURL, _ := s.uploader.UploadFile(outputPath, fmt.Sprintf("%d_transcoded.mp4", videoID), "video/mp4")

		// 3. 生成封面图
		coverPath := fmt.Sprintf("tmp/%d_cover.png", videoID)
		if err := ff.GenerateThumbnail(outputPath, coverPath, 2); err != nil {
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		coverURL, _ := s.uploader.UploadFile(coverPath, fmt.Sprintf("%d_cover.png", videoID), "image/png")

		// 4. 更新视频记录
		s.videoRepo.UpdateTranscodeResult(videoID, transcodedURL, coverURL, 0, 0, 0, 0)

		fmt.Printf("视频 %d 转码完成\n", videoID)
	}
}

// 发布视频（设置标题、描述）
func (s *VideoService) Publish(id uint64, title, description string, userID uint64) error {
	video, err := s.videoRepo.FindByID(id)
	if err != nil {
		return err
	}

	if video.UserID != userID {
		return errors.New("无权操作")
	}

	video.Title = title
	video.Description = description

	if err := s.videoRepo.Update(video); err != nil {
		return err
	}

	// 清除缓存,让下次查询重新加载
	s.clearVideoListCache()

	return nil
}

// 获取视频列表（带Redis缓存）
func (s *VideoService) List(page, pageSize int) ([]*model.Video, int64, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("videos:list:%d:%d", page, pageSize)
	totalCacheKey := "videos:total"

	// 1. 尝试从缓存获取videos和total
	var videos []*model.Video
	var total int64

	cached, err := redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		json.Unmarshal([]byte(cached), &videos)

		// total也缓存,但TTL短一些(1分钟)
		if totalStr, err := redis.Get(ctx, totalCacheKey); err == nil {
			fmt.Sscanf(totalStr, "%d", &total)
			return videos, total, nil
		}
	}

	// 2. 缓存未命中,查数据库
	videos, total, err = s.videoRepo.List(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	// 2.1 叠加 Redis 实时播放量
	for _, v := range videos {
		viewKey := fmt.Sprintf("view:video:%d", v.ID)
		if extraStr, err := redis.Get(ctx, viewKey); err == nil {
			if extra, err := strconv.ParseInt(extraStr, 10, 64); err == nil {
				v.ViewCount += int(extra)
			}
		}
	}
	// 3. 写入缓存
	if data, _ := json.Marshal(videos); data != nil {
		redis.Set(ctx, cacheKey, string(data), 5*time.Minute)
	}
	redis.Set(ctx, totalCacheKey, fmt.Sprintf("%d", total), 1*time.Minute)

	return videos, total, nil
}

// 获取视频详情
func (s *VideoService) GetByID(id uint64) (*model.Video, error) {
	video, err := s.videoRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("视频不存在")
		}
		return nil, err
	}

	// ⚠️ 1.改用Redis计数,避免每次写数据库
	ctx := context.Background()
	viewKey := fmt.Sprintf("count:view:video:%d", id)
	redis.Client.Incr(ctx, viewKey)
	// 2. 读取Redis实时播放量并叠加到数据库值
	if extraStr, err := redis.Client.Get(ctx, viewKey).Result(); err == nil {
		if extra, err := strconv.ParseInt(extraStr, 10, 64); err == nil {
			video.ViewCount += int(extra)
		}
	}
	// 可选:异步同步到数据库(每100次或定时任务)
	// ⭐ 新增：补充用户粉丝数和关注数
	followerCountKey := fmt.Sprintf("count:follower:user:%d", video.UserID)
	followingCountKey := fmt.Sprintf("count:following:user:%d", video.UserID)

	fc, _ := redis.Client.Get(ctx, followerCountKey).Int64()
	fgc, _ := redis.Client.Get(ctx, followingCountKey).Int64()

	video.User.FollowerCount = int(fc)
	video.User.FollowingCount = int(fgc)
	return video, nil
}

// 我的视频列表
func (s *VideoService) MyVideos(userID uint64, page, pageSize int) ([]*model.Video, int64, error) {
	return s.videoRepo.FindByUserID(userID, page, pageSize)
}

// 删除视频
func (s *VideoService) Delete(id uint64, userID uint64) error {
	video, err := s.videoRepo.FindByID(id)
	if err != nil {
		return err
	}

	if video.UserID != userID {
		return errors.New("无权操作")
	}

	if err := s.videoRepo.Delete(id); err != nil {
		return err
	}

	// ⭐ 清除相关缓存
	s.clearVideoListCache()

	return nil
}

// internal/service/video_service.go (新增方法)

// 记录播放
func (s *VideoService) RecordView(videoID, userID int64, duration int, completed bool, ip, userAgent string) error {
	// 1. Redis 计数 (实时)
	ctx := context.Background()
	cacheKey := fmt.Sprintf("view:video:%d", videoID)
	redis.Client.Incr(ctx, cacheKey)

	// 2. 异步更新数据库 (每100次播放同步一次)
	if countStr, err := redis.Get(ctx, cacheKey); err == nil {
		if count, err := strconv.ParseInt(countStr, 10, 64); err == nil && count%100 == 0 {
			go s.syncViewCountToDB(uint64(videoID))
		}
	}

	// 3. 记录详细播放历史 (可选)
	view := &model.VideoView{
		VideoID:   videoID,
		UserID:    userID,
		Duration:  duration,
		Completed: completed,
		IP:        ip,
		UserAgent: userAgent,
	}
	go s.videoRepo.CreateViewRecord(view)

	return nil
}

// 同步播放量到数据库
func (s *VideoService) syncViewCountToDB(videoID uint64) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("view:video:%d", videoID)

	countStr, err := redis.Get(ctx, cacheKey)
	if err != nil {
		return
	}
	count, err := strconv.ParseInt(countStr, 10, 64)
	if err != nil {
		return
	}

	// 更新数据库
	s.videoRepo.IncrementViewCount(videoID)

	// 重置Redis计数器
	redis.Client.DecrBy(ctx, cacheKey, count)
}

// 获取视频统计
func (s *VideoService) GetStats(videoID int64) (*repository.VideoStats, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("stats:video:%d", videoID)

	// 1. 尝试从缓存读取
	cached, err := redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var stats repository.VideoStats
		if err := json.Unmarshal([]byte(cached), &stats); err == nil {
			// 叠加 Redis 中的实时播放量
			viewKey := fmt.Sprintf("view:video:%d", videoID)
			if extraStr, err := redis.Get(ctx, viewKey); err == nil {
				if extra, err := strconv.ParseInt(extraStr, 10, 64); err == nil {
					stats.ViewCount += int(extra)
				}
			}
			return &stats, nil
		}
	}

	// 2. 缓存未命中 → 查数据库
	stats, err := s.videoRepo.GetStats(videoID)
	if err != nil {
		return nil, err
	}

	// 3. 写入缓存（设置 TTL）
	if data, err := json.Marshal(stats); err == nil {
		redis.Set(ctx, cacheKey, string(data), 5*time.Minute)
	}

	// 4. 叠加 Redis 中的实时播放量
	viewKey := fmt.Sprintf("view:video:%d", videoID)
	if extraStr, err := redis.Get(ctx, viewKey); err == nil {
		if extra, err := strconv.ParseInt(extraStr, 10, 64); err == nil {
			stats.ViewCount += int(extra)
		}
	}
	return stats, nil

}

// 调试版 Worker
func (s *VideoService) StartTranscodeWorkerDebug() {
	ff := ffmpeg.NewFFmpeg("ffmpeg")
	ctx := context.Background()

	fmt.Println("[Worker] 启动转码 Worker，开始监听队列...")

	for {
		res, err := redis.Client.BRPop(ctx, 0, "video:transcode:queue").Result()
		if err != nil {
			fmt.Println("[Worker] 取任务失败:", err)
			continue
		}

		fmt.Println("[Worker] 收到任务:", res[1])

		var task map[string]interface{}
		if err := json.Unmarshal([]byte(res[1]), &task); err != nil {
			fmt.Println("[Worker] 解析任务失败:", err)
			continue
		}

		videoID := uint64(task["video_id"].(float64))
		inputURL := task["video_url"].(string)
		fmt.Printf("[Worker] 开始处理视频 %d，原始地址: %s\n", videoID, inputURL)

		// 下载原始视频
		objectKey := upload.ParseObjectKey(inputURL)
		fmt.Println("[Worker] 下载视频，objectKey:", objectKey)
		inputPath, err := s.uploader.Download(objectKey, "/tmp")
		if err != nil {
			fmt.Println("[Worker] 下载失败:", err)
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		fmt.Println("[Worker] 下载成功，本地路径:", inputPath)

		// 转码
		outputPath := fmt.Sprintf("tmp/%d_transcoded.mp4", videoID)
		fmt.Println("[Worker] 开始转码...")
		if err := ff.Transcode(inputPath, outputPath); err != nil {
			fmt.Println("[Worker] 转码失败:", err)
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		fmt.Println("[Worker] 转码完成，输出路径:", outputPath)

		// 上传转码后的视频
		fmt.Println("[Worker] 上传转码后的视频到 OSS...")
		transcodedURL, err := s.uploader.UploadFile(outputPath, fmt.Sprintf("%d_transcoded.mp4", videoID), "video/mp4")
		if err != nil {
			fmt.Println("[Worker] 上传转码视频失败:", err)
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		fmt.Println("[Worker] 上传成功，转码后视频地址:", transcodedURL)

		// 生成封面图
		coverPath := fmt.Sprintf("./tmp/%d_cover.png", videoID)
		fmt.Println("[Worker] 生成封面图...")
		if err := ff.GenerateThumbnail(outputPath, coverPath, 2); err != nil {
			fmt.Println("[Worker] 生成封面图失败:", err)
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		fmt.Println("[Worker] 封面图生成完成:", coverPath)

		// 上传封面图
		fmt.Println("[Worker] 上传封面图到 OSS...")
		coverURL, err := s.uploader.UploadFile(coverPath, fmt.Sprintf("%d_cover.png", videoID), "image/png")
		if err != nil {
			fmt.Println("[Worker] 上传封面图失败:", err)
			s.videoRepo.UpdateTranscodeStatus(videoID, 3)
			continue
		}
		fmt.Println("[Worker] 上传成功，封面图地址:", coverURL)

		// 更新数据库
		fmt.Println("[Worker] 更新数据库转码结果...")
		s.videoRepo.UpdateTranscodeResult(videoID, transcodedURL, coverURL, 0, 0, 0, 0)

		fmt.Printf("[Worker] 视频 %d 转码流程完成 ✅\n", videoID)
	}
}
