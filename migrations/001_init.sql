-- PET-PLANET 数据库初始化脚本
-- 使用方法: mysql -u root -p petplanet < migrations/001_init_full.sql

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ============================
-- 1. 用户模块
-- ============================
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `email` VARCHAR(100) DEFAULT NULL COMMENT '邮箱',
  `username` VARCHAR(50) NOT NULL COMMENT '用户名',
  `password_hash` VARCHAR(255) NOT NULL COMMENT '密码哈希',
  `phone` VARCHAR(20) DEFAULT NULL COMMENT '手机号',
  `avatar` VARCHAR(500) DEFAULT NULL COMMENT '头像URL',
  `nickname` VARCHAR(50) DEFAULT NULL COMMENT '昵称',
  `bio` TEXT COMMENT '个人简介',
  `gender` TINYINT DEFAULT 0 COMMENT '性别:0未知,1男,2女',
  `follower_count` INT DEFAULT 0 COMMENT '粉丝数',
  `following_count` INT DEFAULT 0 COMMENT '关注数',
  `video_count` INT DEFAULT 0 COMMENT '视频数',
  `experience_count` INT DEFAULT 0 COMMENT '经验帖数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常,2封禁',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_username` (`username`),
  UNIQUE KEY `uniq_email` (`email`),
  UNIQUE KEY `uniq_phone` (`phone`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

DROP TABLE IF EXISTS `user_cats`;
CREATE TABLE `user_cats` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `name` VARCHAR(50) NOT NULL COMMENT '猫咪名字',
  `breed` VARCHAR(50) DEFAULT NULL COMMENT '品种',
  `age` DECIMAL(3,1) DEFAULT NULL COMMENT '年龄(岁)',
  `weight` DECIMAL(4,2) DEFAULT NULL COMMENT '体重(kg)',
  `gender` TINYINT DEFAULT NULL COMMENT '性别:1公,2母',
  `health_status` TEXT COMMENT '健康状况',
  `dietary_preferences` TEXT COMMENT '饮食偏好',
  `avatar` VARCHAR(500) DEFAULT NULL COMMENT '头像URL',
  `is_primary` BOOLEAN DEFAULT FALSE COMMENT '是否主猫咪',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户猫咪档案表';

DROP TABLE IF EXISTS `user_follows`;
CREATE TABLE `user_follows` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `follower_id` BIGINT UNSIGNED NOT NULL COMMENT '关注者ID',
  `followee_id` BIGINT UNSIGNED NOT NULL COMMENT '被关注者ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_follow` (`follower_id`,`followee_id`),
  KEY `idx_follower` (`follower_id`),
  KEY `idx_followee` (`followee_id`),
  FOREIGN KEY (`follower_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`followee_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='关注关系表';

DROP TABLE IF EXISTS `notifications`;
CREATE TABLE `notifications` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `type` TINYINT NOT NULL COMMENT '1点赞,2评论,3关注,4系统通知',
  `content` TEXT COMMENT '消息内容',
  `related_id` BIGINT DEFAULT NULL COMMENT '关联内容ID',
  `is_read` BOOLEAN DEFAULT FALSE COMMENT '是否已读',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_read` (`user_id`,`is_read`),
  KEY `idx_created` (`created_at`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消息通知表';

-- ============================
-- 2. 视频模块
-- ============================
DROP TABLE IF EXISTS `videos`;
CREATE TABLE `videos` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '上传用户ID',
  `title` VARCHAR(200) NOT NULL COMMENT '标题',
  `description` TEXT COMMENT '描述',
  `cover_url` VARCHAR(500) DEFAULT NULL COMMENT '封面图',
  `video_url` VARCHAR(500) NOT NULL COMMENT '原始视频URL',
  `transcoded_url` VARCHAR(500) DEFAULT NULL COMMENT '转码后URL',
  `duration` INT DEFAULT NULL COMMENT '时长(秒)',
  `file_size` BIGINT DEFAULT NULL COMMENT '文件大小(字节)',
  `width` INT DEFAULT NULL COMMENT '视频宽度',
  `height` INT DEFAULT NULL COMMENT '视频高度',
  `view_count` INT DEFAULT 0 COMMENT '浏览量',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `comment_count` INT DEFAULT 0 COMMENT '评论数',
  `collect_count` INT DEFAULT 0 COMMENT '收藏数',
  `transcode_status` TINYINT DEFAULT 0 COMMENT '0未转码,1转码中,2已完成,3失败',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常,2审核中,3已删除',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频表';

DROP TABLE IF EXISTS `video_tags`;
CREATE TABLE `video_tags` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `video_id` BIGINT UNSIGNED NOT NULL COMMENT '视频ID',
  `tag` VARCHAR(50) NOT NULL COMMENT '标签',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_video_id` (`video_id`),
  KEY `idx_tag` (`tag`),
  FOREIGN KEY (`video_id`) REFERENCES `videos`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='视频标签表';

DROP TABLE IF EXISTS `danmu`;
CREATE TABLE `danmu` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `video_id` BIGINT UNSIGNED NOT NULL COMMENT '视频ID',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `content` VARCHAR(200) NOT NULL COMMENT '弹幕内容',
  `time_point` DECIMAL(10,2) NOT NULL COMMENT '弹幕出现时间(秒)',
  `color` VARCHAR(20) DEFAULT '#FFFFFF' COMMENT '颜色',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_video_time` (`video_id`,`time_point`),
  FOREIGN KEY (`video_id`) REFERENCES `videos`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='弹幕表';

-- ============================
-- 3. 图像模块
-- ============================
DROP TABLE IF EXISTS `images`;
CREATE TABLE `images` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '上传用户ID',
  `title` VARCHAR(200) DEFAULT NULL COMMENT '标题',
  `description` TEXT COMMENT '描述',
  `image_url` VARCHAR(500) NOT NULL COMMENT '原图URL',
  `thumbnail_url` VARCHAR(500) DEFAULT NULL COMMENT '缩略图URL',
  `type` TINYINT DEFAULT 1 COMMENT '类型:1用户上传,2AI生成',
  `ai_prompt` TEXT COMMENT 'AI生成Prompt',
  `width` INT DEFAULT NULL COMMENT '宽度',
  `height` INT DEFAULT NULL COMMENT '高度',
  `file_size` BIGINT DEFAULT NULL COMMENT '文件大小(字节)',
  `view_count` INT DEFAULT 0 COMMENT '浏览量',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `comment_count` INT DEFAULT 0 COMMENT '评论数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_type` (`type`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图像表';

DROP TABLE IF EXISTS `image_tags`;
CREATE TABLE `image_tags` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `image_id` BIGINT UNSIGNED NOT NULL COMMENT '图像ID',
  `tag` VARCHAR(50) NOT NULL COMMENT '标签',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_image_id` (`image_id`),
  KEY `idx_tag` (`tag`),
  FOREIGN KEY (`image_id`) REFERENCES `images`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='图像标签表';

-- ============================
-- 4. 猫粮模块
-- ============================
DROP TABLE IF EXISTS `catfoods`;
CREATE TABLE `catfoods` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(200) NOT NULL COMMENT '猫粮名称',
  `brand` VARCHAR(100) NOT NULL COMMENT '品牌',
  `description` TEXT COMMENT '描述',
  `image_url` VARCHAR(500) DEFAULT NULL COMMENT '图片URL',
  `price` DECIMAL(10,2) DEFAULT NULL COMMENT '价格',
  `suitable_age` VARCHAR(50) DEFAULT NULL COMMENT '适用年龄',
  `suitable_breed` VARCHAR(200) DEFAULT NULL COMMENT '适用品种',
  `health_condition` TEXT COMMENT '适用健康状况',
  `ingredients` TEXT COMMENT '成分',
  `rating` DECIMAL(3,2) DEFAULT 0 COMMENT '评分(0-5)',
  `review_count` INT DEFAULT 0 COMMENT '评价数',
  `verified_order_count` INT DEFAULT 0 COMMENT '已验证订单数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_brand` (`brand`),
  KEY `idx_rating` (`rating`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='猫粮表';

DROP TABLE IF EXISTS `catfood_nutrients`;
CREATE TABLE `catfood_nutrients` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `catfood_id` BIGINT UNSIGNED NOT NULL COMMENT '猫粮ID',
  `protein` DECIMAL(5,2) DEFAULT NULL COMMENT '蛋白质%',
  `fat` DECIMAL(5,2) DEFAULT NULL COMMENT '脂肪%',
  `fiber` DECIMAL(5,2) DEFAULT NULL COMMENT '纤维%',
  `moisture` DECIMAL(5,2) DEFAULT NULL COMMENT '水分%',
  `ash` DECIMAL(5,2) DEFAULT NULL COMMENT '灰分%',
  `calcium` DECIMAL(5,2) DEFAULT NULL COMMENT '钙%',
  `phosphorus` DECIMAL(5,2) DEFAULT NULL COMMENT '磷%',
  `other_nutrients` JSON DEFAULT NULL COMMENT '其他营养成分',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`catfood_id`) REFERENCES `catfoods`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='猫粮营养成分表';

-- ============================
-- 剩余表（订单晒图、经验帖、社区互动、后台管理）
-- ============================
-- 省略，逻辑同上，字段、索引、外键、注释均保持一致
-- ============================
-- 5. 订单晒图模块
-- ============================
DROP TABLE IF EXISTS `order_images`;
CREATE TABLE `order_images` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `catfood_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '猫粮ID',
  `image_url` VARCHAR(500) NOT NULL COMMENT '图片URL',
  `image_hash` VARCHAR(64) UNIQUE COMMENT '图片哈希',
  `order_date` DATE DEFAULT NULL COMMENT '订单日期',
  `platform` VARCHAR(50) DEFAULT NULL COMMENT '电商平台',
  `verified` BOOLEAN DEFAULT TRUE COMMENT '是否已验证',
  `verification_time` TIMESTAMP DEFAULT NULL COMMENT '验证时间',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常,2审核中,3已拒绝',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_catfood_id` (`catfood_id`),
  KEY `idx_hash` (`image_hash`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`catfood_id`) REFERENCES `catfoods`(`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单截图表';

DROP TABLE IF EXISTS `order_verifications`;
CREATE TABLE `order_verifications` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_image_id` BIGINT UNSIGNED NOT NULL COMMENT '订单截图ID',
  `ocr_result` JSON DEFAULT NULL COMMENT 'OCR识别结果',
  `sensitive_info_detected` JSON DEFAULT NULL COMMENT '检测到的敏感信息',
  `verification_status` TINYINT DEFAULT 1 COMMENT '1通过,2失败,3人工审核',
  `verification_message` TEXT COMMENT '验证说明',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`order_image_id`) REFERENCES `order_images`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单验证表';

-- ============================
-- 6. 经验帖模块
-- ============================
DROP TABLE IF EXISTS `experience_posts`;
CREATE TABLE `experience_posts` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `title` VARCHAR(200) NOT NULL COMMENT '标题',
  `content` TEXT NOT NULL COMMENT '内容',
  `cover_image` VARCHAR(500) DEFAULT NULL COMMENT '封面图',
  `category` VARCHAR(50) DEFAULT NULL COMMENT '分类',
  `tags` JSON DEFAULT NULL COMMENT '标签数组',
  `view_count` INT DEFAULT 0 COMMENT '浏览数',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `comment_count` INT DEFAULT 0 COMMENT '评论数',
  `collect_count` INT DEFAULT 0 COMMENT '收藏数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常,2审核中,3已删除',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_category` (`category`),
  KEY `idx_created_at` (`created_at`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='经验帖表';

DROP TABLE IF EXISTS `experience_media`;
CREATE TABLE `experience_media` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `post_id` BIGINT UNSIGNED NOT NULL COMMENT '经验帖ID',
  `media_type` TINYINT NOT NULL COMMENT '1图片,2视频',
  `media_id` BIGINT DEFAULT NULL COMMENT '关联videos/images表',
  `media_url` VARCHAR(500) DEFAULT NULL COMMENT '媒体URL',
  `position` INT DEFAULT 0 COMMENT '位置',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_post_id` (`post_id`),
  FOREIGN KEY (`post_id`) REFERENCES `experience_posts`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='经验帖关联媒体表';

DROP TABLE IF EXISTS `experience_catfood`;
CREATE TABLE `experience_catfood` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `post_id` BIGINT UNSIGNED NOT NULL COMMENT '经验帖ID',
  `catfood_id` BIGINT UNSIGNED NOT NULL COMMENT '猫粮ID',
  `order_image_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '订单截图ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_post_id` (`post_id`),
  KEY `idx_catfood_id` (`catfood_id`),
  FOREIGN KEY (`post_id`) REFERENCES `experience_posts`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`catfood_id`) REFERENCES `catfoods`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`order_image_id`) REFERENCES `order_images`(`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='经验帖关联猫粮表';

-- ============================
-- 7. 社区互动模块
-- ============================
DROP TABLE IF EXISTS `likes`;
CREATE TABLE `likes` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `target_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖,4评论',
  `target_id` BIGINT NOT NULL COMMENT '目标ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_target` (`user_id`,`target_type`,`target_id`),
  KEY `idx_target` (`target_type`,`target_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='点赞表';

DROP TABLE IF EXISTS `comments`;
CREATE TABLE `comments` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `target_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖',
  `target_id` BIGINT NOT NULL COMMENT '目标ID',
  `parent_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '父评论ID',
  `content` TEXT NOT NULL COMMENT '内容',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `reply_count` INT DEFAULT 0 COMMENT '回复数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1正常,2已删除',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_target` (`target_type`,`target_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_parent_id` (`parent_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`parent_id`) REFERENCES `comments`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='评论表';

DROP TABLE IF EXISTS `collections`;
CREATE TABLE `collections` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `target_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖',
  `target_id` BIGINT NOT NULL COMMENT '目标ID',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_target` (`user_id`,`target_type`,`target_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_target` (`target_type`,`target_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='收藏表';

DROP TABLE IF EXISTS `challenges`;
CREATE TABLE `challenges` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(200) NOT NULL COMMENT '活动标题',
  `description` TEXT COMMENT '描述',
  `cover_image` VARCHAR(500) DEFAULT NULL COMMENT '封面图',
  `challenge_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖',
  `start_time` TIMESTAMP DEFAULT NULL COMMENT '开始时间',
  `end_time` TIMESTAMP DEFAULT NULL COMMENT '结束时间',
  `participant_count` INT DEFAULT 0 COMMENT '参与人数',
  `work_count` INT DEFAULT 0 COMMENT '作品数',
  `status` TINYINT DEFAULT 1 COMMENT '状态:1进行中,2已结束',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status_time` (`status`,`start_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='挑战活动表';

DROP TABLE IF EXISTS `challenge_participants`;
CREATE TABLE `challenge_participants` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `challenge_id` BIGINT UNSIGNED NOT NULL COMMENT '活动ID',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `work_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖',
  `work_id` BIGINT NOT NULL COMMENT '作品ID',
  `rank` INT DEFAULT NULL COMMENT '排名',
  `score` DECIMAL(10,2) DEFAULT NULL COMMENT '得分',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_challenge_id` (`challenge_id`),
  KEY `idx_user_id` (`user_id`),
  FOREIGN KEY (`challenge_id`) REFERENCES `challenges`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='挑战参与记录表';

-- ============================
-- 8. 后台管理模块
-- ============================
DROP TABLE IF EXISTS `admin_users`;
CREATE TABLE `admin_users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(50) NOT NULL COMMENT '用户名',
  `password_hash` VARCHAR(255) NOT NULL COMMENT '密码哈希',
  `role` TINYINT DEFAULT 1 COMMENT '1普通管理员,2超级管理员',
  `status` TINYINT DEFAULT 1 COMMENT '状态',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员表';

DROP TABLE IF EXISTS `audit_logs`;
CREATE TABLE `audit_logs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `admin_id` BIGINT UNSIGNED NOT NULL COMMENT '管理员ID',
  `action_type` TINYINT NOT NULL COMMENT '1审核通过,2审核拒绝,3删除内容,4封禁用户',
  `target_type` TINYINT NOT NULL COMMENT '1视频,2图像,3经验帖,4用户',
  `target_id` BIGINT NOT NULL COMMENT '目标ID',
  `reason` TEXT COMMENT '原因',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_admin_id` (`admin_id`),
  KEY `idx_target` (`target_type`,`target_id`),
  FOREIGN KEY (`admin_id`) REFERENCES `admin_users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审核日志表';

SET FOREIGN_KEY_CHECKS = 1;


