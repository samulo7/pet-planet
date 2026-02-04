package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"pet-planet/internal/pkg/ffmpeg"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/repository"

	"os"
	"strings"

	"github.com/redis/go-redis/v9"
)

type VideoTask struct {
	VideoID   int    `json:"video_id"`
	InputPath string `json:"input_path"`
	VideoURL  string `json:"video_url"` // 原始视频在 OSS 的地址
}

var rdb = redis.NewClient(&redis.Options{
	Addr: "localhost:6379",
})

func ensureTmpDir() {
	if err := os.MkdirAll("./tmp", os.ModePerm); // ✅ 应该是 "./tmp" 不是 "tmp"
	err != nil {
		panic("创建 tmp 目录失败: " + err.Error())
	}
}
func PushTask(task VideoTask) error {
	data, _ := json.Marshal(task)
	return rdb.LPush(context.Background(), "video:transcode:queue", data).Err()
}

func StartWorker(videoRepo *repository.VideoRepository, uploader *upload.OSSUploader) {
	ff := ffmpeg.NewFFmpeg("ffmpeg")
	ctx := context.Background()
	ensureTmpDir()
	for {
		res, err := rdb.BRPop(ctx, 0, "video:transcode:queue").Result()
		if err != nil {
			log.Println("取任务失败:", err)
			continue
		}

		var task VideoTask
		json.Unmarshal([]byte(res[1]), &task)

		// 1.  下载原始视频到项目 tmp 目录
		objectKey := parseObjectKey(task.VideoURL) // 需要你实现这个函数
		inputPath, err := uploader.Download(objectKey, "./tmp")
		if err != nil {
			videoRepo.UpdateTranscodeStatus(uint64(task.VideoID), 3)
			continue
		}

		// 2.  转码输出路径
		outputPath := fmt.Sprintf("./tmp/%d_transcoded.mp4", task.VideoID)
		if err := ff.Transcode(inputPath, outputPath); err != nil {
			fmt.Println("[Worker] 转码失败:", err)
			videoRepo.UpdateTranscodeStatus(uint64(task.VideoID), 3)
			continue
		}

		// 3. 上传转码后的视频
		transcodedURL, err := uploader.UploadFile(outputPath, fmt.Sprintf("videos/%d_transcoded.mp4", task.VideoID), "video/mp4")
		if err != nil {
			videoRepo.UpdateTranscodeStatus(uint64(task.VideoID), 3)
			continue
		}

		// 4. 生成封面
		// 封面图输出路径
		coverPath := fmt.Sprintf("./tmp/%d_cover.png", task.VideoID)
		if err := ff.GenerateThumbnail(outputPath, coverPath, 2); err != nil {
			fmt.Println("[Worker] 生成封面图失败:", err)
			videoRepo.UpdateTranscodeStatus(uint64(task.VideoID), 3)
			continue
		}
		coverURL, err := uploader.UploadFile(
			coverPath,
			fmt.Sprintf("videos/%d_cover.png", task.VideoID),
			"image/png",
		)
		if err != nil {
			videoRepo.UpdateTranscodeStatus(uint64(task.VideoID), 3)
			continue
		}

		// 5. 更新数据库
		videoRepo.UpdateTranscodeResult(uint64(task.VideoID), transcodedURL, coverURL, 0, 0, 0, 0)

		log.Printf("视频 %d 转码完成\n", task.VideoID)
	}
}
func parseObjectKey(videoURL string) string {
	// 假设 videoURL = https://bucket.endpoint/videos/2025/12/15/xxx.mp4
	parts := strings.SplitN(videoURL, "/", 4)
	if len(parts) >= 4 {
		return parts[3] // 返回 videos/2025/12/15/xxx.mp4
	}
	return videoURL
}
