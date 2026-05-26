-- Admin Service — 后台管理系统数据表
-- 字符集: utf8mb4 | 排序: utf8mb4_unicode_ci | 引擎: InnoDB

CREATE TABLE IF NOT EXISTS `kf_admin` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '管理员ID',
    `account` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '管理员账户',
    `password_hash` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '密码哈希',
    `name` VARCHAR(30) NOT NULL DEFAULT '' COMMENT '真实姓名',
    `avatar` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '头像',
    `phone` VARCHAR(15) NOT NULL DEFAULT '' COMMENT '手机号',
    `email` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '邮箱',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联坐席staff_id',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `token_version` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'Token版本号',
    `is_delete` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '软删除：0=正常，1=已删除',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_account` (`account`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='后台管理员表';

CREATE TABLE IF NOT EXISTS `kf_admin_user_role` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `admin_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '管理员ID',
    `role_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色ID',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_admin_role` (`admin_id`, `role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员与角色关联表';

CREATE TABLE IF NOT EXISTS `kf_admin_role` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色ID',
    `name` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '角色名称',
    `code` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '角色编码',
    `description` TEXT NOT NULL COMMENT '备注',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='后台角色表';

CREATE TABLE IF NOT EXISTS `kf_admin_role_permission` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `role_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色ID',
    `permission_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '权限ID',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_role_permission` (`role_id`, `permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色与权限关联表';

CREATE TABLE IF NOT EXISTS `kf_admin_permission` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '权限ID',
    `name` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '权限名称',
    `code` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '权限编码',
    `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '权限描述',
    `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父级ID',
    `sort` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 2 COMMENT '类型：1=目录，2=菜单，3=按钮',
    `path` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '路由路径',
    `component` VARCHAR(200) NOT NULL DEFAULT '' COMMENT '组件路径',
    `icon` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '图标',
    `hidden` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '是否隐藏',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_parent_id` (`parent_id`),
    UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='后台权限表';

CREATE TABLE IF NOT EXISTS `kf_admin_log` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID',
    `admin_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '管理员ID',
    `created_ip` VARCHAR(45) NOT NULL DEFAULT '' COMMENT '操作IP',
    `browser_type` VARCHAR(256) NOT NULL DEFAULT '' COMMENT '浏览器类型',
    `log_status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=成功，0=失败',
    `description` VARCHAR(256) NOT NULL DEFAULT '' COMMENT '描述',
    `log_action` VARCHAR(100) NOT NULL DEFAULT '' COMMENT '请求方法',
    `log_method` VARCHAR(20) NOT NULL DEFAULT '' COMMENT '请求类型',
    `request_data` TEXT NOT NULL COMMENT '请求参数',
    `request_url` VARCHAR(256) NOT NULL DEFAULT '' COMMENT '请求URL',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_admin_id` (`admin_id`),
    KEY `idx_log_status` (`log_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员操作日志表';

CREATE TABLE IF NOT EXISTS `kf_staff` (
    `staff_id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '坐席 ID',
    `staff_name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '显示名称',
    `staff_no` VARCHAR(30) NOT NULL DEFAULT '' COMMENT '工号',
    `avatar` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
    `phone` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=离线，1=在线，2=忙碌，3=小休',
    `max_serve` INT UNSIGNED NOT NULL DEFAULT 5 COMMENT '最大同时接待数',
    `current_serve` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '当前接待数',
    `last_heartbeat` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后心跳时间',
    `last_login_ip` VARCHAR(46) NOT NULL DEFAULT '' COMMENT '最后登录 IP',
    `last_login_time` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后登录时间',
    `is_check` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '启用状态：0=禁用，1=启用',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`staff_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_is_check` (`is_check`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='客服坐席表';

CREATE TABLE IF NOT EXISTS `kf_system_config` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `key` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '配置键',
    `value` TEXT NOT NULL COMMENT '配置值',
    `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '配置说明',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_key` (`key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统配置表';

CREATE TABLE IF NOT EXISTS `kf_announcement` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `title` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '公告标题',
    `content` TEXT NOT NULL COMMENT '公告内容',
    `priority` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '优先级：0=普通，1=重要',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=草稿，1=已发布，2=已下架',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `publish_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '发布时间',
    `expire_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '过期时间',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_status_publish` (`status`, `publish_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='公告表';

CREATE TABLE IF NOT EXISTS `kf_tag` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name` VARCHAR(32) NOT NULL DEFAULT '' COMMENT '标签名称',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=客户标签，2=会话标签',
    `color` VARCHAR(16) NOT NULL DEFAULT '#1890ff' COMMENT '标签颜色',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：0=禁用，1=启用',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    INDEX `idx_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='标签表';

CREATE TABLE IF NOT EXISTS `kf_quick_reply_category` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '分类名称',
    `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父分类 ID',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=个人，2=团队',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属坐席 ID',
    `sort` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_type_staff` (`type`, `staff_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='快捷回复分类表';

CREATE TABLE IF NOT EXISTS `kf_quick_reply` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `category_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '分类 ID',
    `title` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '话术标题',
    `content` TEXT NOT NULL COMMENT '话术内容',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=文本，2=图片，3=富文本',
    `sort` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属坐席 ID',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_category_id` (`category_id`),
    INDEX `idx_staff_id` (`staff_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='快捷回复表';

CREATE TABLE IF NOT EXISTS `kf_work_order` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '工单编号',
    `title` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '工单标题',
    `description` TEXT NOT NULL COMMENT '工单描述',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建坐席 ID',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=待处理，1=处理中，2=已完成，3=已关闭',
    `priority` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '紧急程度：0=低，1=中，2=高',
    `assignee_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '处理人 ID',
    `department` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '处理部门',
    `closed_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关闭时间',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_order_no` (`order_no`),
    INDEX `idx_session_id` (`session_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_assignee_id` (`assignee_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单表';
