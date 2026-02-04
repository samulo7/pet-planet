package ffmpeg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// VideoInfo 是用来存储视频文件信息的结构体
type VideoInfo struct {
	Duration  string
	Width     int
	Height    int
	Bitrate   string
	CodecName string
}

// FFmpeg 类型，用于封装 FFmpeg 的相关操作
type FFmpeg struct {
	path string
}

// NewFFmpeg 是 FFmpeg 的构造函数
// 它接收 FFmpeg 执行路径，返回一个 FFmpeg 实例
func NewFFmpeg(path string) *FFmpeg {
	return &FFmpeg{
		path: path,
	}
}

// Transcode 进行视频转码操作
func (f *FFmpeg) Transcode(inputPath, outputPath string) error {
	// 构造命令：ffmpeg -i input.mp4 output.avi
	cmd := exec.Command(f.path, "-i", inputPath, outputPath)

	// 设置标准输出和错误输出
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 执行命令并返回错误
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("视频转码失败: %v", err)
	}
	return nil
}

// GenerateThumbnail 生成视频缩略图
// timePoint 是视频中的某个时间点，单位为秒
func (f *FFmpeg) GenerateThumbnail(inputPath, outputPath string, timePoint int) error {
	// 构造命令：ffmpeg -i input.mp4 -ss 00:00:05 -vframes 1 output.png
	cmd := exec.Command(f.path, "-i", inputPath, "-ss", fmt.Sprintf("%d", timePoint), "-vframes", "1", outputPath)

	// 设置标准输出和错误输出
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 执行命令并返回错误
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("生成缩略图失败: %v", err)
	}
	return nil
}

// GetVideoInfo 获取视频文件的详细信息
func (f *FFmpeg) GetVideoInfo(inputPath string) (*VideoInfo, error) {
	// 获取视频信息命令：ffmpeg -i input.mp4
	cmd := exec.Command(f.path, "-i", inputPath)

	// 获取 FFmpeg 的输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("获取视频信息失败: %v", err)
	}

	// 解析输出获取视频信息
	videoInfo := &VideoInfo{}
	for _, line := range strings.Split(string(output), "\n") {
		if strings.Contains(line, "Duration") {
			// 提取视频时长
			parts := strings.Fields(line)
			videoInfo.Duration = parts[1]
		} else if strings.Contains(line, "Video:") {
			// 提取视频分辨率和编码方式
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "Video:" {
					// 提取宽高信息
					videoInfo.Width = parseResolution(parts[i+2])
					videoInfo.Height = parseResolution(parts[i+3])
					videoInfo.CodecName = parts[i+4]
				}
			}
		}
	}

	return videoInfo, nil
}

// parseResolution 用来解析宽高格式（例如 1280x720）
func parseResolution(res string) int {
	parts := strings.Split(res, "x")
	if len(parts) == 2 {
		// 可以转换为整数
		return atoi(parts[0])
	}
	return 0
}

// atoi 将字符串转换为整数
func atoi(str string) int {
	var i int
	_, err := fmt.Sscanf(str, "%d", &i) // 将 &i 传给 fmt.Sscanf
	if err != nil {
		fmt.Println("Error:", err)
		return 0 // 如果有错误，返回默认值 0
	}
	return i
}

// Compress 压缩视频
func (f *FFmpeg) Compress(inputPath, outputPath string) error {
	// 构造压缩命令：ffmpeg -i input.mp4 -b:v 1M output.mp4
	cmd := exec.Command(f.path, "-i", inputPath, "-b:v", "1M", outputPath)

	// 设置标准输出和错误输出
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// 执行命令并返回错误
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("视频压缩失败: %v", err)
	}
	return nil
}
