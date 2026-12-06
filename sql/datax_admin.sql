/*
 DataX Admin MySQL 8.0+ 初始化脚本
 说明：
 - 本脚本与 Go GORM 模型（models/）及 models/init_data.go 保持同步。
 - PostgreSQL / GaussDB 推荐使用服务启动时的 GORM AutoMigrate + InitDefaultData 自动建表与初始化。
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for jobs
-- ----------------------------
DROP TABLE IF EXISTS `jobs`;
CREATE TABLE `jobs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL,
  `type` varchar(20) NOT NULL,
  `description` varchar(500) DEFAULT NULL,
  `cron_expr` varchar(100) NOT NULL,
  `status` bigint DEFAULT '0',
  `timeout` bigint DEFAULT '0',
  `retry_count` bigint DEFAULT '0',
  `retry_delay` bigint DEFAULT '0',
  `params` text,
  `creator` bigint unsigned NOT NULL,
  `updater` bigint unsigned DEFAULT '0',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_jobs_status` (`status`),
  KEY `idx_jobs_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='调度任务表';

-- ----------------------------
-- Table structure for job_histories
-- ----------------------------
DROP TABLE IF EXISTS `job_histories`;
CREATE TABLE `job_histories` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `job_id` bigint unsigned NOT NULL,
  `status` bigint DEFAULT NULL,
  `start_time` datetime(3) DEFAULT NULL,
  `end_time` datetime(3) DEFAULT NULL,
  `duration` bigint DEFAULT NULL,
  `log_path` varchar(500) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_job_histories_job_id` (`job_id`),
  KEY `idx_job_histories_status` (`status`),
  KEY `idx_job_histories_start_time` (`start_time`),
  KEY `idx_job_histories_created_at` (`created_at`),
  KEY `idx_job_histories_log_path` (`log_path`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='任务执行历史表';

-- ----------------------------
-- Table structure for kafka_clusters
-- ----------------------------
DROP TABLE IF EXISTS `kafka_clusters`;
CREATE TABLE `kafka_clusters` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `name` varchar(100) NOT NULL,
  `broker_servers` varchar(1000) NOT NULL,
  `delay_message` tinyint(1) DEFAULT '0',
  `security_protocol` varchar(50) DEFAULT NULL,
  `sasl_mechanism` varchar(50) DEFAULT NULL,
  `username` varchar(100) DEFAULT NULL,
  `password` varchar(512) DEFAULT NULL COMMENT '密码(加密存储)',
  `description` varchar(500) DEFAULT NULL,
  `status` tinyint(1) DEFAULT '1',
  `last_check_time` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_kafka_clusters_name` (`name`),
  KEY `idx_kafka_status` (`status`),
  KEY `idx_kafka_last_check` (`last_check_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Kafka集群配置';

-- ----------------------------
-- Table structure for kafka_topics
-- ----------------------------
DROP TABLE IF EXISTS `kafka_topics`;
CREATE TABLE `kafka_topics` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `cluster_id` bigint unsigned NOT NULL,
  `name` varchar(191) NOT NULL,
  `partitions` bigint DEFAULT NULL,
  `replicas` bigint DEFAULT NULL,
  `avg_log_size` bigint DEFAULT NULL,
  `total_log_size` bigint DEFAULT NULL,
  `last_refresh_time` datetime(3) DEFAULT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_cluster_topic` (`cluster_id`,`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Kafka主题缓存表';

-- ----------------------------
-- Table structure for login_logs
-- ----------------------------
DROP TABLE IF EXISTS `login_logs`;
CREATE TABLE `login_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL COMMENT '用户ID',
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `ip` varchar(50) NOT NULL COMMENT '登录IP',
  `login_time` datetime(3) NOT NULL COMMENT '登录时间',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_login_logs_user_id` (`user_id`),
  KEY `idx_login_logs_login_time` (`login_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='登录日志';

-- ----------------------------
-- Table structure for operation_logs
-- ----------------------------
DROP TABLE IF EXISTS `operation_logs`;
CREATE TABLE `operation_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL COMMENT '操作用户ID',
  `username` varchar(50) NOT NULL COMMENT '操作用户名',
  `module` varchar(50) NOT NULL COMMENT '操作模块',
  `action` varchar(50) NOT NULL COMMENT '操作动作',
  `description` varchar(500) DEFAULT NULL COMMENT '操作描述',
  `ip` varchar(50) DEFAULT NULL COMMENT '操作IP',
  `user_agent` varchar(500) DEFAULT NULL COMMENT '用户代理',
  `request_data` text COMMENT '请求数据',
  `status` bigint DEFAULT '1' COMMENT '操作状态 1:成功 0:失败',
  `error_msg` varchar(500) DEFAULT NULL COMMENT '错误信息',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_operation_logs_user_id` (`user_id`),
  KEY `idx_operation_logs_module_action` (`module`,`action`),
  KEY `idx_operation_logs_status` (`status`),
  KEY `idx_operation_logs_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='操作审计日志';

-- ----------------------------
-- Table structure for permissions
-- ----------------------------
DROP TABLE IF EXISTS `permissions`;
CREATE TABLE `permissions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `code` varchar(50) NOT NULL,
  `type` varchar(20) NOT NULL,
  `parent_id` bigint unsigned DEFAULT NULL,
  `path` varchar(200) DEFAULT NULL,
  `component` varchar(200) DEFAULT NULL,
  `icon` varchar(50) DEFAULT NULL,
  `sort` bigint DEFAULT '0',
  `status` bigint DEFAULT '1',
  `hidden` bigint DEFAULT '0',
  `cache` bigint DEFAULT '1',
  `is_external` bigint DEFAULT '0',
  `external_url` varchar(500) DEFAULT NULL,
  `open_type` bigint DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_permissions_code` (`code`),
  KEY `idx_permissions_parent_id` (`parent_id`),
  KEY `idx_permissions_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='权限表（包含菜单和按钮权限，支持外部链接）';

-- ----------------------------
-- Records of permissions (与 models/init_data.go 保持一致)
-- ----------------------------
BEGIN;
INSERT INTO `permissions` (`id`, `name`, `code`, `type`, `parent_id`, `path`, `component`, `icon`, `sort`, `status`, `hidden`, `cache`, `is_external`, `external_url`, `open_type`, `created_at`, `updated_at`, `deleted_at`) VALUES
  (1, '首页', 'root', 'menu', NULL, '/', 'layouts/default.vue', '', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (2, '数据面板', 'dashboard', 'menu', 1, 'dashboard', 'views/dashboard/index.vue', 'icon-dashboard', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (3, '任务管理', 'job', 'menu', 1, 'job', 'views/job/index.vue', 'icon-calendar', 1, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (4, '任务列表', 'job.list', 'menu', 3, 'list', 'views/job/list/index.vue', 'icon-unordered-list', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (5, '执行历史', 'job.history', 'menu', 3, 'history', 'views/job/history/index.vue', 'icon-clock-circle', 1, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (6, '终端管理', 'terminal', 'menu', 1, 'terminal', 'views/terminal/index.vue', 'icon-command', 2, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (7, '终端列表', 'terminal.list', 'menu', 6, 'list', 'views/terminal/list/index.vue', 'icon-desktop', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (8, '终端连接', 'terminal.connect', 'menu', 6, 'connect/:id', 'views/terminal/connect/index.vue', '', 1, 1, 1, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (9, '工具管理', 'tools', 'menu', 1, 'tools', 'views/tools/index.vue', 'icon-common', 4, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (10, '格式化工具', 'tools.json-formatter', 'menu', 9, 'json-formatter', 'views/tools/JsonFormatter.vue', 'icon-code', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (11, '加解密工具', 'tools.crypto', 'menu', 9, 'crypto', 'views/tools/Crypto.vue', 'icon-lock', 1, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (12, '消息管理', 'tools.kafka', 'menu', 1, 'kafka', 'views/kafka/index.vue', 'icon-apps', 3, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (13, '集群管理', 'tools.kafka.cluster', 'menu', 12, 'cluster', 'views/kafka/cluster/index.vue', 'icon-apps', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (14, '主题管理', 'tools.kafka.topic', 'menu', 12, 'kafka/cluster/:clusterId/topic', 'views/kafka/topic/index.vue', '', 1, 1, 1, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (15, '消息列表', 'tools.kafka.message', 'menu', 12, 'kafka/clusters/:clusterId/topics/:topicName/messages', 'views/kafka/topic/components/MessageList.vue', '', 2, 1, 1, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (16, '系统管理', 'system', 'menu', 1, 'system', 'views/system/index.vue', 'icon-settings', 999, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (17, '用户管理', 'system.users', 'menu', 16, 'users', 'views/system/users/index.vue', 'icon-user', 0, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (18, '角色管理', 'system.roles', 'menu', 16, 'roles', 'views/system/roles/index.vue', 'icon-user-group', 1, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (19, '权限管理', 'system.permissions', 'menu', 16, 'permissions', 'views/system/permissions/index.vue', 'icon-safe', 2, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (22, '用户查询', 'system.users.query', 'button', 17, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (23, '用户创建', 'system.users.create', 'button', 17, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (24, '用户编辑', 'system.users.update', 'button', 17, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (25, '用户删除', 'system.users.delete', 'button', 17, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (26, '角色查询', 'system.roles.query', 'button', 18, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (27, '角色创建', 'system.roles.create', 'button', 18, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (28, '角色编辑', 'system.roles.update', 'button', 18, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (29, '角色删除', 'system.roles.delete', 'button', 18, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (30, '角色权限设置', 'system.roles.permission', 'button', 18, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (31, '权限查询', 'system.permissions.query', 'button', 19, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (32, '权限创建', 'system.permissions.create', 'button', 19, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (33, '权限编辑', 'system.permissions.update', 'button', 19, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (34, '权限删除', 'system.permissions.delete', 'button', 19, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (35, '任务查询', 'job.list.query', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (36, '任务创建', 'job.list.create', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (37, '任务编辑', 'job.list.update', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (38, '任务删除', 'job.list.delete', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (39, '任务执行', 'job.list.execute', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (40, '历史查询', 'job.history.query', 'button', 5, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (41, '历史详情', 'job.history.detail', 'button', 5, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (42, '终端查询', 'terminal.list.query', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (43, '终端创建', 'terminal.list.create', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (44, '终端编辑', 'terminal.list.update', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (45, '终端删除', 'terminal.list.delete', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (46, '终端连接', 'terminal.list.connect', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (47, '集群查询', 'tools.kafka.cluster.query', 'button', 13, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (48, '集群创建', 'tools.kafka.cluster.create', 'button', 13, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (49, '集群编辑', 'tools.kafka.cluster.update', 'button', 13, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (50, '集群删除', 'tools.kafka.cluster.delete', 'button', 13, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (51, '操作管理', 'system.logs', 'menu', 16, 'logs', 'views/system/logs/index.vue', 'icon-file', 2, 1, 0, 1, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (56, '终端上传', 'terminal.list.upload', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (57, '终端下载', 'terminal.list.download', 'button', 7, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (58, 'Shell 任务执行', 'job.shell.execute', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (59, '查看任务参数', 'job.list.params', 'button', 4, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (60, '历史清理', 'job.history.delete', 'button', 5, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (61, '操作日志删除', 'system.logs.delete', 'button', 51, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (62, 'Kafka 消息查询', 'tools.kafka.message.query', 'button', 15, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1008, 'Redis 管理', 'tools.redis', 'menu', 9, 'redis', 'views/tools/redis/index.vue', 'icon-database', 2, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1009, 'Redis 查询', 'tools.redis.query', 'button', 1008, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1010, 'Redis 设置', 'tools.redis.set', 'button', 1008, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1011, 'Redis 删除', 'tools.redis.del', 'button', 1008, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1012, 'TTL 设置', 'tools.redis.ttl', 'button', 1008, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL),
  (1013, '连接管理', 'tools.redis.conn.manage', 'button', 1008, '', '', '', 0, 1, 0, 0, 0, NULL, 1, NOW(3), NOW(3), NULL);
COMMIT;

-- ----------------------------
-- Table structure for redis_connections
-- ----------------------------
DROP TABLE IF EXISTS `redis_connections`;
CREATE TABLE `redis_connections` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL COMMENT '连接名称',
  `host` varchar(200) NOT NULL COMMENT '主机地址',
  `port` bigint DEFAULT '6379' COMMENT '端口',
  `username` varchar(100) DEFAULT NULL COMMENT '用户名',
  `password` varchar(512) DEFAULT NULL COMMENT '密码(加密存储)',
  `db` bigint DEFAULT '0' COMMENT '数据库索引',
  `use_tls` tinyint(1) DEFAULT '0' COMMENT '是否启用TLS',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_redis_connections_name` (`name`),
  KEY `idx_redis_connections_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Redis连接配置';

-- ----------------------------
-- Table structure for roles
-- ----------------------------
DROP TABLE IF EXISTS `roles`;
CREATE TABLE `roles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `code` varchar(50) NOT NULL,
  `description` varchar(200) DEFAULT NULL,
  `status` bigint DEFAULT '1',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uni_roles_name` (`name`),
  UNIQUE KEY `uni_roles_code` (`code`),
  KEY `idx_roles_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色表';

-- ----------------------------
-- Records of roles
-- ----------------------------
BEGIN;
INSERT INTO `roles` (`id`, `name`, `code`, `description`, `status`, `created_at`, `updated_at`, `deleted_at`) VALUES
  (1, '超级管理员', 'admin', '系统超级管理员，拥有所有权限', 1, NOW(3), NOW(3), NULL),
  (2, '普通用户', 'user', '普通用户角色，拥有基本权限', 1, NOW(3), NOW(3), NULL);
COMMIT;

-- ----------------------------
-- Table structure for role_permissions
-- ----------------------------
DROP TABLE IF EXISTS `role_permissions`;
CREATE TABLE `role_permissions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `role_id` bigint unsigned NOT NULL,
  `permission_id` bigint unsigned NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_role_perm` (`role_id`,`permission_id`),
  KEY `idx_role_permissions_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='角色权限关联表';

-- ----------------------------
-- Records of role_permissions (与 models/init_data.go 保持一致)
-- ----------------------------
BEGIN;
-- 超级管理员 (role_id = 1) 拥有全部默认权限
INSERT INTO `role_permissions` (`role_id`, `permission_id`, `created_at`, `updated_at`, `deleted_at`) VALUES
  (1, 1, NOW(3), NOW(3), NULL),
  (1, 2, NOW(3), NOW(3), NULL),
  (1, 3, NOW(3), NOW(3), NULL),
  (1, 4, NOW(3), NOW(3), NULL),
  (1, 5, NOW(3), NOW(3), NULL),
  (1, 6, NOW(3), NOW(3), NULL),
  (1, 7, NOW(3), NOW(3), NULL),
  (1, 8, NOW(3), NOW(3), NULL),
  (1, 9, NOW(3), NOW(3), NULL),
  (1, 10, NOW(3), NOW(3), NULL),
  (1, 11, NOW(3), NOW(3), NULL),
  (1, 12, NOW(3), NOW(3), NULL),
  (1, 13, NOW(3), NOW(3), NULL),
  (1, 14, NOW(3), NOW(3), NULL),
  (1, 15, NOW(3), NOW(3), NULL),
  (1, 16, NOW(3), NOW(3), NULL),
  (1, 17, NOW(3), NOW(3), NULL),
  (1, 18, NOW(3), NOW(3), NULL),
  (1, 19, NOW(3), NOW(3), NULL),
  (1, 22, NOW(3), NOW(3), NULL),
  (1, 23, NOW(3), NOW(3), NULL),
  (1, 24, NOW(3), NOW(3), NULL),
  (1, 25, NOW(3), NOW(3), NULL),
  (1, 26, NOW(3), NOW(3), NULL),
  (1, 27, NOW(3), NOW(3), NULL),
  (1, 28, NOW(3), NOW(3), NULL),
  (1, 29, NOW(3), NOW(3), NULL),
  (1, 30, NOW(3), NOW(3), NULL),
  (1, 31, NOW(3), NOW(3), NULL),
  (1, 32, NOW(3), NOW(3), NULL),
  (1, 33, NOW(3), NOW(3), NULL),
  (1, 34, NOW(3), NOW(3), NULL),
  (1, 35, NOW(3), NOW(3), NULL),
  (1, 36, NOW(3), NOW(3), NULL),
  (1, 37, NOW(3), NOW(3), NULL),
  (1, 38, NOW(3), NOW(3), NULL),
  (1, 39, NOW(3), NOW(3), NULL),
  (1, 40, NOW(3), NOW(3), NULL),
  (1, 41, NOW(3), NOW(3), NULL),
  (1, 42, NOW(3), NOW(3), NULL),
  (1, 43, NOW(3), NOW(3), NULL),
  (1, 44, NOW(3), NOW(3), NULL),
  (1, 45, NOW(3), NOW(3), NULL),
  (1, 46, NOW(3), NOW(3), NULL),
  (1, 47, NOW(3), NOW(3), NULL),
  (1, 48, NOW(3), NOW(3), NULL),
  (1, 49, NOW(3), NOW(3), NULL),
  (1, 50, NOW(3), NOW(3), NULL),
  (1, 51, NOW(3), NOW(3), NULL),
  (1, 56, NOW(3), NOW(3), NULL),
  (1, 57, NOW(3), NOW(3), NULL),
  (1, 58, NOW(3), NOW(3), NULL),
  (1, 59, NOW(3), NOW(3), NULL),
  (1, 60, NOW(3), NOW(3), NULL),
  (1, 61, NOW(3), NOW(3), NULL),
  (1, 62, NOW(3), NOW(3), NULL),
  (1, 1008, NOW(3), NOW(3), NULL),
  (1, 1009, NOW(3), NOW(3), NULL),
  (1, 1010, NOW(3), NOW(3), NULL),
  (1, 1011, NOW(3), NOW(3), NULL),
  (1, 1012, NOW(3), NOW(3), NULL),
  (1, 1013, NOW(3), NOW(3), NULL),
  -- 普通用户 (role_id = 2) 最小基本权限
  (2, 2, NOW(3), NOW(3), NULL),
  (2, 3, NOW(3), NOW(3), NULL),
  (2, 4, NOW(3), NOW(3), NULL),
  (2, 9, NOW(3), NOW(3), NULL),
  (2, 10, NOW(3), NOW(3), NULL),
  (2, 11, NOW(3), NOW(3), NULL);
COMMIT;

-- ----------------------------
-- Table structure for shell_security_policies
-- ----------------------------
DROP TABLE IF EXISTS `shell_security_policies`;
CREATE TABLE `shell_security_policies` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `enabled` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否启用 Shell 任务',
  `allowed_interpreters` text COMMENT '允许的解释器列表(JSON 数组)',
  `allowed_commands` text COMMENT '命令白名单(JSON 数组，为空表示不限白名单)',
  `blocked_commands` text COMMENT '命令黑名单(JSON 数组，优先级高于白名单)',
  `allowed_work_dirs` text COMMENT '允许的工作目录前缀列表(JSON 数组，为空表示不限)',
  `block_command_subst` tinyint(1) NOT NULL DEFAULT '1' COMMENT '是否禁止命令替换 $() / ``',
  `block_pipe` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否禁止管道 |',
  `block_redirect` tinyint(1) NOT NULL DEFAULT '0' COMMENT '是否禁止文件重定向 > / <',
  `max_script_length` int NOT NULL DEFAULT '16384' COMMENT '脚本最大长度(字节)',
  `updated_by` bigint unsigned DEFAULT '0' COMMENT '最后更新人ID',
  `updated_by_name` varchar(100) DEFAULT '' COMMENT '最后更新人用户名',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='Shell 任务 AST 安全策略表';

-- ----------------------------
-- Records of shell_security_policies
-- ----------------------------
BEGIN;
INSERT INTO `shell_security_policies` (
  `id`, `enabled`, `allowed_interpreters`, `allowed_commands`, `blocked_commands`,
  `allowed_work_dirs`, `block_command_subst`, `block_pipe`, `block_redirect`,
  `max_script_length`, `updated_by`, `updated_by_name`, `created_at`, `updated_at`
) VALUES (
  1,
  0,
  '["bash","sh"]',
  '[]',
  '["rm","mkfs","dd","shutdown","reboot","halt","poweroff","chmod","chown","useradd","userdel","usermod","passwd","su","sudo","nc","ncat","eval","exec","source","."]',
  '[]',
  1,
  0,
  0,
  16384,
  0,
  '',
  NOW(3),
  NOW(3)
);
COMMIT;

-- ----------------------------
-- Table structure for terminals
-- ----------------------------
DROP TABLE IF EXISTS `terminals`;
CREATE TABLE `terminals` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  `name` varchar(100) NOT NULL COMMENT '终端名称',
  `host` varchar(255) NOT NULL COMMENT '主机地址',
  `port` int NOT NULL DEFAULT '22' COMMENT 'SSH端口',
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `auth_type` varchar(20) NOT NULL DEFAULT 'password' COMMENT '认证类型(password/key)',
  `password` varchar(512) DEFAULT NULL COMMENT '密码(加密存储)',
  `key_file` text COMMENT '密钥文件内容(加密存储)',
  `key_passphrase` varchar(512) DEFAULT NULL COMMENT '密钥文件密码(加密存储)',
  `status` varchar(20) NOT NULL DEFAULT 'offline' COMMENT '状态(online/offline)',
  `last_seen` datetime(3) NOT NULL COMMENT '最后在线时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_terminals_name` (`name`),
  KEY `idx_terminals_deleted_at` (`deleted_at`),
  KEY `idx_terminals_host` (`host`),
  KEY `idx_terminals_status` (`status`),
  CONSTRAINT `terminals_chk_port` CHECK ((`port` >= 1) AND (`port` <= 65535)),
  CONSTRAINT `terminals_chk_status` CHECK (`status` IN ('online', 'offline'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='终端管理';

-- ----------------------------
-- Table structure for user_roles
-- ----------------------------
DROP TABLE IF EXISTS `user_roles`;
CREATE TABLE `user_roles` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `role_id` bigint unsigned NOT NULL,
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_user_role` (`user_id`,`role_id`),
  KEY `idx_user_roles_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户角色关联表';

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL COMMENT '用户名',
  `password` varchar(100) NOT NULL COMMENT '密码',
  `nickname` varchar(50) DEFAULT NULL COMMENT '昵称',
  `email` varchar(100) DEFAULT NULL COMMENT '邮箱',
  `avatar` varchar(255) DEFAULT NULL COMMENT '头像',
  `status` bigint DEFAULT '1' COMMENT '状态 0:禁用 1:启用',
  `session_version` bigint unsigned NOT NULL DEFAULT '1' COMMENT '会话版本号，用于吊销旧会话',
  `created_at` datetime(3) DEFAULT NULL,
  `updated_at` datetime(3) DEFAULT NULL,
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_username` (`username`),
  KEY `idx_users_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户表';

-- 安全说明：此处不内置管理员账号与口令。
-- 导入本文件后首次启动服务时，InitDefaultData 会自动创建 admin 账号并绑定管理员角色；
-- 若未配置 init.default_password / INIT_DEFAULT_PASSWORD，随机生成的初始口令将写入
-- data/initial_admin_password.txt（权限 0600，不打印到日志），请首次登录后立即修改并删除该文件。

SET FOREIGN_KEY_CHECKS = 1;
