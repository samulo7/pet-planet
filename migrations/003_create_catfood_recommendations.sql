DROP TABLE IF EXISTS `catfood_recommendations`;
CREATE TABLE `catfood_recommendations` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '推荐记录ID',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `cat_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '猫咪ID',
  `catfood_id` BIGINT UNSIGNED NOT NULL COMMENT '猫粮ID',
  `reason` TEXT COMMENT '推荐理由',
  `score` DECIMAL(5,2) DEFAULT NULL COMMENT '推荐评分/权重',
  `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_catfood_id` (`catfood_id`),
  FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`catfood_id`) REFERENCES `catfoods`(`id`) ON DELETE CASCADE,
  FOREIGN KEY (`cat_id`) REFERENCES `user_cats`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='猫粮推荐表';
