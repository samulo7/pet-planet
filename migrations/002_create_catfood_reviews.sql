DROP TABLE IF EXISTS `catfood_reviews`;
CREATE TABLE `catfood_reviews` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '评论ID',
  `catfood_id` BIGINT UNSIGNED NOT NULL COMMENT '猫粮ID',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `rating` TINYINT NOT NULL COMMENT '评分(1-5)',
  `content` TEXT COMMENT '评论内容',
  `has_verified_order` BOOLEAN DEFAULT FALSE COMMENT '是否已验证订单',
  `like_count` INT DEFAULT 0 COMMENT '点赞数',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_catfood_id` (`catfood_id`),
  KEY `idx_user_id` (`user_id`),
  FOREIGN KEY (`catfood_id`) REFERENCES `catfoods`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='猫粮评论表';
