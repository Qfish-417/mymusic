CREATE TABLE `admin` (
                         `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT 'AdminID',
                         `user` VARCHAR(50) NOT NULL UNIQUE COMMENT 'Admin',
                         `password` VARCHAR(255) NOT NULL COMMENT 'Password',
                         `role` VARCHAR(20) NOT NULL DEFAULT 'admin' COMMENT 'role',
                         `avatar_url` VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'avatar url',
                         `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT 'time',
                         PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='admin_table';
