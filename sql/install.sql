-- ============================================================
-- Online Kefu 客服系统 — 数据库初始化脚本
-- 引擎: InnoDB | 字符集: utf8mb4 | 排序: utf8mb4_unicode_ci
-- 时间字段统一使用 int (Unix 秒)，禁止 datetime/timestamp
-- ============================================================

CREATE DATABASE IF NOT EXISTS `online_kefu` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `online_kefu`;

-- ============================================================
-- 1. 后台管理系统 — 管理员与权限（独立于客服工作台）
-- ============================================================

-- 后台管理员表
CREATE TABLE IF NOT EXISTS `kf_admin` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '管理员ID',
    `account` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '管理员账户',
    `password_hash` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '密码哈希',
    `name` VARCHAR(30) NOT NULL DEFAULT '' COMMENT '真实姓名',
    `avatar` VARCHAR(500) NOT NULL DEFAULT '' COMMENT '头像',
    `phone` VARCHAR(15) NOT NULL DEFAULT '' COMMENT '手机号',
    `email` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '邮箱',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联坐席staff_id，0=未开启坐席',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `token_version` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT 'Token版本号，强制下线时+1',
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
    `hidden` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '是否隐藏：0=显示，1=隐藏',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：0=禁用，1=启用',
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















-- ============================================================
-- 2. 客服工作台 — 访客与坐席
-- ============================================================

