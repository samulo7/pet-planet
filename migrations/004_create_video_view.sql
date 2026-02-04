-- 1. 视频播放记录表（已在上面）
CREATE TABLE `video_views` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `video_id` BIGINT UNSIGNED NOT NULL COMMENT '视频ID',
  `user_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '用户ID',
  `duration` INT DEFAULT 0 COMMENT '播放时长(秒)',
  `completed` BOOLEAN DEFAULT FALSE COMMENT '是否播放完成',
  `ip` VARCHAR(50) DEFAULT NULL COMMENT 'IP地址',
  `user_agent` VARCHAR(500) DEFAULT NULL COMMENT '用户代理',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_video_id` (`video_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_created_at` (`created_at`),
  FOREIGN KEY (`video_id`) REFERENCES `videos`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频播放记录表';

-- 2. 视频统计表（每日汇总）
CREATE TABLE `video_stats` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `video_id` BIGINT UNSIGNED NOT NULL COMMENT '视频ID',
  `date` DATE NOT NULL COMMENT '统计日期',
  `view_count` INT DEFAULT 0 COMMENT '播放次数',
  `unique_views` INT DEFAULT 0 COMMENT '独立观看数',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `comment_count` INT DEFAULT 0 COMMENT '评论数',
  `share_count` INT DEFAULT 0 COMMENT '分享数',
  `avg_duration` DECIMAL(10,2) DEFAULT 0 COMMENT '平均播放时长',
  `completion_rate` DECIMAL(5,2) DEFAULT 0 COMMENT '完播率(%)',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_video_date` (`video_id`, `date`),
  KEY `idx_date` (`date`),
  FOREIGN KEY (`video_id`) REFERENCES `videos`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频统计表';