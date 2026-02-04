package repository

import (
	"pet-planet/internal/model"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

// 创建评论
func (r *CommentRepository) Create(comment *model.Comment) error {
	return r.db.Create(comment).Error
}

// 根据ID查询评论
func (r *CommentRepository) FindByID(id uint64) (*model.Comment, error) {
	var comment model.Comment
	err := r.db.Where("id = ? AND status = ?", id, model.CommentStatusNormal).
		Preload("User").
		First(&comment).Error
	return &comment, err
}

// 获取目标的评论列表(一级评论)
func (r *CommentRepository) ListByTarget(targetType int8, targetID int64, page, pageSize int) ([]*model.Comment, int64, error) {
	var comments []*model.Comment
	var total int64

	// 只查询一级评论(parent_id IS NULL)
	query := r.db.Model(&model.Comment{}).
		Where("target_type = ? AND target_id = ? AND parent_id IS NULL AND status = ?",
			targetType, targetID, model.CommentStatusNormal)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询,并预加载用户信息和回复
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Preload("Replies", "status = ?", model.CommentStatusNormal). // 加载子评论
		Preload("Replies.User").                                     // 加载子评论的用户信息
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&comments).Error

	return comments, total, err
}

// 获取评论的回复列表
func (r *CommentRepository) ListReplies(parentID uint64, page, pageSize int) ([]*model.Comment, int64, error) {
	var replies []*model.Comment
	var total int64

	query := r.db.Model(&model.Comment{}).
		Where("parent_id = ? AND status = ?", parentID, model.CommentStatusNormal)

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.
		Preload("User").
		Order("created_at ASC"). // 回复按时间正序
		Offset(offset).
		Limit(pageSize).
		Find(&replies).Error

	return replies, total, err
}

// 删除评论(软删除)
func (r *CommentRepository) Delete(id uint64) error {
	return r.db.Model(&model.Comment{}).
		Where("id = ?", id).
		Update("status", model.CommentStatusDeleted).Error
}

// 统计目标的评论数
func (r *CommentRepository) CountByTarget(targetType int8, targetID int64) (int64, error) {
	var count int64
	err := r.db.Model(&model.Comment{}).
		Where("target_type = ? AND target_id = ? AND status = ?",
			targetType, targetID, model.CommentStatusNormal).
		Count(&count).Error
	return count, err
}

func (r *CommentRepository) IncrLikeCount(commentID uint64) error {
	return r.db.Model(&model.Comment{}).
		Where("id = ?", commentID).
		UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).
		Error
}

// DecrLikeCount 减少评论点赞数 (原子更新)
func (r *CommentRepository) DecrLikeCount(commentID uint64) error {
	return r.db.Model(&model.Comment{}).
		Where("id = ? AND like_count > 0", commentID).
		UpdateColumn("like_count", gorm.Expr("like_count - ?", 1)).
		Error
}
