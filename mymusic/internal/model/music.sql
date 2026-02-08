-- 音乐表
CREATE TABLE `music` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '音乐ID',
    `title` VARCHAR(200) NOT NULL COMMENT '音乐标题',
    `artist` VARCHAR(100) NOT NULL COMMENT '艺术家',
    `album` VARCHAR(100) DEFAULT '' COMMENT '专辑',
    `file_path` VARCHAR(500) NOT NULL COMMENT '音乐文件路径',
    `cover_path` VARCHAR(500) DEFAULT '' COMMENT '封面图片路径',
    `lyrics` TEXT COMMENT '歌词',
    `duration` INT DEFAULT 0 COMMENT '时长（秒）',
    `play_count` INT DEFAULT 0 COMMENT '播放次数',
    `like_count` INT DEFAULT 0 COMMENT '点赞数',
    `favorite_count` INT DEFAULT 0 COMMENT '收藏数',
    `upload_user_id` BIGINT UNSIGNED NOT NULL COMMENT '上传用户ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_upload_user_id` (`upload_user_id`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='音乐表';

-- 音乐点赞表
CREATE TABLE `music_like` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `music_id` BIGINT UNSIGNED NOT NULL COMMENT '音乐ID',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_music_user` (`music_id`, `user_id`),
    INDEX `idx_music_id` (`music_id`),
    INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='音乐点赞表';

-- 音乐收藏表
CREATE TABLE `music_favorite` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `music_id` BIGINT UNSIGNED NOT NULL COMMENT '音乐ID',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_music_user` (`music_id`, `user_id`),
    INDEX `idx_music_id` (`music_id`),
    INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='音乐收藏表';

-- 评论表
CREATE TABLE `comment` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '评论ID',
    `music_id` BIGINT UNSIGNED NOT NULL COMMENT '音乐ID',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    `content` TEXT NOT NULL COMMENT '评论内容',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_music_id` (`music_id`),
    INDEX `idx_user_id` (`user_id`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='评论表';
