package upload

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type OSSUploader struct {
	client *oss.Client
	bucket *oss.Bucket
}

func NewOSSUploader(endpoint, accessKey, secretKey, bucketName string) (*OSSUploader, error) {
	client, err := oss.New(endpoint, accessKey, secretKey)
	if err != nil {
		return nil, err
	}

	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, err
	}

	return &OSSUploader{
		client: client,
		bucket: bucket,
	}, nil
}

// 上传文件
func (u *OSSUploader) Upload(reader io.Reader, filename string, contentType string) (string, error) {
	// 生成唯一文件名：videos/2024/12/04/1733295123456789.mp4
	ext := filepath.Ext(filename)
	objectKey := fmt.Sprintf("videos/%s/%d%s",
		time.Now().Format("2006/01/02"),
		time.Now().UnixNano(),
		ext,
	)

	// 上传到 OSS
	err := u.bucket.PutObject(objectKey, reader,
		oss.ContentType(contentType),
		oss.ObjectACL(oss.ACLPublicRead),
	)
	if err != nil {
		return "", err
	}

	// 返回文件 URL
	return fmt.Sprintf("https://%s.%s/%s",
		u.bucket.BucketName,
		u.client.Config.Endpoint,
		objectKey,
	), nil
}

func (u *OSSUploader) UploadAvatar(reader io.Reader, filename string, userID int64) (string, error) {
	// 验证文件扩展名
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
	}

	if !allowedExts[ext] {
		return "", fmt.Errorf("不支持的图片格式: %s, 仅支持 jpg, jpeg, png, gif, webp", ext)
	}

	// 生成唯一文件名:avatars/2024/12/04/user_123_1733295123456789.jpg
	objectKey := fmt.Sprintf("avatars/%s/user_%d_%d%s",
		time.Now().Format("2006/01/02"),
		userID,
		time.Now().UnixNano(),
		ext,
	)

	// 设置 Content-Type
	contentType := getImageContentType(ext)

	// 上传到 OSS
	err := u.bucket.PutObject(objectKey, reader,
		oss.ContentType(contentType),
		oss.ObjectACL(oss.ACLPublicRead),
	)
	if err != nil {
		return "", err
	}

	// 返回文件 URL
	return fmt.Sprintf("https://%s.%s/%s",
		u.bucket.BucketName,
		u.client.Config.Endpoint,
		objectKey,
	), nil
}

// 删除文件
func (u *OSSUploader) Delete(objectKey string) error {
	return u.bucket.DeleteObject(objectKey)
}
func (u *OSSUploader) Download(objectKey, localDir string) (string, error) {
	// 确保目录存在
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return "", err
	}

	// 拼接本地保存路径
	localPath := filepath.Join(localDir, filepath.Base(objectKey))

	// 从 OSS 下载到本地文件
	if err := u.bucket.GetObjectToFile(objectKey, localPath); err != nil {
		return "", err
	}

	return localPath, nil
}

// 删除旧头像（从 URL 中解析 objectKey 后删除）
func (u *OSSUploader) DeleteAvatarByURL(avatarURL string) error {
	if avatarURL == "" {
		return nil
	}
	objectKey := ParseObjectKey(avatarURL)
	return u.Delete(objectKey)
}

func (u *OSSUploader) UploadFile(localPath, objectKey, contentType string) (string, error) {
	err := u.bucket.PutObjectFromFile(objectKey, localPath,
		oss.ContentType(contentType),
		oss.ObjectACL(oss.ACLPublicRead),
	)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://%s.%s/%s",
		u.bucket.BucketName,
		u.client.Config.Endpoint,
		objectKey,
	), nil
}
func ParseObjectKey(videoURL string) string {
	parts := strings.SplitN(videoURL, "/", 4)
	if len(parts) >= 4 {
		return parts[3]
	}
	return videoURL
}
func getImageContentType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}
