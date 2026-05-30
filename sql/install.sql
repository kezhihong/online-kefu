/*
 Navicat Premium Data Transfer

 Source Server         : 本地
 Source Server Type    : MySQL
 Source Server Version : 80012
 Source Host           : localhost:3306
 Source Schema         : online_kefu2

 Target Server Type    : MySQL
 Target Server Version : 80012
 File Encoding         : 65001

 Date: 02/06/2026 18:46:02
*/

SET NAMES utf8mb4;
SET
FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for kf_admin
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin`;
CREATE TABLE `kf_admin`
(
    `id`            bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '管理员ID',
    `account`       varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '管理员账户',
    `password_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '密码哈希',
    `name`          varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '真实姓名',
    `avatar`        varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '头像',
    `phone`         varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '手机号',
    `email`         varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '邮箱',
    `staff_id`      bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联坐席staff_id，0=未开启坐席',
    `status`        tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `token_version` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT 'Token版本号，强制下线时+1',
    `is_delete`     tinyint(1) UNSIGNED NOT NULL DEFAULT 0 COMMENT '删除',
    `created_at`    int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`    int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_account`(`account`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台管理员表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin
-- ----------------------------
INSERT INTO `kf_admin`
VALUES (1, 'admin', '$2a$10$AX68ct2/yV2X37BOAMJTU.vYBhkAqlXaCg/V78tx.Nu/56C0veHb6', 'supadmin', '', '18144146099', '',
        5, 1, 1, 0, 1779707651, 1779707651);

-- ----------------------------
-- Table structure for kf_admin_log
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin_log`;
CREATE TABLE `kf_admin_log`
(
    `id`           bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '日志ID',
    `admin_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '管理员ID',
    `created_ip`   varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '操作IP',
    `browser_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '浏览器类型',
    `log_status`   tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=成功，0=失败',
    `description`  varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '描述',
    `log_action`   varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '请求方法',
    `log_method`   varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '请求类型',
    `request_data` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '请求参数',
    `request_url`  varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '请求URL',
    `created_at`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX          `idx_admin_id`(`admin_id`) USING BTREE,
    INDEX          `idx_log_status`(`log_status`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 32 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '管理员操作日志表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin_log
-- ----------------------------
INSERT INTO `kf_admin_log`
VALUES (10, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (11, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (13, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (14, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (15, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (16, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (17, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (18, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (19, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (20, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (21, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (22, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (23, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (24, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (25, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (26, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (27, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (28, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (29, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (30, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);
INSERT INTO `kf_admin_log`
VALUES (31, 1, '', '', 1, '登录成功', 'POST /api/v1/admin/login', 'POST',
        '{\"account\":\"admin\",\"password\":\"***\"}', '/api/v1/admin/login', 0, 0);

-- ----------------------------
-- Table structure for kf_admin_permission
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin_permission`;
CREATE TABLE `kf_admin_permission`
(
    `id`          bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '权限ID',
    `name`        varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '权限名称',
    `code`        varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '权限编码',
    `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '权限描述',
    `parent_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '父级ID',
    `sort`        int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `type`        tinyint(3) UNSIGNED NOT NULL DEFAULT 2 COMMENT '类型：1=目录，2=菜单，3=按钮',
    `path`        varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '路由路径',
    `component`   varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '组件路径',
    `icon`        varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '图标',
    `hidden`      tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '是否隐藏：0=显示，1=隐藏',
    `status`      tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：0=禁用，1=启用',
    `created_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_code`(`code`) USING BTREE,
    INDEX         `idx_parent_id`(`parent_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 406 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台权限表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin_permission
-- ----------------------------
INSERT INTO `kf_admin_permission`
VALUES (1, '仪表盘', 'dashboard', '仪表盘', 0, 1, 1, '/dashboard', '', 'DataBoard', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (2, '系统管理', 'system', '系统管理目录', 0, 2, 1, '/system', '', 'Setting', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (3, '坐席管理', 'agent', '坐席管理目录', 0, 3, 1, '/agent', '', 'User', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (4, '内容管理', 'content', '内容管理目录', 0, 4, 1, '/content', '', 'Collection', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (5, '工单管理', 'work-order', '工单管理目录', 0, 5, 1, '/work-order', '', 'Tickets', 0, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (10, '工作台', 'dashboard:view', '查看仪表盘', 1, 1, 2, '/dashboard', 'dashboard/index', '', 0, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (20, '菜单管理', 'system:menu', '菜单与权限管理', 2, 1, 2, '/system/menu', 'system/menu/index', 'Menu', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (21, '角色管理', 'system:role', '角色管理', 2, 2, 2, '/system/role', 'system/role/index', 'UserFilled', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (22, '管理员管理', 'system:admin', '管理员管理', 2, 3, 2, '/system/admin', 'system/admin/index', 'Avatar', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (23, '操作日志', 'system:log', '操作日志查看', 2, 4, 2, '/system/log', 'system/log/index', 'Document', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (24, '客服配置', 'system:config', '客服系统参数配置', 2, 5, 2, '/system/config', 'system/config/index',
        'Operation', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (30, '坐席列表', 'agent:list', '坐席账号管理', 3, 1, 2, '/agent/list', 'agent/list/index', '', 0, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (31, '公告管理', 'content:announce', '系统公告管理', 4, 1, 2, '/content/announce', 'content/announce/index',
        'Bell', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (32, '标签管理', 'content:tag', '标签库管理', 4, 2, 2, '/content/tag', 'content/tag/index', 'PriceTag', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (33, '快捷回复', 'content:quick-reply', '团队快捷回复管理', 4, 3, 2, '/content/quick-reply',
        'content/quick-reply/index', 'ChatLineSquare', 0, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (40, '工单列表', 'work-order:list', '工单列表', 5, 1, 2, '/work-order/list', 'work-order/list/index', '', 0, 1,
        1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (200, '创建菜单', 'system:menu:create', '创建菜单', 20, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (201, '编辑菜单', 'system:menu:update', '编辑菜单', 20, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (202, '删除菜单', 'system:menu:delete', '删除菜单', 20, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (210, '创建角色', 'system:role:create', '创建角色', 21, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (211, '编辑角色', 'system:role:update', '编辑角色', 21, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (212, '删除角色', 'system:role:delete', '删除角色', 21, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (213, '分配权限', 'system:role:assign', '角色分配权限', 21, 4, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (220, '创建管理员', 'system:admin:create', '创建管理员', 22, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (221, '编辑管理员', 'system:admin:update', '编辑管理员', 22, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (222, '删除管理员', 'system:admin:delete', '删除管理员', 22, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (223, '状态切换', 'system:admin:status', '启用/禁用管理员', 22, 4, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (224, '分配角色', 'system:admin:assign-role', '给管理员分配角色', 22, 5, 3, '', '', '', 1, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (225, '开启坐席', 'system:admin:enable-agent', '开启坐席功能', 22, 6, 3, '', '', '', 1, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (240, '编辑配置', 'system:config:update', '修改客服系统配置', 24, 1, 3, '', '', '', 1, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (241, '客服启停', 'system:config:toggle', '开启/关闭客服系统', 24, 2, 3, '', '', '', 1, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (300, '创建坐席', 'agent:create', '创建坐席账号', 30, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (301, '编辑坐席', 'agent:update', '编辑坐席信息', 30, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (302, '删除坐席', 'agent:delete', '删除坐席账号', 30, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (303, '状态切换', 'agent:status', '启用/禁用坐席', 30, 4, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (310, '创建公告', 'content:announce:create', '创建公告', 31, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (311, '编辑公告', 'content:announce:update', '编辑公告', 31, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (312, '删除公告', 'content:announce:delete', '删除公告', 31, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (313, '发布下架', 'content:announce:publish', '发布/下架公告', 31, 4, 3, '', '', '', 1, 1, 1779707651,
        1779707651);
INSERT INTO `kf_admin_permission`
VALUES (320, '创建标签', 'content:tag:create', '创建标签', 32, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (321, '编辑标签', 'content:tag:update', '编辑标签', 32, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (322, '删除标签', 'content:tag:delete', '删除标签', 32, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (330, '创建话术', 'content:quick-reply:create', '创建话术', 33, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (331, '编辑话术', 'content:quick-reply:update', '编辑话术', 33, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (332, '删除话术', 'content:quick-reply:delete', '删除话术', 33, 3, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (400, '分配工单', 'work-order:assign', '分配/改派工单', 40, 1, 3, '', '', '', 1, 1, 1779707651, 1779707651);
INSERT INTO `kf_admin_permission`
VALUES (401, '关闭工单', 'work-order:close', '关闭工单', 40, 2, 3, '', '', '', 1, 1, 1779707651, 1779707651);

-- ----------------------------
-- Table structure for kf_admin_role
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin_role`;
CREATE TABLE `kf_admin_role`
(
    `id`          bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色ID',
    `name`        varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '角色名称',
    `code`        varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '角色编码',
    `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备注',
    `status`      tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=启用，0=禁用',
    `created_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_code`(`code`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '后台角色表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin_role
-- ----------------------------
INSERT INTO `kf_admin_role`
VALUES (1, '超级管理员', 'super_admin', '后台最高权限', 1, 1779707651, 1779707651);

-- ----------------------------
-- Table structure for kf_admin_role_permission
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin_role_permission`;
CREATE TABLE `kf_admin_role_permission`
(
    `id`            bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
    `role_id`       bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色ID',
    `permission_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '权限ID',
    `created_at`    int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_role_permission`(`role_id`, `permission_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 197 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '角色与权限关联表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin_role_permission
-- ----------------------------
INSERT INTO `kf_admin_role_permission`
VALUES (163, 1, 1, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (164, 1, 10, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (165, 1, 2, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (167, 1, 24, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (168, 1, 240, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (169, 1, 23, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (170, 1, 21, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (171, 1, 213, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (172, 1, 210, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (173, 1, 211, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (174, 1, 212, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (175, 1, 22, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (176, 1, 222, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (177, 1, 223, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (178, 1, 20, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (179, 1, 200, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (180, 1, 202, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (181, 1, 201, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (182, 1, 3, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (183, 1, 30, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (184, 1, 303, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (185, 1, 4, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (186, 1, 32, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (187, 1, 31, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (188, 1, 310, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (189, 1, 312, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (190, 1, 313, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (191, 1, 33, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (192, 1, 330, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (193, 1, 332, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (194, 1, 331, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (195, 1, 5, 1779725347);
INSERT INTO `kf_admin_role_permission`
VALUES (196, 1, 40, 1779725347);

-- ----------------------------
-- Table structure for kf_admin_user_role
-- ----------------------------
DROP TABLE IF EXISTS `kf_admin_user_role`;
CREATE TABLE `kf_admin_user_role`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT,
    `admin_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '管理员ID',
    `role_id`    bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '角色ID',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_admin_role`(`admin_id`, `role_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '管理员与角色关联表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_admin_user_role
-- ----------------------------
INSERT INTO `kf_admin_user_role`
VALUES (2, 1, 1, 1779724499);

-- ----------------------------
-- Table structure for kf_announcement
-- ----------------------------
DROP TABLE IF EXISTS `kf_announcement`;
CREATE TABLE `kf_announcement`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `title`      varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '公告标题',
    `content`    text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '公告内容',
    `priority`   tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '优先级：0=普通，1=重要',
    `status`     tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=草稿，1=已发布，2=已下架',
    `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `publish_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '发布时间',
    `expire_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '过期时间',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_status_publish`(`status`, `publish_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '公告表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_announcement_read
-- ----------------------------
DROP TABLE IF EXISTS `kf_announcement_read`;
CREATE TABLE `kf_announcement_read`
(
    `id`              bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `announcement_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '公告 ID',
    `staff_id`        bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `read_at`         int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '阅读时间',
    `created_at`      int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_announcement_staff`(`announcement_id`, `staff_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '公告已读记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_evaluation
-- ----------------------------
DROP TABLE IF EXISTS `kf_evaluation`;
CREATE TABLE `kf_evaluation`
(
    `id`            bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id`    bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `visitor_id`    bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id`      bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `rating`        tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '评分：1-5 星',
    `tags`          json NULL COMMENT '评价标签（如\"服务专业\"、\"态度友好\"等）',
    `comment`       text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '文字评价',
    `status`        tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=已提交，2=已回复',
    `reply_content` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '回复内容',
    `reply_at`      int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '回复时间',
    `created_at`    int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX           `idx_session_id`(`session_id`) USING BTREE,
    INDEX           `idx_staff_id`(`staff_id`) USING BTREE,
    INDEX           `idx_rating`(`rating`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '满意度评价表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_message
-- ----------------------------
DROP TABLE IF EXISTS `kf_message`;
CREATE TABLE `kf_message`
(
    `msg_id`     bigint(20) UNSIGNED NOT NULL COMMENT '消息ID',
    `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `type`       tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '消息类型：1=文本，2=图片，3=语音，4=视频，5=文件，6=富文本',
    `from_type`  tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '发送者类型：1=客户，2=坐席',
    `from_id`    varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '发送者 ID',
    `content`    json                                                         NOT NULL COMMENT '消息内容（JSON，结构取决于 type）',
    `status`     tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：1=发送中，2=已发送，3=发送失败，4=已撤回',
    `ref_msg_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '引用的消息 msg_id（引用回复）',
    `send_time`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '发送时间',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `version`    bigint(20) NOT NULL DEFAULT 0 COMMENT '版本号，用于增量同步',
    PRIMARY KEY (`msg_id`) USING BTREE,
    UNIQUE INDEX `uk_msg_id`(`msg_id`) USING BTREE,
    INDEX        `idx_session_id`(`session_id`) USING BTREE,
    INDEX        `idx_session_send`(`session_id`, `send_time`) USING BTREE,
    INDEX        `idx_from_type`(`from_type`, `from_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '消息表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_message
-- ----------------------------
INSERT INTO `kf_message`
VALUES (186427633372762112, 1780136218167443, 1, 2, '5', '{
  \"text\": \"123123\"}', 2, 0, 1780137411, 0, 0);
INSERT INTO `kf_message`
VALUES (186428045974835200, 1780137494971762, 1, 2, '5', '{
  \"text\": \"他2123213\"}', 2, 0, 1780137509, 0, 0);
INSERT INTO `kf_message`
VALUES (186428107262005248, 1780137494971762, 1, 1, '1780137494970855', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780137524, 0, 0);
INSERT INTO `kf_message`
VALUES (186433808734621696, 1780137494971762, 1, 2, '5', '{
  \"text\": \"感谢您的咨询，祝您生活愉快！\"}', 2, 0, 1780138883, 0, 0);
INSERT INTO `kf_message`
VALUES (186433930826616832, 1780138907278035, 1, 1, '1780138907279107', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780138912, 0, 0);
INSERT INTO `kf_message`
VALUES (186433956382511104, 1780138907278035, 1, 2, '5', '{
  \"text\": \"北京了\"}', 2, 0, 1780138918, 0, 0);
INSERT INTO `kf_message`
VALUES (186433989945331712, 1780138907278035, 1, 1, '1780138907279107', '{
  \"text\": \"好好歇歇\"}', 2, 0, 1780138926, 0, 0);
INSERT INTO `kf_message`
VALUES (186434069733576704, 1780138938994326, 1, 2, '5', '{
  \"text\": \"123213\"}', 2, 0, 1780138946, 0, 0);
INSERT INTO `kf_message`
VALUES (186434168421355520, 1780138938994326, 1, 1, '1780138938987333', '{
  \"text\": \"请问如何退款？\"}', 2, 0, 1780138969, 0, 0);
INSERT INTO `kf_message`
VALUES (186434186788212736, 1780138938994326, 1, 2, '5', '{
  \"text\": \"顶顶顶顶\"}', 2, 0, 1780138973, 0, 0);
INSERT INTO `kf_message`
VALUES (186434352366751744, 1780138997497837, 1, 2, '5', '{
  \"text\": \"BBBB1\"}', 2, 0, 1780139013, 0, 0);
INSERT INTO `kf_message`
VALUES (186434472810385408, 1780139033942661, 1, 2, '5', '{
  \"text\": \"123123123\"}', 2, 0, 1780139042, 0, 0);
INSERT INTO `kf_message`
VALUES (186434507019128832, 1780139033942661, 1, 1, '1780139033951174', '{
  \"text\": \"OOOOOOO\"}', 2, 0, 1780139050, 0, 0);
INSERT INTO `kf_message`
VALUES (186434530339459072, 1780139033942661, 1, 1, '1780139033951174', '{
  \"text\": \"123123\"}', 2, 0, 1780139055, 0, 0);
INSERT INTO `kf_message`
VALUES (186434551067709440, 1780139033942661, 1, 1, '1780139033951174', '{
  \"text\": \"123213123\"}', 2, 0, 1780139060, 0, 0);
INSERT INTO `kf_message`
VALUES (186434584664084480, 1780138997497837, 1, 1, '1780138997506082', '{
  \"text\": \"BBB2\"}', 2, 0, 1780139068, 0, 0);
INSERT INTO `kf_message`
VALUES (186479430028234752, 1780149747555804, 1, 1, '1780149747555562', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780149760, 0, 0);
INSERT INTO `kf_message`
VALUES (186479458222346240, 1780149747555804, 1, 2, '5', '{
  \"text\": \"请稍候，我帮您查询一下\"}', 2, 0, 1780149767, 0, 0);
INSERT INTO `kf_message`
VALUES (186479526241374208, 1780149747555804, 1, 1, '1780149747555562', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780149783, 0, 0);
INSERT INTO `kf_message`
VALUES (186479533589794816, 1780149747555804, 1, 1, '1780149747555562', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780149785, 0, 0);
INSERT INTO `kf_message`
VALUES (186479598244990976, 1780149747555804, 1, 2, '5', '{
  \"text\": \"非常抱歉给您带来不便\"}', 2, 0, 1780149800, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161565184000, 1780149747555804, 1, 2, '5', '{
  \"text\": \"11\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155520, 1780149747555804, 1, 2, '5', '{
  \"text\": \"2\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155521, 1780149747555804, 1, 2, '5', '{
  \"text\": \"3\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155522, 1780149747555804, 1, 2, '5', '{
  \"text\": \"4\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155523, 1780149747555804, 1, 2, '5', '{
  \"text\": \"5\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155524, 1780149747555804, 1, 2, '5', '{
  \"text\": \"6\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186480161586155525, 1780149747555804, 1, 2, '5', '{
  \"text\": \"7\"}', 2, 0, 1780149935, 0, 0);
INSERT INTO `kf_message`
VALUES (186524042847588352, 1780160391350668, 1, 1, '1780160391348222', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780160397, 0, 0);
INSERT INTO `kf_message`
VALUES (186524067518484480, 1780160391350668, 1, 2, '5', '{
  \"text\": \"请稍候，我帮您查询一下\"}', 2, 0, 1780160403, 0, 0);
INSERT INTO `kf_message`
VALUES (186524081804283904, 1780160391350668, 1, 1, '1780160391348222', '{
  \"text\": \"请问如何退款？\"}', 2, 0, 1780160406, 0, 0);
INSERT INTO `kf_message`
VALUES (186524098837352448, 1780160391350668, 1, 2, '5', '{
  \"text\": \"感谢您的咨询，祝您生活愉快！\"}', 2, 0, 1780160410, 0, 0);
INSERT INTO `kf_message`
VALUES (186524145071165440, 1780160391350668, 1, 2, '5', '{
  \"text\": \"您好，请问有什么可以帮您？\"}', 2, 0, 1780160421, 0, 0);
INSERT INTO `kf_message`
VALUES (186524221130674176, 1780160391350668, 1, 2, '5', '{
  \"text\": \"2222\"}', 2, 0, 1780160439, 0, 0);
INSERT INTO `kf_message`
VALUES (186524273072934912, 1780160391350668, 1, 2, '5', '{
  \"text\": \"1111\"}', 2, 0, 1780160452, 0, 0);
INSERT INTO `kf_message`
VALUES (186726030696779776, 1780208547963246, 1, 1, '1780208547957052', '{
  \"text\": \"请问如何退款？\"}', 2, 0, 1780208554, 0, 0);
INSERT INTO `kf_message`
VALUES (186726065740189696, 1780208547963246, 1, 2, '5', '{
  \"text\": \"非常抱歉给您带来不便\"}', 2, 0, 1780208563, 0, 0);
INSERT INTO `kf_message`
VALUES (186757496986144768, 1780208591331063, 1, 2, '5', '{
  \"text\": \"123123\"}', 2, 0, 1780216057, 0, 0);
INSERT INTO `kf_message`
VALUES (186757565223276544, 1780216065039438, 1, 2, '5', '{
  \"text\": \"2222\"}', 2, 0, 1780216073, 0, 0);
INSERT INTO `kf_message`
VALUES (186775492387409920, 1780220305288041, 1, 1, '1780220305292083', '{
  \"text\": \"我要投诉\"}', 2, 0, 1780220347, 0, 0);
INSERT INTO `kf_message`
VALUES (186775630447120384, 1780220305288041, 1, 1, '1780220305292083', '{
  \"text\": \"89999\"}', 2, 0, 1780220380, 0, 0);
INSERT INTO `kf_message`
VALUES (186775734843346944, 1780220305288041, 1, 1, '1780220305292083', '{
  \"text\": \"转人工客服\"}', 2, 0, 1780220405, 0, 0);
INSERT INTO `kf_message`
VALUES (186775823951335424, 1780220305288041, 1, 2, '5', '{
  \"text\": \"111\"}', 2, 0, 1780220426, 0, 0);
INSERT INTO `kf_message`
VALUES (186775870784933888, 1780220305288041, 1, 2, '5', '{
  \"text\": \"6666\"}', 2, 0, 1780220437, 0, 0);
INSERT INTO `kf_message`
VALUES (187465867791962112, 1780384927236330, 1, 2, '5', '{
  \"text\": \"dddd\"}', 2, 0, 1780384945, 0, 0);
INSERT INTO `kf_message`
VALUES (187465889019334656, 1780384927236330, 1, 1, '1780384927231869', '{
  \"text\": \"123213\"}', 2, 0, 1780384950, 0, 0);
INSERT INTO `kf_message`
VALUES (187465905440034816, 1780384927236330, 1, 2, '5', '{
  \"text\": \"3333\"}', 2, 0, 1780384954, 0, 0);
INSERT INTO `kf_message`
VALUES (187466967945318400, 1780384927236330, 1, 2, '5', '{
  \"text\": \"333\"}', 2, 0, 1780385208, 0, 0);
INSERT INTO `kf_message`
VALUES (187466985058078720, 1780384927236330, 1, 2, '5', '{
  \"text\": \"1\"}', 2, 0, 1780385212, 0, 0);
INSERT INTO `kf_message`
VALUES (187467542120370176, 1780384927236330, 1, 2, '5', '{
  \"text\": \"感谢您的咨询，祝您生活愉快！\"}', 2, 0, 1780385345, 0, 0);
INSERT INTO `kf_message`
VALUES (187472525943377920, 1780386519937711, 1, 1, '1780386519933273', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780386533, 0, 0);
INSERT INTO `kf_message`
VALUES (187472556851204096, 1780386519937711, 1, 2, '5', '{
  \"text\": \"请稍候，我帮您查询一下\"}', 2, 0, 1780386540, 0, 0);
INSERT INTO `kf_message`
VALUES (187472618683633664, 1780386519937711, 1, 2, '5', '{
  \"text\": \"河南\"}', 2, 0, 1780386555, 0, 0);
INSERT INTO `kf_message`
VALUES (187472641110577152, 1780386519937711, 1, 1, '1780386519933273', '{
  \"text\": \"请问如何退款？\"}', 2, 0, 1780386560, 0, 0);
INSERT INTO `kf_message`
VALUES (187496635087982592, 1780392263101037, 1, 2, '5', '{
  \"text\": \"您好，请问有什么可以帮您？\"}', 2, 0, 1780392281, 0, 0);
INSERT INTO `kf_message`
VALUES (187496707888517120, 1780392263101037, 1, 1, '1780392263107200', '{
  \"text\": \"物流到哪了？\"}', 2, 0, 1780392298, 0, 0);
INSERT INTO `kf_message`
VALUES (187496722195288064, 1780392263101037, 1, 2, '5', '{
  \"text\": \"请稍候，我帮您查询一下\"}', 2, 0, 1780392302, 0, 0);
INSERT INTO `kf_message`
VALUES (187511970948190208, 1780395927888362, 1, 2, '5', '{
  \"text\": \"您好，请问有什么可以帮您？\"}', 2, 0, 1780395937, 0, 0);

-- ----------------------------
-- Table structure for kf_outbound_call
-- ----------------------------
DROP TABLE IF EXISTS `kf_outbound_call`;
CREATE TABLE `kf_outbound_call`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `staff_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `visitor_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID（接受后创建）',
    `status`     tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=等待接受，1=已接受，2=已拒绝，3=已过期',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_staff_id`(`staff_id`) USING BTREE,
    INDEX        `idx_visitor_id`(`visitor_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '外呼记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_queue
-- ----------------------------
DROP TABLE IF EXISTS `kf_queue`;
CREATE TABLE `kf_queue`
(
    `id`             bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `visitor_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `priority`       tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '优先级（数值越大越优先）',
    `status`         tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=等待中，1=分配中，2=已分配，3=已放弃',
    `enqueue_time`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '入队时间',
    `dequeue_time`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '出队时间',
    `wait_duration`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '等待时长（秒）',
    `abandon_reason` varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '放弃原因',
    `created_at`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX            `idx_session_id`(`session_id`) USING BTREE,
    INDEX            `idx_status`(`status`) USING BTREE,
    INDEX            `idx_enqueue_time`(`enqueue_time`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '排队记录表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_quick_reply
-- ----------------------------
DROP TABLE IF EXISTS `kf_quick_reply`;
CREATE TABLE `kf_quick_reply`
(
    `id`          bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `category_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '分类 ID',
    `title`       varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '话术标题',
    `content`     text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '话术内容',
    `type`        tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=文本，2=图片，3=富文本',
    `sort`        int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `staff_id`    bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属坐席 ID',
    `created_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX         `idx_category_id`(`category_id`) USING BTREE,
    INDEX         `idx_staff_id`(`staff_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '快捷回复表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_quick_reply_category
-- ----------------------------
DROP TABLE IF EXISTS `kf_quick_reply_category`;
CREATE TABLE `kf_quick_reply_category`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name`       varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '分类名称',
    `parent_id`  bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '父分类 ID',
    `type`       tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=个人，2=团队',
    `staff_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '所属坐席 ID（个人类型时有效）',
    `sort`       int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排序',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_type_staff`(`type`, `staff_id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 3 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '快捷回复分类表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_quick_reply_category
-- ----------------------------
INSERT INTO `kf_quick_reply_category`
VALUES (1, 'CS', 0, 2, 0, 0, 0, 0);
INSERT INTO `kf_quick_reply_category`
VALUES (2, 'UU', 0, 2, 0, 0, 0, 0);
INSERT INTO `kf_quick_reply_category`
VALUES (3, '55', 0, 2, 0, 1, 0, 0);

-- ----------------------------
-- Table structure for kf_session
-- ----------------------------
DROP TABLE IF EXISTS `kf_session`;
CREATE TABLE `kf_session`
(
    `session_id`     bigint(20) UNSIGNED NOT NULL COMMENT '会话 ID',
    `visitor_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id`       bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '坐席 ID',
    `status`         tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=排队中，1=进行中，2=已结束，3=已转接',
    `channel`        tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '渠道：0=H5 网页，1=PC 网站',
    `source`         tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '来源：0=访客主动，1=坐席外呼，2=转接',
    `queue_position` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '排队位置',
    `visitor_info`   json NULL COMMENT '访客信息（渠道、IP、地区、浏览器等）',
    `closed_by`      tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '结束方：1=访客，2=坐席',
    `close_reason`   varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '结束原因',
    `created_at`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    `version`        bigint(20) NOT NULL DEFAULT 0 COMMENT '版本号，用于增量同步',
    PRIMARY KEY (`session_id`) USING BTREE,
    INDEX            `idx_visitor_id`(`visitor_id`) USING BTREE,
    INDEX            `idx_staff_id`(`staff_id`) USING BTREE,
    INDEX            `idx_status`(`status`) USING BTREE,
    INDEX            `idx_created_at`(`created_at`) USING BTREE,
    INDEX            `idx_session_version`(`version`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '会话表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_session
-- ----------------------------
INSERT INTO `kf_session`
VALUES (1780134563881358, 1780134563880742, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780138892, 0);
INSERT INTO `kf_session`
VALUES (1780134893132902, 1780134893134598, 5, 2, 0, 0, 2, NULL, 0, '', 0, 1780138889, 0);
INSERT INTO `kf_session`
VALUES (1780134926049182, 1780134926050676, 5, 2, 0, 0, 3, NULL, 0, '', 0, 1780216086, 0);
INSERT INTO `kf_session`
VALUES (1780135130801338, 1780135130794877, 5, 2, 0, 0, 4, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780135166294749, 1780135166303240, 5, 2, 0, 0, 5, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780135471665293, 1780135471664921, 5, 2, 0, 0, 6, NULL, 0, '', 0, 1780138891, 0);
INSERT INTO `kf_session`
VALUES (1780135496211178, 1780135496219855, 5, 2, 0, 0, 6, NULL, 0, '', 0, 1780216081, 0);
INSERT INTO `kf_session`
VALUES (1780135679253010, 1780135679253572, 5, 2, 0, 0, 6, NULL, 0, '', 0, 1780138887, 0);
INSERT INTO `kf_session`
VALUES (1780136218167443, 1780136218168088, 5, 2, 0, 0, 9, NULL, 0, '', 0, 1780137564, 0);
INSERT INTO `kf_session`
VALUES (1780137494971762, 1780137494970855, 5, 2, 0, 0, 10, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780138907278035, 1780138907279107, 5, 2, 0, 0, 10, NULL, 0, '', 0, 1780138931, 0);
INSERT INTO `kf_session`
VALUES (1780138938994326, 1780138938987333, 5, 2, 0, 0, 10, NULL, 0, '', 0, 1780138979, 0);
INSERT INTO `kf_session`
VALUES (1780138990965076, 1780138990967048, 5, 2, 0, 0, 10, NULL, 0, '', 0, 1780216084, 0);
INSERT INTO `kf_session`
VALUES (1780138997497837, 1780138997506082, 5, 2, 0, 0, 11, NULL, 0, '', 0, 1780220296, 0);
INSERT INTO `kf_session`
VALUES (1780139033942661, 1780139033951174, 5, 2, 0, 0, 10, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780149747555804, 1780149747555562, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780160391350668, 1780160391348222, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780220297, 0);
INSERT INTO `kf_session`
VALUES (1780208547963246, 1780208547957052, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780220298, 0);
INSERT INTO `kf_session`
VALUES (1780208591331063, 1780208591328595, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780220296, 0);
INSERT INTO `kf_session`
VALUES (1780216065039438, 1780216065038772, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780220295, 0);
INSERT INTO `kf_session`
VALUES (1780220305288041, 1780220305292083, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780384934, 0);
INSERT INTO `kf_session`
VALUES (1780281130977738, 1780281130974973, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780395914, 0);
INSERT INTO `kf_session`
VALUES (1780281150847347, 1780281150845315, 5, 2, 0, 0, 2, NULL, 0, '', 0, 1780384932, 0);
INSERT INTO `kf_session`
VALUES (1780384927236330, 1780384927231869, 5, 2, 0, 0, 3, NULL, 0, '', 0, 1780395914, 0);
INSERT INTO `kf_session`
VALUES (1780385384663285, 1780385384657765, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780395914, 0);
INSERT INTO `kf_session`
VALUES (1780386519937711, 1780386519933273, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780395915, 0);
INSERT INTO `kf_session`
VALUES (1780392263101037, 1780392263107200, 5, 2, 0, 0, 1, NULL, 0, '', 0, 1780395914, 0);
INSERT INTO `kf_session`
VALUES (1780395927888362, 1780395927886307, 5, 1, 0, 0, 1, NULL, 0, '', 0, 1780395930, 0);

-- ----------------------------
-- Table structure for kf_session_tag
-- ----------------------------
DROP TABLE IF EXISTS `kf_session_tag`;
CREATE TABLE `kf_session_tag`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '会话 ID',
    `tag_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '标签 ID',
    `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_session_id`(`session_id`) USING BTREE,
    INDEX        `idx_tag_id`(`tag_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '会话-标签关联表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_staff
-- ----------------------------
DROP TABLE IF EXISTS `kf_staff`;
CREATE TABLE `kf_staff`
(
    `staff_id`        bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '坐席 ID',
    `account`         varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '登录账号',
    `password_hash`   varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '密码哈希',
    `staff_name`      varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '显示名称',
    `staff_no`        varchar(30) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '工号',
    `avatar`          varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '头像 URL',
    `email`           varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '邮箱',
    `phone`           varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '手机号',
    `role`            tinyint(3) UNSIGNED NOT NULL DEFAULT 2 COMMENT '角色：1=主管，2=坐席',
    `status`          tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=离线，1=在线，2=忙碌，3=小休',
    `max_serve`       int(10) UNSIGNED NOT NULL DEFAULT 5 COMMENT '最大同时接待数',
    `current_serve`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '当前接待数',
    `last_heartbeat`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后心跳时间',
    `last_login_ip`   varchar(46) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '最后登录 IP',
    `last_login_time` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后登录时间',
    `is_check`        tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '启用状态：0=禁用，1=启用',
    `created_at`      int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`      int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`staff_id`) USING BTREE,
    UNIQUE INDEX `uk_account`(`account`) USING BTREE,
    INDEX             `idx_status`(`status`) USING BTREE,
    INDEX             `idx_is_check`(`is_check`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 6 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '客服坐席表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_staff
-- ----------------------------
INSERT INTO `kf_staff`
VALUES (5, '', '', '超级管理员', 'KF1', '', '', '', 2, 0, 5, 0, 0, '', 0, 1, 0, 0);

-- ----------------------------
-- Table structure for kf_system_config
-- ----------------------------
DROP TABLE IF EXISTS `kf_system_config`;
CREATE TABLE `kf_system_config`
(
    `id`          bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `key`         varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '配置键',
    `value`       text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '配置值',
    `description` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '配置说明',
    `created_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_key`(`key`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 9 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '系统配置表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_system_config
-- ----------------------------
INSERT INTO `kf_system_config`
VALUES (1, 'kefu_system_enabled', '0', '客服系统开关：0=关闭，1=开启（由后台管理员控制）', 1779707651, 1779707651);
INSERT INTO `kf_system_config`
VALUES (2, 'agent_away_timeout', '1800', '小休超时自动离线（秒）', 1779707651, 1779707651);
INSERT INTO `kf_system_config`
VALUES (3, 'session_no_answer_timeout', '30', '分配会话后坐席未接起超时（秒）', 1779707651, 1779707651);
INSERT INTO `kf_system_config`
VALUES (4, 'queue_abandon_timeout', '300', '排队超时放弃（秒）', 1779707651, 1779707651);
INSERT INTO `kf_system_config`
VALUES (5, 'work_order_auto_close_days', '7', '工单完成后自动关闭天数', 1779707651, 1779707651);
INSERT INTO `kf_system_config`
VALUES (6, 'message_withdraw_seconds', '120', '消息撤回时限（秒）', 1779707651, 1779707651);

-- ----------------------------
-- Table structure for kf_tag
-- ----------------------------
DROP TABLE IF EXISTS `kf_tag`;
CREATE TABLE `kf_tag`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name`       varchar(32) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '标签名称',
    `type`       tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '类型：1=客户标签，2=会话标签',
    `color`      varchar(16) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '#1890ff' COMMENT '标签颜色',
    `status`     tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '状态：0=禁用，1=启用',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_type`(`type`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '标签表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_upload_file
-- ----------------------------
DROP TABLE IF EXISTS `kf_upload_file`;
CREATE TABLE `kf_upload_file`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `file_id`    varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '文件唯一标识',
    `url`        varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '文件访问 URL',
    `size`       int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '文件大小（字节）',
    `mime_type`  varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT 'MIME 类型',
    `file_name`  varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '原始文件名',
    `width`      int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '图片/视频宽度（像素）',
    `height`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '图片/视频高度（像素）',
    `duration`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '音/视频时长（秒）',
    `staff_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '上传者（坐席 ID）',
    `session_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_file_id`(`file_id`) USING BTREE,
    INDEX        `idx_staff_id`(`staff_id`) USING BTREE,
    INDEX        `idx_session_id`(`session_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '上传文件表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_visitor
-- ----------------------------
DROP TABLE IF EXISTS `kf_visitor`;
CREATE TABLE `kf_visitor`
(
    `visitor_id`          bigint(20) UNSIGNED NOT NULL COMMENT '访客唯一标识（雪花算法）',
    `nickname`            varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '昵称',
    `avatar`              varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '头像 URL',
    `last_ip`             varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '最近访问 IP',
    `last_user_agent`     varchar(512) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '最近 User-Agent',
    `last_visit_time`     int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后访问时间',
    `total_session_count` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '历史总会话数',
    `created_at`          int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`          int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`visitor_id`) USING BTREE,
    INDEX                 `idx_last_visit_time`(`last_visit_time`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '访客表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of kf_visitor
-- ----------------------------
INSERT INTO `kf_visitor`
VALUES (1780134563880742, 'C1', '', '', '', 1780134563, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780134893134598, 'C3', '', '', '', 1780134893, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780134926050676, 'T6', '', '', '', 1780134926, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780135130794877, 'RR', '', '', '', 1780135130, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780135166303240, 'CC', '', '', '', 1780135166, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780135471664921, 'TT', '', '', '', 1780135471, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780135496219855, 'KK', '', '', '', 1780135496, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780135679253572, 'HH', '', '', '', 1780135679, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780136218168088, 'TTT', '', '', '', 1780136218, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780137494970855, 'TTT', '', '', '', 1780137494, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780138907279107, 'YY', '', '', '', 1780138907, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780138938987333, 'UUUU', '', '', '', 1780138938, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780138990967048, 'UUUU', '', '', '', 1780138990, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780138997506082, 'BBBB', '', '', '', 1780138997, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780139033951174, 'OOOOOOOO', '', '', '', 1780139033, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780149747555562, 'GGG', '', '', '', 1780149747, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780160391348222, 'YY', '', '', '', 1780160391, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780208547957052, 'GG', '', '', '', 1780208547, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780208591328595, 'KK', '', '', '', 1780208591, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780216065038772, 'KK', '', '', '', 1780216065, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780220305292083, 'KKZS', '', '', '', 1780220305, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780281130974973, 'HH', '', '', '', 1780281130, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780281150845315, 'KK', '', '', '', 1780281150, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780384927231869, 'YY', '', '', '', 1780384927, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780385384657765, 'YY', '', '', '', 1780385384, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780386519933273, 'GGG', '', '', '', 1780386519, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780392263107200, 'CC', '', '', '', 1780392263, 1, 0, 0);
INSERT INTO `kf_visitor`
VALUES (1780395927886307, 'KEZH', '', '', '', 1780395927, 1, 0, 0);

-- ----------------------------
-- Table structure for kf_visitor_note
-- ----------------------------
DROP TABLE IF EXISTS `kf_visitor_note`;
CREATE TABLE `kf_visitor_note`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `visitor_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `content`    text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '备注内容',
    `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_visitor_id`(`visitor_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '访客备注表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_visitor_tag
-- ----------------------------
DROP TABLE IF EXISTS `kf_visitor_tag`;
CREATE TABLE `kf_visitor_tag`
(
    `id`         bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `visitor_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `tag_id`     bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '标签 ID',
    `created_by` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX        `idx_visitor_id`(`visitor_id`) USING BTREE,
    INDEX        `idx_tag_id`(`tag_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '访客-标签关联表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_work_order
-- ----------------------------
DROP TABLE IF EXISTS `kf_work_order`;
CREATE TABLE `kf_work_order`
(
    `id`          bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no`    varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '工单编号',
    `title`       varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '' COMMENT '工单标题',
    `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '工单描述',
    `session_id`  bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联会话 ID',
    `visitor_id`  bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '访客 ID',
    `staff_id`    bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建坐席 ID',
    `status`      tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '状态：0=待处理，1=处理中，2=已完成，3=已关闭',
    `priority`    tinyint(3) UNSIGNED NOT NULL DEFAULT 1 COMMENT '紧急程度：0=低，1=中，2=高',
    `assignee_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '处理人 ID',
    `department`  varchar(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci  NOT NULL DEFAULT '' COMMENT '处理部门',
    `closed_at`   int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '关闭时间',
    `created_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    `updated_at`  int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE INDEX `uk_order_no`(`order_no`) USING BTREE,
    INDEX         `idx_session_id`(`session_id`) USING BTREE,
    INDEX         `idx_status`(`status`) USING BTREE,
    INDEX         `idx_assignee_id`(`assignee_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单表' ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for kf_work_order_log
-- ----------------------------
DROP TABLE IF EXISTS `kf_work_order_log`;
CREATE TABLE `kf_work_order_log`
(
    `id`            bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `work_order_id` bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '工单 ID',
    `action`        tinyint(3) UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作类型：0=创建，1=指派，2=转交，3=完成，4=关闭',
    `operator_id`   bigint(20) UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作人 ID',
    `content`       text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '操作内容',
    `created_at`    int(10) UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间',
    PRIMARY KEY (`id`) USING BTREE,
    INDEX           `idx_work_order_id`(`work_order_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci COMMENT = '工单操作日志表' ROW_FORMAT = Dynamic;

SET
FOREIGN_KEY_CHECKS = 1;