-- 访客表（无需账号，仅昵称即可发起咨询）
CREATE TABLE IF NOT EXISTS `kf_visitor` (
    `visitor_id` BIGINT UNSIGNED NOT NULL COMMENT '访客唯一标识（雪花算法）',
    `nickname` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '昵称',
    `avatar` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '头像 URL',
    `last_ip` VARCHAR(45) NOT NULL DEFAULT '' COMMENT '最近访问 IP',
    `last_user_agent` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '最近 User-Agent',
    `last_visit_time` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后访问时间',
    `total_session_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '历史总会话数',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`visitor_id`),
    INDEX `idx_last_visit_time` (`last_visit_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='访客表';

-- 客服坐席表（合并 kf_agent_status，含状态与接待上限）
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

-- ============================================================
-- 3. 会话与消息
-- ============================================================

-- 会话表（id 使用雪花算法）
CREATE TABLE IF NOT EXISTS `kf_session` (
    `id` BIGINT UNSIGNED NOT NULL COMMENT '会话 ID（雪花算法）',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=排队中，1=进行中，2=已结束，3=已转接',
    `channel` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '渠道：0=H5 网页，1=PC 网站',
    `source` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '来源：0=访客主动，1=坐席外呼，2=转接',
    `queue_position` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排队位置',
    `visitor_info` JSON COMMENT '访客信息（渠道、IP、地区、浏览器等）',
    `closed_by` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '结束方：1=访客，2=坐席',
    `close_reason` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '结束原因',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_visitor_id` (`visitor_id`),
    INDEX `idx_staff_id` (`staff_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='会话表';

-- 消息表（msg_id 使用雪花算法）
CREATE TABLE IF NOT EXISTS `kf_message` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `msg_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '消息 ID（雪花算法，全局唯一）',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '消息类型：1=文本，2=图片，3=语音，4=视频，5=文件，6=富文本',
    `from_type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '发送者类型：1=客户，2=坐席',
    `from_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '发送者 ID',
    `content` JSON NOT NULL COMMENT '消息内容（JSON，结构取决于 type）',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=发送中，2=已发送，3=发送失败，4=已撤回',
    `ref_msg_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '引用的消息 msg_id（引用回复）',
    `send_time` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '发送时间',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_msg_id` (`msg_id`),
    INDEX `idx_session_id` (`session_id`),
    INDEX `idx_session_send` (`session_id`, `send_time`),
    INDEX `idx_from_type` (`from_type`, `from_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='消息表';

-- ============================================================
-- 4. 排队
-- ============================================================

-- 排队记录表
CREATE TABLE IF NOT EXISTS `kf_queue` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `priority` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '优先级（数值越大越优先）',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=等待中，1=分配中，2=已分配，3=已放弃',
    `enqueue_time` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '入队时间',
    `dequeue_time` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '出队时间',
    `wait_duration` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '等待时长（秒）',
    `abandon_reason` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '放弃原因',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_session_id` (`session_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_enqueue_time` (`enqueue_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='排队记录表';

-- ============================================================
-- 5. 快捷回复
-- ============================================================

-- 快捷回复分类表
CREATE TABLE IF NOT EXISTS `kf_quick_reply_category` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '分类名称',
    `parent_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '父分类 ID',
    `type` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=个人，2=团队',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属坐席 ID（个人类型时有效）',
    `sort` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_type_staff` (`type`, `staff_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='快捷回复分类表';

-- 快捷回复表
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

-- ============================================================
-- 6. 标签
-- ============================================================

-- 标签表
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

-- 会话-标签关联表
CREATE TABLE IF NOT EXISTS `kf_session_tag` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `tag_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '标签 ID',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    INDEX `idx_session_id` (`session_id`),
    INDEX `idx_tag_id` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='会话-标签关联表';

-- 访客-标签关联表
CREATE TABLE IF NOT EXISTS `kf_visitor_tag` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `tag_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '标签 ID',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    INDEX `idx_visitor_id` (`visitor_id`),
    INDEX `idx_tag_id` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='访客-标签关联表';

-- 客户备注表
CREATE TABLE IF NOT EXISTS `kf_visitor_note` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `content` TEXT NOT NULL COMMENT '备注内容',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_visitor_id` (`visitor_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='访客备注表';

-- ============================================================
-- 7. 文件上传
-- ============================================================

-- 上传文件表
CREATE TABLE IF NOT EXISTS `kf_upload_file` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `file_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '文件唯一标识',
    `url` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '文件访问 URL',
    `size` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '文件大小（字节）',
    `mime_type` VARCHAR(64) NOT NULL DEFAULT '' COMMENT 'MIME 类型',
    `file_name` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '原始文件名',
    `width` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '图片/视频宽度（像素）',
    `height` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '图片/视频高度（像素）',
    `duration` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '音/视频时长（秒）',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '上传者（坐席 ID）',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_file_id` (`file_id`),
    INDEX `idx_staff_id` (`staff_id`),
    INDEX `idx_session_id` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='上传文件表';

-- ============================================================
-- 8. 满意度评价
-- ============================================================

-- 满意度评价表
CREATE TABLE IF NOT EXISTS `kf_evaluation` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `rating` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '评分：1-5 星',
    `tags` JSON COMMENT '评价标签（如"服务专业"、"态度友好"等）',
    `comment` TEXT NOT NULL COMMENT '文字评价',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=已提交，2=已回复',
    `reply_content` TEXT NOT NULL COMMENT '回复内容',
    `reply_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '回复时间',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    INDEX `idx_session_id` (`session_id`),
    INDEX `idx_staff_id` (`staff_id`),
    INDEX `idx_rating` (`rating`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='满意度评价表';

-- ============================================================
-- 9. 工单系统
-- ============================================================

-- 工单表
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

-- 工单操作日志表
CREATE TABLE IF NOT EXISTS `kf_work_order_log` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `work_order_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '工单 ID',
    `action` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作类型：0=创建，1=指派，2=转交，3=完成，4=关闭',
    `operator_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作人 ID',
    `content` TEXT NOT NULL COMMENT '操作内容',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    INDEX `idx_work_order_id` (`work_order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='工单操作日志表';

-- ============================================================
-- 10. 系统管理
-- ============================================================

-- 公告表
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

-- 公告已读记录表
CREATE TABLE IF NOT EXISTS `kf_announcement_read` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `announcement_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '公告 ID',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `read_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '阅读时间',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_announcement_staff` (`announcement_id`, `staff_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='公告已读记录表';

-- ============================================================
-- 11. 系统配置
-- ============================================================

-- 系统配置表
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

-- 外呼记录表
CREATE TABLE IF NOT EXISTS `kf_outbound_call` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `visitor_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `session_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID（接受后创建）',
    `status` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=等待接受，1=已接受，2=已拒绝，3=已过期',
    `created_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`),
    INDEX `idx_staff_id` (`staff_id`),
    INDEX `idx_visitor_id` (`visitor_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='外呼记录表';

-- ============================================================
-- 12. 增量升级（安全，可重复执行）
-- ============================================================

DROP PROCEDURE IF EXISTS AddColumnIfNotExists;
DELIMITER //
CREATE PROCEDURE AddColumnIfNotExists(IN tblName VARCHAR(64), IN colName VARCHAR(64), IN alterStmt TEXT)
BEGIN
    DECLARE cnt INT DEFAULT 0;
    SELECT COUNT(*) INTO cnt FROM INFORMATION_SCHEMA.COLUMNS
        WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = tblName AND COLUMN_NAME = colName;
    IF cnt = 0 THEN
        SET @sql = alterStmt;
        PREPARE s FROM @sql;
        EXECUTE s;
        DEALLOCATE PREPARE s;
    END IF;
END //
DELIMITER ;

-- kf_admin_permission 新增菜单字段
CALL AddColumnIfNotExists('kf_admin_permission', 'type', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `type` TINYINT UNSIGNED NOT NULL DEFAULT 2 COMMENT ''类型：1=目录，2=菜单，3=按钮'' AFTER `sort`');
CALL AddColumnIfNotExists('kf_admin_permission', 'path', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `path` VARCHAR(200) NOT NULL DEFAULT '''' COMMENT ''路由路径'' AFTER `type`');
CALL AddColumnIfNotExists('kf_admin_permission', 'component', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `component` VARCHAR(200) NOT NULL DEFAULT '''' COMMENT ''组件路径'' AFTER `path`');
CALL AddColumnIfNotExists('kf_admin_permission', 'icon', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `icon` VARCHAR(64) NOT NULL DEFAULT '''' COMMENT ''图标'' AFTER `component`');
CALL AddColumnIfNotExists('kf_admin_permission', 'hidden', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `hidden` TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''0=显示 1=隐藏'' AFTER `icon`');
CALL AddColumnIfNotExists('kf_admin_permission', 'status', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `status` TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT ''0=禁用 1=启用'' AFTER `hidden`');
CALL AddColumnIfNotExists('kf_admin_permission', 'updated_at', 'ALTER TABLE `kf_admin_permission` ADD COLUMN `updated_at` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''更新时间'' AFTER `status`');

-- kf_admin 新增 staff_id 关联坐席
CALL AddColumnIfNotExists('kf_admin', 'staff_id', 'ALTER TABLE `kf_admin` ADD COLUMN `staff_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''关联坐席 staff_id，0=未开启坐席'' AFTER `phone`');

-- kf_admin 新增 token_version 用于强制下线
CALL AddColumnIfNotExists('kf_admin', 'token_version', 'ALTER TABLE `kf_admin` ADD COLUMN `token_version` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''Token版本号，强制下线时+1'' AFTER `status`');

DROP PROCEDURE IF EXISTS AddColumnIfNotExists;

-- ============================================================
-- 13. 初始数据
-- ============================================================

-- ---------------------------- 后台管理系统 ----------------------------

-- 后台预设角色
INSERT IGNORE INTO `kf_admin_role` (`name`, `code`, `description`, `status`, `created_at`, `updated_at`) VALUES
('超级管理员', 'super_admin', '后台最高权限，管理系统配置、客服启停、管理员与角色、坐席管理、公告与内容、工单', 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 后台预设权限（层级菜单树：目录→菜单→按钮）
INSERT IGNORE INTO `kf_admin_permission` (`id`, `name`, `code`, `description`, `parent_id`, `sort`, `type`, `path`, `component`, `icon`, `hidden`, `status`, `created_at`, `updated_at`) VALUES
-- 一级目录
(1,  '仪表盘',   'dashboard',  '仪表盘',     0, 1, 1, '/dashboard',     '',                    'DataBoard',    0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(2,  '系统管理', 'system',     '系统管理目录', 0, 2, 1, '/system',        '',                    'Setting',      0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 仪表盘菜单
(10, '工作台',   'dashboard:view', '查看仪表盘', 1, 1, 2, '/dashboard', 'dashboard/index',     '',             0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 系统管理子菜单
(20, '菜单管理', 'system:menu',     '菜单与权限管理', 2, 1, 2, '/system/menu',  'system/menu/index',  'Menu',     0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(21, '角色管理', 'system:role',     '角色管理',       2, 2, 2, '/system/role',  'system/role/index',  'UserFilled',0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(22, '管理员管理','system:admin',   '管理员管理',     2, 3, 2, '/system/admin', 'system/admin/index', 'Avatar',   0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(23, '操作日志', 'system:log',      '操作日志查看',   2, 4, 2, '/system/log',   'system/log/index',   'Document',  0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 菜单管理-按钮
(200, '创建菜单', 'system:menu:create', '创建菜单', 20, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(201, '编辑菜单', 'system:menu:update', '编辑菜单', 20, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(202, '删除菜单', 'system:menu:delete', '删除菜单', 20, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 角色管理-按钮
(210, '创建角色', 'system:role:create', '创建角色', 21, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(211, '编辑角色', 'system:role:update', '编辑角色', 21, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(212, '删除角色', 'system:role:delete', '删除角色', 21, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(213, '分配权限', 'system:role:assign', '角色分配权限', 21, 4, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 管理员管理-按钮
(220, '创建管理员', 'system:admin:create', '创建管理员', 22, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(221, '编辑管理员', 'system:admin:update', '编辑管理员', 22, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(222, '删除管理员', 'system:admin:delete', '删除管理员', 22, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(223, '状态切换',   'system:admin:status', '启用/禁用管理员', 22, 4, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(224, '分配角色',   'system:admin:assign-role', '给管理员分配角色', 22, 5, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(225, '开启坐席',   'system:admin:enable-agent', '开启坐席功能', 22, 6, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 系统管理 - 客服配置
(24, '客服配置', 'system:config',        '客服系统参数配置', 2, 5, 2, '/system/config', 'system/config/index', 'Operation',   0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(240,'编辑配置', 'system:config:update', '修改客服系统配置', 24, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(241,'客服启停', 'system:config:toggle', '开启/关闭客服系统', 24, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 一级目录 - 坐席管理
(3,  '坐席管理', 'agent',          '坐席管理目录', 0, 3, 1, '/agent',         '',                       'User',       0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 坐席管理子菜单
(30, '坐席列表', 'agent:list',     '坐席账号管理', 3, 1, 2, '/agent/list',    'agent/list/index',       '',           0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(300,'创建坐席', 'agent:create',   '创建坐席账号', 30, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(301,'编辑坐席', 'agent:update',   '编辑坐席信息', 30, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(302,'删除坐席', 'agent:delete',   '删除坐席账号', 30, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(303,'状态切换', 'agent:status',   '启用/禁用坐席', 30, 4, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 一级目录 - 内容管理
(4,  '内容管理', 'content',         '内容管理目录', 0, 4, 1, '/content',        '',                       'Collection', 0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 内容管理子菜单
(31, '公告管理', 'content:announce',              '系统公告管理', 4, 1, 2, '/content/announce',    'content/announce/index',    'Bell',        0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(310,'创建公告', 'content:announce:create',       '创建公告',    31, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(311,'编辑公告', 'content:announce:update',       '编辑公告',    31, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(312,'删除公告', 'content:announce:delete',       '删除公告',    31, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(313,'发布下架', 'content:announce:publish',      '发布/下架公告',31, 4, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(32, '标签管理', 'content:tag',                    '标签库管理',  4, 2, 2, '/content/tag',         'content/tag/index',         'PriceTag',    0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(320,'创建标签', 'content:tag:create',             '创建标签',    32, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(321,'编辑标签', 'content:tag:update',             '编辑标签',    32, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(322,'删除标签', 'content:tag:delete',             '删除标签',    32, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(33, '快捷回复', 'content:quick-reply',             '团队快捷回复管理', 4, 3, 2, '/content/quick-reply', 'content/quick-reply/index', 'ChatLineSquare', 0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(330,'创建话术', 'content:quick-reply:create',      '创建话术',    33, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(331,'编辑话术', 'content:quick-reply:update',      '编辑话术',    33, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(332,'删除话术', 'content:quick-reply:delete',      '删除话术',    33, 3, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 一级目录 - 工单管理
(5,  '工单管理', 'work-order',       '工单管理目录', 0, 5, 1, '/work-order',      '',                       'Tickets',     0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
-- 工单管理子菜单
(40, '工单列表', 'work-order:list',   '工单列表',    5, 1, 2, '/work-order/list',  'work-order/list/index',   '',             0, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(400,'分配工单', 'work-order:assign', '分配/改派工单', 40, 1, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
(401,'关闭工单', 'work-order:close',  '关闭工单',     40, 2, 3, '', '', '', 1, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 后台超级管理员角色-权限关联
INSERT IGNORE INTO `kf_admin_role_permission` (`role_id`, `permission_id`, `created_at`)
SELECT 1, id, UNIX_TIMESTAMP() FROM `kf_admin_permission`;

-- 默认超级管理员账号（密码：admin123，部署后请立即修改）
INSERT IGNORE INTO `kf_admin` (`account`, `password_hash`, `name`, `status`, `created_at`, `updated_at`) VALUES
('admin', '$2a$10$mAo.nf2QKpb3aDCYKB9uBubRn4DiCvip.VLd21OYlyphaSCTjFj7.', '超级管理员', 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 关联默认管理员到超级管理员角色
INSERT IGNORE INTO `kf_admin_user_role` (`admin_id`, `role_id`, `created_at`) VALUES
(1, 1, UNIX_TIMESTAMP());

-- ---------------------------- 客服工作台 ----------------------------

-- 工作台默认坐席（开发调试用）
INSERT IGNORE INTO `kf_staff` (`staff_name`, `staff_no`, `status`, `max_serve`, `is_check`, `created_at`, `updated_at`) VALUES
('客服001', 'KF001', 0, 5, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('主管001', 'KF002', 0, 10, 1, UNIX_TIMESTAMP(), UNIX_TIMESTAMP());

-- 默认系统配置
INSERT IGNORE INTO `kf_system_config` (`key`, `value`, `description`, `created_at`, `updated_at`) VALUES
('kefu_system_enabled', '0', '客服系统开关：0=关闭，1=开启（由后台管理员控制）', UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('agent_away_timeout', '1800', '小休超时自动离线（秒）', UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('session_no_answer_timeout', '30', '分配会话后坐席未接起超时（秒）', UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('queue_abandon_timeout', '300', '排队超时放弃（秒）', UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('work_order_auto_close_days', '7', '工单完成后自动关闭天数', UNIX_TIMESTAMP(), UNIX_TIMESTAMP()),
('message_withdraw_seconds', '120', '消息撤回时限（秒）', UNIX_TIMESTAMP(), UNIX_TIMESTAMP());
