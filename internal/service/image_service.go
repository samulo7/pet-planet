package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"pet-planet/internal/model"
	"pet-planet/internal/pkg/redis"
	"pet-planet/internal/pkg/upload"
	"pet-planet/internal/repository"

	"gorm.io/gorm"
)

type ImageService struct {
	imageRepo *repository.ImageRepository
	uploader  *upload.OSSUploader
}

func NewImageService(imageRepo *repository.ImageRepository, uploader *upload.OSSUploader) *ImageService {
	return &ImageService{
		imageRepo: imageRepo,
		uploader:  uploader,
	}
}

// 上传图像
func (s *ImageService) Upload(file *multipart.FileHeader, userID uint64) (*model.Image, error) {
	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowedExts[ext] {
		return nil, errors.New("不支持的图像格式")
	}

	// 验证文件大小（10MB）
	if file.Size > 10*1024*1024 {
		return nil, errors.New("图像文件过大，最大支持 10MB")
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 获取图像尺寸
	imgConfig, _, err := image.DecodeConfig(src)
	width, height := 0, 0
	if err == nil {
		width = imgConfig.Width
		height = imgConfig.Height
	}

	// 重新打开文件用于上传
	src.Close()
	src, err = file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 上传到 OSS
	contentType := "image/jpeg"
	switch ext {
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".webp":
		contentType = "image/webp"
	}

	imageURL, err := s.uploader.Upload(src, file.Filename, contentType)
	if err != nil {
		return nil, err
	}

	// 创建图像记录
	img := &model.Image{
		UserID:   userID,
		Title:    file.Filename,
		ImageURL: imageURL,
		Type:     model.ImageTypeUserUpload,
		Width:    width,
		Height:   height,
		FileSize: file.Size,
		Status:   model.ImageStatusNormal,
	}

	if err := s.imageRepo.Create(img); err != nil {
		return nil, err
	}

	return img, nil
}

// 发布图像(设置标题、描述、标签)
func (s *ImageService) Publish(id uint64, title, description string, tags []string, userID uint64) error {
	img, err := s.imageRepo.FindByID(id)
	if err != nil {
		return err
	}

	if img.UserID != userID {
		return errors.New("无权操作")
	}

	img.Title = title
	img.Description = description

	if err := s.imageRepo.Update(img); err != nil {
		return err
	}

	// 添加标签
	for _, tag := range tags {
		if tag != "" {
			s.imageRepo.AddTag(id, tag)
		}
	}

	return nil
}

// 获取图像列表(带Redis缓存)
func (s *ImageService) List(page, pageSize int) ([]*model.Image, int64, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("images:list:%d:%d", page, pageSize)

	// 先查Redis
	cached, err := redis.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var images []*model.Image
		if err := json.Unmarshal([]byte(cached), &images); err == nil {
			_, total, err := s.imageRepo.List(page, pageSize)
			if err != nil {
				return nil, 0, err
			}
			return images, total, nil
		}
	}

	// 查数据库
	images, total, err := s.imageRepo.List(page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	// 写入Redis(5分钟)
	if data, err := json.Marshal(images); err == nil {
		redis.Set(ctx, cacheKey, string(data), 5*time.Minute)
	}

	return images, total, nil
}

// 获取图像详情
func (s *ImageService) GetByID(id uint64) (*model.Image, error) {
	img, err := s.imageRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("图像不存在")
		}
		return nil, err
	}

	// 增加浏览量
	s.imageRepo.IncrementViewCount(id)

	return img, nil
}

// 我的图像列表
func (s *ImageService) MyImages(userID uint64, page, pageSize int) ([]*model.Image, int64, error) {
	return s.imageRepo.FindByUserID(userID, page, pageSize)
}

// 删除图像
func (s *ImageService) Delete(id uint64, userID uint64) error {
	img, err := s.imageRepo.FindByID(id)
	if err != nil {
		return err
	}

	if img.UserID != userID {
		return errors.New("无权操作")
	}

	return s.imageRepo.Delete(id)
}

// 根据标签搜索图像
func (s *ImageService) SearchByTag(tag string, page, pageSize int) ([]*model.Image, int64, error) {
	return s.imageRepo.FindByTag(tag, page, pageSize)
}

// 添加标签
func (s *ImageService) AddTag(imageID uint64, tag string, userID uint64) error {
	img, err := s.imageRepo.FindByID(imageID)
	if err != nil {
		return err
	}

	if img.UserID != userID {
		return errors.New("无权操作")
	}

	return s.imageRepo.AddTag(imageID, tag)
}

// 删除标签
func (s *ImageService) DeleteTag(imageID uint64, tag string, userID uint64) error {
	img, err := s.imageRepo.FindByID(imageID)
	if err != nil {
		return err
	}

	if img.UserID != userID {
		return errors.New("无权操作")
	}

	return s.imageRepo.DeleteTag(imageID, tag)
}
