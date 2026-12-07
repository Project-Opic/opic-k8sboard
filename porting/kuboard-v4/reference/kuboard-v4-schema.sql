-- MariaDB dump 10.19-11.3.2-MariaDB, for debian-linux-gnu (x86_64)
--
-- Host: localhost    Database: kuboard
-- ------------------------------------------------------
-- Server version	11.3.2-MariaDB-1:11.3.2+maria~ubu2204

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Current Database: `kuboard`
--

CREATE DATABASE /*!32312 IF NOT EXISTS*/ `kuboard` /*!40100 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci */;

USE `kuboard`;

--
-- Table structure for table `kb_audit_event_202612`
--

DROP TABLE IF EXISTS `kb_audit_event_202612`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_audit_event_202612` (
  `id` varchar(36) NOT NULL,
  `request_id` varchar(36) NOT NULL,
  `app_name` varchar(42) NOT NULL,
  `host_name` varchar(128) DEFAULT NULL,
  `user_id` varchar(36) DEFAULT NULL,
  `user_name` varchar(120) DEFAULT NULL,
  `user_agent` varchar(512) DEFAULT NULL,
  `user_source` varchar(10) DEFAULT NULL,
  `remote_ip` varchar(40) DEFAULT NULL,
  `verb` varchar(64) DEFAULT NULL,
  `method` varchar(64) DEFAULT NULL,
  `scope_type` varchar(10) DEFAULT NULL,
  `api_group` varchar(128) DEFAULT NULL,
  `resource` varchar(64) DEFAULT NULL,
  `cluster_id` varchar(36) DEFAULT NULL,
  `namespace` varchar(64) DEFAULT NULL,
  `instance` text DEFAULT NULL,
  `req_body` mediumblob DEFAULT NULL,
  `resp_body` mediumblob DEFAULT NULL,
  `request_uri` text DEFAULT NULL,
  `status` int(11) DEFAULT NULL,
  `req_time` timestamp(3) NULL DEFAULT NULL,
  `resp_time` timestamp(3) NULL DEFAULT NULL,
  `duration` bigint(20) DEFAULT NULL,
  `uid` varchar(36) DEFAULT NULL,
  `client_kind` varchar(32) DEFAULT NULL,
  `client_name` varchar(64) DEFAULT NULL,
  `client_version` varchar(64) DEFAULT NULL,
  `session_id` varchar(64) DEFAULT NULL,
  `access_key_id` varchar(64) DEFAULT NULL,
  `session_id_origin` varchar(128) DEFAULT NULL,
  `plan_id` varchar(64) DEFAULT NULL,
  `plan_step_id` varchar(64) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `kb_audit_event_req_id_IDX` (`request_id`),
  KEY `kb_audit_event_user_id_IDX` (`user_id`),
  KEY `kb_audit_event_user_name_IDX` (`user_name`),
  KEY `kb_audit_event_verb_IDX` (`verb`),
  KEY `kb_audit_event_scope_type_IDX` (`scope_type`),
  KEY `kb_audit_event_api_group_IDX` (`api_group`),
  KEY `kb_audit_event_resource_IDX` (`resource`),
  KEY `kb_audit_event_cluster_id_IDX` (`cluster_id`),
  KEY `kb_audit_event_namespace_IDX` (`namespace`),
  KEY `kb_audit_event_instance_IDX` (`instance`(191)),
  KEY `kb_audit_event_status_IDX` (`status`),
  KEY `kb_audit_event_req_time_IDX` (`req_time`),
  KEY `kb_audit_event_access_key_id_IDX` (`access_key_id`),
  KEY `kb_audit_event_session_id_IDX` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_audit_event_202701`
--

DROP TABLE IF EXISTS `kb_audit_event_202701`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_audit_event_202701` (
  `id` varchar(36) NOT NULL,
  `request_id` varchar(36) NOT NULL,
  `app_name` varchar(42) NOT NULL,
  `host_name` varchar(128) DEFAULT NULL,
  `user_id` varchar(36) DEFAULT NULL,
  `user_name` varchar(120) DEFAULT NULL,
  `user_agent` varchar(512) DEFAULT NULL,
  `user_source` varchar(10) DEFAULT NULL,
  `remote_ip` varchar(40) DEFAULT NULL,
  `verb` varchar(64) DEFAULT NULL,
  `method` varchar(64) DEFAULT NULL,
  `scope_type` varchar(10) DEFAULT NULL,
  `api_group` varchar(128) DEFAULT NULL,
  `resource` varchar(64) DEFAULT NULL,
  `cluster_id` varchar(36) DEFAULT NULL,
  `namespace` varchar(64) DEFAULT NULL,
  `instance` text DEFAULT NULL,
  `req_body` mediumblob DEFAULT NULL,
  `resp_body` mediumblob DEFAULT NULL,
  `request_uri` text DEFAULT NULL,
  `status` int(11) DEFAULT NULL,
  `req_time` timestamp(3) NULL DEFAULT NULL,
  `resp_time` timestamp(3) NULL DEFAULT NULL,
  `duration` bigint(20) DEFAULT NULL,
  `uid` varchar(36) DEFAULT NULL,
  `client_kind` varchar(32) DEFAULT NULL,
  `client_name` varchar(64) DEFAULT NULL,
  `client_version` varchar(64) DEFAULT NULL,
  `session_id` varchar(64) DEFAULT NULL,
  `access_key_id` varchar(64) DEFAULT NULL,
  `session_id_origin` varchar(128) DEFAULT NULL,
  `plan_id` varchar(64) DEFAULT NULL,
  `plan_step_id` varchar(64) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `kb_audit_event_req_id_IDX` (`request_id`),
  KEY `kb_audit_event_user_id_IDX` (`user_id`),
  KEY `kb_audit_event_user_name_IDX` (`user_name`),
  KEY `kb_audit_event_verb_IDX` (`verb`),
  KEY `kb_audit_event_scope_type_IDX` (`scope_type`),
  KEY `kb_audit_event_api_group_IDX` (`api_group`),
  KEY `kb_audit_event_resource_IDX` (`resource`),
  KEY `kb_audit_event_cluster_id_IDX` (`cluster_id`),
  KEY `kb_audit_event_namespace_IDX` (`namespace`),
  KEY `kb_audit_event_instance_IDX` (`instance`(191)),
  KEY `kb_audit_event_status_IDX` (`status`),
  KEY `kb_audit_event_req_time_IDX` (`req_time`),
  KEY `kb_audit_event_access_key_id_IDX` (`access_key_id`),
  KEY `kb_audit_event_session_id_IDX` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_backup_record`
--

DROP TABLE IF EXISTS `kb_backup_record`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_backup_record` (
  `id` varchar(36) NOT NULL,
  `export_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `user_id` varchar(36) DEFAULT NULL,
  `user_name` varchar(120) DEFAULT NULL,
  `sections` varchar(1000) DEFAULT NULL,
  `include_sensitive` tinyint(4) DEFAULT 0,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `kb_backup_record_export_time_IDX` (`export_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_cluster`
--

DROP TABLE IF EXISTS `kb_cluster`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_cluster` (
  `id` varchar(36) NOT NULL,
  `name` varchar(120) NOT NULL,
  `description` varchar(1024) DEFAULT NULL,
  `import_type` varchar(24) NOT NULL,
  `import_secret_info` text NOT NULL,
  `import_status` varchar(42) DEFAULT NULL,
  `api_server_url` varchar(512) NOT NULL,
  `api_server_skip_verify_hostname` tinyint(1) NOT NULL DEFAULT 0,
  `api_server_reverse_port` int(11) DEFAULT NULL,
  `cache_k8s_version` varchar(1024) DEFAULT NULL,
  `cache_last_update_time` timestamp(3) NULL DEFAULT NULL,
  `cache_health_status` varchar(42) DEFAULT 'unknown',
  `cache_health_status_reason` mediumtext DEFAULT NULL,
  `cache_health_status_last_check_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `deleted` tinyint(4) DEFAULT 0,
  `resource_version` bigint(20) DEFAULT 0,
  `proxy_url` varchar(300) DEFAULT NULL,
  `time_zone` varchar(60) DEFAULT NULL,
  `service_node_port_range` varchar(32) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `cluster_UN` (`name`),
  KEY `idx_kb_cluster_cache_health` (`cache_health_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_cluster_sync_data`
--

DROP TABLE IF EXISTS `kb_cluster_sync_data`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_cluster_sync_data` (
  `id` varchar(64) NOT NULL,
  `cluster_id` varchar(36) NOT NULL,
  `cluster_sync_task_id` varchar(128) NOT NULL,
  `full_sync_batch_id` varchar(36) DEFAULT NULL,
  `k8s_uid` varchar(36) NOT NULL,
  `k8s_api_group` varchar(128) NOT NULL,
  `k8s_api_version` varchar(512) NOT NULL,
  `k8s_kind` varchar(128) NOT NULL,
  `k8s_resource_name` varchar(128) NOT NULL,
  `k8s_namespace` varchar(128) DEFAULT NULL,
  `cluster_id_and_k8s_namespace` varchar(128) NOT NULL,
  `k8s_name` varchar(253) NOT NULL,
  `k8s_resource_version` varchar(48) DEFAULT NULL,
  `k8s_owner_uid_1` varchar(253) DEFAULT NULL,
  `k8s_owner_uid_2` varchar(36) DEFAULT NULL,
  `k8s_owner_uid_3` varchar(36) DEFAULT NULL,
  `k8s_object_content` mediumtext DEFAULT NULL,
  `k8s_creation_timestamp` timestamp(3) NULL DEFAULT NULL,
  `column_1` varchar(253) DEFAULT NULL,
  `column_2` varchar(128) DEFAULT NULL,
  `column_3` varchar(128) DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `delete_time` timestamp(3) NULL DEFAULT NULL,
  `health_value` tinyint(4) DEFAULT 0 COMMENT '健康程度（0：正常，1：异常）',
  `request_cpu_milli` bigint(20) DEFAULT NULL COMMENT 'Pod 资源请求量：CPU 毫核之和（含 initContainers 取 max 与 overhead）',
  `request_memory_byte` bigint(20) DEFAULT NULL COMMENT 'Pod 资源请求量：内存字节之和（含 initContainers 取 max 与 overhead）',
  `k8s_resource_version_num` bigint(20) DEFAULT NULL COMMENT 'RV 的数值副本（P14 清理谓词专用）；RV 非纯数字时为 NULL（保守保留，不当作幻影删）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_cluster_sync_data_k8s_uid_UN` (`k8s_uid`,`cluster_id`),
  KEY `kb_cluster_sync_data_k8s_name_IDX` (`k8s_name`) USING BTREE,
  KEY `idx_kb_cluster_sync_data_creation_time` (`k8s_creation_timestamp` DESC),
  KEY `idx_kb_cluster_sync_data_events_2` (`k8s_api_group`,`k8s_resource_name`,`cluster_id_and_k8s_namespace`,`k8s_owner_uid_1`),
  KEY `kb_cluster_sync_data_health_value_IDX` (`health_value`) USING BTREE,
  KEY `idx_kb_cluster_sync_data_list_order` (`cluster_id`,`k8s_api_group`,`k8s_resource_name`,`k8s_namespace`,`k8s_name`,`health_value`),
  KEY `idx_kb_cluster_sync_data_request` (`cluster_id`,`k8s_api_group`,`k8s_resource_name`,`column_1`,`request_cpu_milli`,`request_memory_byte`),
  KEY `idx_kb_cluster_sync_data_task_batch_rv` (`cluster_sync_task_id`,`full_sync_batch_id`,`k8s_resource_version_num`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_cluster_sync_data_deleted`
--

DROP TABLE IF EXISTS `kb_cluster_sync_data_deleted`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_cluster_sync_data_deleted` (
  `id` varchar(64) NOT NULL,
  `cluster_id` varchar(36) NOT NULL,
  `cluster_sync_task_id` varchar(128) NOT NULL,
  `full_sync_batch_id` varchar(36) DEFAULT NULL,
  `k8s_uid` varchar(36) NOT NULL,
  `k8s_api_group` varchar(128) NOT NULL,
  `k8s_api_version` varchar(512) NOT NULL,
  `k8s_kind` varchar(128) NOT NULL,
  `k8s_resource_name` varchar(128) NOT NULL,
  `k8s_namespace` varchar(128) DEFAULT NULL,
  `cluster_id_and_k8s_namespace` varchar(128) NOT NULL,
  `k8s_name` varchar(253) NOT NULL,
  `k8s_resource_version` varchar(48) DEFAULT NULL,
  `k8s_owner_uid_1` varchar(253) DEFAULT NULL,
  `k8s_owner_uid_2` varchar(36) DEFAULT NULL,
  `k8s_owner_uid_3` varchar(36) DEFAULT NULL,
  `k8s_object_content` mediumtext DEFAULT NULL,
  `k8s_creation_timestamp` timestamp(3) NULL DEFAULT NULL,
  `column_1` varchar(253) DEFAULT NULL,
  `column_2` varchar(128) DEFAULT NULL,
  `column_3` varchar(128) DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `delete_time` timestamp(3) NULL DEFAULT NULL,
  `health_value` tinyint(4) DEFAULT 0 COMMENT '健康程度（0：正常，1：异常）',
  `request_cpu_milli` bigint(20) DEFAULT NULL COMMENT 'Pod 资源请求量：CPU 毫核之和（含 initContainers 取 max 与 overhead）',
  `request_memory_byte` bigint(20) DEFAULT NULL COMMENT 'Pod 资源请求量：内存字节之和（含 initContainers 取 max 与 overhead）',
  `k8s_resource_version_num` bigint(20) DEFAULT NULL COMMENT 'RV 的数值副本（与活表同形，DELETED 事件搬运时保留）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_cluster_sync_data_k8s_uid_UN` (`k8s_uid`,`cluster_id`),
  KEY `kb_cluster_sync_data_cluster_id_IDX` (`cluster_id`) USING HASH,
  KEY `kb_cluster_sync_data_k8s_xxx_IDX` (`k8s_uid`,`k8s_api_version`,`k8s_kind`) USING HASH,
  KEY `kb_cluster_sync_data_k8s_name_IDX` (`k8s_name`) USING BTREE,
  KEY `idx_kb_cluster_sync_data_creation_time` (`k8s_creation_timestamp` DESC),
  KEY `idx_kb_cluster_sync_data_task_id` (`cluster_sync_task_id`),
  KEY `idx_kb_cluster_sync_data_namespace` (`cluster_id_and_k8s_namespace`),
  KEY `idx_kb_cluster_sync_data_events_2` (`k8s_api_group`,`k8s_resource_name`,`cluster_id_and_k8s_namespace`,`k8s_owner_uid_1`),
  KEY `idx_kb_cluster_sync_data_delete_time` (`delete_time`),
  KEY `kb_cluster_sync_data_deleted_health_value_IDX` (`health_value`) USING BTREE,
  KEY `idx_kb_cluster_sync_data_list_order_deleted` (`cluster_id`,`k8s_api_group`,`k8s_resource_name`,`k8s_namespace`,`k8s_name`,`health_value`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_cluster_sync_task`
--

DROP TABLE IF EXISTS `kb_cluster_sync_task`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_cluster_sync_task` (
  `id` varchar(128) NOT NULL,
  `cluster_id` varchar(36) NOT NULL,
  `k8s_api_group` varchar(128) NOT NULL,
  `k8s_api_version` varchar(512) NOT NULL,
  `k8s_kind` varchar(128) NOT NULL,
  `k8s_resource_name` varchar(128) NOT NULL,
  `k8s_resource_version` varchar(128) DEFAULT NULL,
  `object_count` bigint(20) DEFAULT 0,
  `full_sync_status` varchar(36) NOT NULL,
  `full_sync_start_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `full_sync_end_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `incremental_sync_status` varchar(36) DEFAULT NULL,
  `incremental_sync_start_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `incremental_sync_end_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `incremental_sync_cycle_count` bigint(20) DEFAULT 0,
  `incremental_sync_owner` varchar(128) DEFAULT NULL,
  `incremental_resume_attempts` int(11) DEFAULT 0,
  `sync_degraded` tinyint(4) DEFAULT 0,
  `sync_degraded_since` timestamp(3) NULL DEFAULT NULL,
  `sync_degraded_reason` varchar(64) DEFAULT NULL,
  `sync_degraded_evidence` mediumtext DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_cluster_sync_task_UN` (`cluster_id`,`k8s_api_version`,`k8s_resource_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_cluster_sync_task_log`
--

DROP TABLE IF EXISTS `kb_cluster_sync_task_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_cluster_sync_task_log` (
  `id` varchar(36) NOT NULL,
  `cluster_sync_task_id` varchar(128) NOT NULL,
  `sync_type` varchar(36) NOT NULL,
  `request_url` varchar(512) DEFAULT NULL,
  `response_code` int(11) DEFAULT NULL,
  `response` text DEFAULT NULL,
  `exception_message` text DEFAULT NULL,
  `exception_stack` text DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  PRIMARY KEY (`id`),
  KEY `kb_cluster_sync_task_log_task_id_IDX` (`cluster_sync_task_id`) USING HASH
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_ddl_history`
--

DROP TABLE IF EXISTS `kb_ddl_history`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_ddl_history` (
  `id` varchar(36) NOT NULL,
  `script_name` varchar(191) NOT NULL,
  `phase` varchar(16) NOT NULL,
  `sql_mode` varchar(16) NOT NULL,
  `checksum` varchar(64) NOT NULL,
  `duration_ms` bigint(20) NOT NULL DEFAULT 0,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_ddl_history_script_UN` (`script_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_helm_chart_repo`
--

DROP TABLE IF EXISTS `kb_helm_chart_repo`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_helm_chart_repo` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `url` varchar(512) NOT NULL,
  `username` varchar(128) DEFAULT NULL,
  `password` varchar(256) DEFAULT NULL,
  `insecure_skip_tls_verify` tinyint(4) DEFAULT 0,
  `pass_credentials_all` tinyint(4) DEFAULT 0,
  `status` varchar(36) DEFAULT 'pending',
  `last_update_time` timestamp(3) NULL DEFAULT current_timestamp(3),
  `last_error` text DEFAULT NULL,
  `chart_count` int(11) DEFAULT 0,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_helm_chart_repo_UN` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_instance_runtime`
--

DROP TABLE IF EXISTS `kb_instance_runtime`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_instance_runtime` (
  `id` varchar(36) NOT NULL,
  `owner_id` varchar(64) NOT NULL,
  `owner_host` varchar(256) NOT NULL,
  `started_at` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `heartbeat_at` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_jwt_blacklist`
--

DROP TABLE IF EXISTS `kb_jwt_blacklist`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_jwt_blacklist` (
  `jti` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `expires_at` timestamp NOT NULL,
  `created_at` timestamp NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`jti`),
  KEY `kb_jwt_blacklist_user_id_IDX` (`user_id`),
  KEY `kb_jwt_blacklist_expires_at_IDX` (`expires_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_license`
--

DROP TABLE IF EXISTS `kb_license`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_license` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `content` text NOT NULL,
  `sign_data` text NOT NULL,
  `valid_until` date NOT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_license_name_UN` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_mcp_change_plan`
--

DROP TABLE IF EXISTS `kb_mcp_change_plan`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_mcp_change_plan` (
  `id` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `agent_session_id` varchar(64) DEFAULT NULL,
  `client_name` varchar(64) DEFAULT NULL,
  `description` varchar(512) NOT NULL DEFAULT '',
  `status` varchar(32) NOT NULL,
  `danger_level` varchar(16) DEFAULT NULL,
  `approval_token` varchar(64) DEFAULT NULL,
  `approver_user_id` varchar(36) DEFAULT NULL,
  `approved_at` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `apply_started_at` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `apply_finished_at` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `current_step_id` varchar(64) DEFAULT NULL,
  `client_task_id` varchar(64) DEFAULT NULL,
  `task_title` varchar(256) DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `expires_at` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_mcp_change_plan_token_UN` (`approval_token`),
  KEY `kb_mcp_change_plan_task_IDX` (`user_id`,`client_task_id`,`status`),
  KEY `kb_mcp_change_plan_user_status_IDX` (`user_id`,`status`),
  KEY `kb_mcp_change_plan_expires_IDX` (`expires_at`),
  KEY `kb_mcp_change_plan_user_status_ctime_IDX` (`user_id`,`status`,`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_mcp_change_plan_step`
--

DROP TABLE IF EXISTS `kb_mcp_change_plan_step`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_mcp_change_plan_step` (
  `id` varchar(64) NOT NULL,
  `plan_id` varchar(36) NOT NULL,
  `seq` int(11) NOT NULL,
  `tool_name` varchar(64) NOT NULL,
  `description` varchar(512) NOT NULL DEFAULT '',
  `cluster_id` varchar(36) DEFAULT NULL,
  `namespace` varchar(128) DEFAULT NULL,
  `resource` varchar(256) DEFAULT NULL,
  `danger_level` varchar(16) DEFAULT NULL,
  `approved` tinyint(4) DEFAULT 1,
  `status` varchar(32) NOT NULL,
  `args_json` mediumtext DEFAULT NULL,
  `before_obj_json` mediumtext DEFAULT NULL,
  `after_obj_json` mediumtext DEFAULT NULL,
  `dry_run_status_code` int(11) DEFAULT NULL,
  `dry_run_resp_body` mediumtext DEFAULT NULL,
  `dry_run_unsupported` tinyint(4) DEFAULT 0,
  `apply_status_code` int(11) DEFAULT NULL,
  `apply_resp_body` mediumtext DEFAULT NULL,
  `error_message` varchar(1024) DEFAULT NULL,
  `dry_run_at` timestamp(3) NULL DEFAULT NULL,
  `applied_at` timestamp(3) NULL DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  PRIMARY KEY (`id`),
  KEY `kb_mcp_change_plan_step_plan_IDX` (`plan_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_mcp_event_cursor`
--

DROP TABLE IF EXISTS `kb_mcp_event_cursor`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_mcp_event_cursor` (
  `user_id` varchar(36) NOT NULL,
  `touched_at` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_mcp_plan_event`
--

DROP TABLE IF EXISTS `kb_mcp_plan_event`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_mcp_plan_event` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `event_id` varchar(40) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `plan_id` varchar(36) NOT NULL,
  `client_task_id` varchar(64) DEFAULT NULL,
  `plan_seq` bigint(20) DEFAULT 0,
  `event` varchar(32) NOT NULL,
  `status` varchar(32) NOT NULL,
  `payload` mediumtext DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_mcp_plan_event_event_UN` (`event_id`),
  KEY `kb_mcp_plan_event_user_IDX` (`user_id`,`id`),
  KEY `kb_mcp_plan_event_user_task_IDX` (`user_id`,`client_task_id`,`id`),
  KEY `kb_mcp_plan_event_create_time_IDX` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_system_config`
--

DROP TABLE IF EXISTS `kb_system_config`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_system_config` (
  `id` varchar(36) NOT NULL,
  `name` varchar(128) NOT NULL,
  `value` text NOT NULL,
  `is_current` tinyint(4) NOT NULL,
  `is_inject` tinyint(4) NOT NULL,
  `target_type` varchar(64) NOT NULL,
  `target_service` varchar(128) NOT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `kb_system_config_name_IDX` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_group`
--

DROP TABLE IF EXISTS `kb_u_group`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_group` (
  `id` varchar(36) NOT NULL,
  `name` varchar(120) NOT NULL,
  `description` varchar(500) NOT NULL,
  `status` varchar(30) NOT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  `deleted` tinyint(4) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_u_group_name_UN` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_group_role`
--

DROP TABLE IF EXISTS `kb_u_group_role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_group_role` (
  `id` varchar(36) NOT NULL,
  `kb_group_id` varchar(36) NOT NULL,
  `kb_role_id` varchar(36) NOT NULL,
  `scope_cluster` varchar(36) NOT NULL DEFAULT '',
  `scope_namespace` varchar(256) NOT NULL DEFAULT '',
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  `deleted` tinyint(4) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_u_group_role_UN` (`kb_role_id`,`kb_group_id`,`scope_cluster`,`scope_namespace`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_key_secret`
--

DROP TABLE IF EXISTS `kb_u_key_secret`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_key_secret` (
  `id` varchar(36) NOT NULL,
  `kb_user_id` varchar(36) NOT NULL,
  `user_source` varchar(42) NOT NULL,
  `secret` varchar(128) NOT NULL,
  `description` text NOT NULL,
  `status` varchar(30) NOT NULL,
  `expiry_date` date DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_oidc_session`
--

DROP TABLE IF EXISTS `kb_u_oidc_session`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_oidc_session` (
  `id` varchar(36) NOT NULL,
  `user_id` varchar(36) NOT NULL,
  `idp_sub` varchar(255) DEFAULT NULL,
  `idp_sid` varchar(255) DEFAULT NULL,
  `idp_id_token` text DEFAULT NULL,
  `idp_refresh_token` text DEFAULT NULL,
  `idp_access_token` text DEFAULT NULL,
  `idp_id_token_expires_at` timestamp(3) NULL DEFAULT NULL,
  `idp_refresh_expires_at` timestamp(3) NULL DEFAULT NULL,
  `created_at` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `last_refresh_at` timestamp(3) NULL DEFAULT NULL,
  `refresh_lock_until` timestamp(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `kb_u_oidc_session_user_IDX` (`user_id`),
  KEY `kb_u_oidc_session_sub_IDX` (`idp_sub`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_role`
--

DROP TABLE IF EXISTS `kb_u_role`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_role` (
  `id` varchar(36) NOT NULL,
  `name` varchar(120) NOT NULL,
  `description` varchar(500) NOT NULL,
  `scope_type` varchar(20) NOT NULL,
  `role_rules` text NOT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  `deleted` tinyint(4) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_u_role_UN` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_user`
--

DROP TABLE IF EXISTS `kb_u_user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_user` (
  `id` varchar(36) NOT NULL,
  `username` varchar(120) DEFAULT NULL,
  `full_name` varchar(120) DEFAULT NULL,
  `email` varchar(180) DEFAULT NULL,
  `source` varchar(20) NOT NULL DEFAULT 'dao',
  `password` varchar(120) DEFAULT NULL,
  `status` varchar(30) NOT NULL,
  `password_expiry_date` date DEFAULT NULL,
  `password_try_count` int(11) DEFAULT 0,
  `password_try_time` timestamp(3) NULL DEFAULT NULL,
  `user_expiry_date` date DEFAULT NULL,
  `last_login_token_id` varchar(36) DEFAULT NULL,
  `last_login_time` timestamp(3) NULL DEFAULT '1970-01-09 16:00:00.000',
  `last_login_ip` varchar(60) DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `mfa_secret` varchar(255) DEFAULT NULL,
  `mfa_bound_at` timestamp(3) NULL DEFAULT NULL,
  `mfa_recovery_codes` text DEFAULT NULL,
  `mfa_emergency_codes` text DEFAULT NULL,
  `sync_failed_todo_muted_until` timestamp(3) NULL DEFAULT NULL,
  `resource_version` bigint(20) DEFAULT 0,
  `deleted` tinyint(4) DEFAULT 0,
  `password_modify_history` text DEFAULT NULL,
  `password_lock_time` timestamp(3) NULL DEFAULT NULL,
  `password_lock_count` int(11) DEFAULT NULL,
  `terminal_theme` varchar(5000) DEFAULT NULL,
  `backup_reminder_muted_until` timestamp(3) NULL DEFAULT NULL,
  `sync_degraded_todo_muted_until` timestamp(3) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_u_username_UN` (`source`,`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Table structure for table `kb_u_user_group`
--

DROP TABLE IF EXISTS `kb_u_user_group`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `kb_u_user_group` (
  `id` varchar(36) NOT NULL,
  `kb_user_id` varchar(36) NOT NULL,
  `kb_user_source` varchar(36) NOT NULL DEFAULT 'dao',
  `kb_group_id` varchar(36) NOT NULL,
  `status` varchar(30) NOT NULL,
  `expiry_date` date DEFAULT NULL,
  `create_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `update_time` timestamp(3) NOT NULL DEFAULT current_timestamp(3),
  `resource_version` bigint(20) DEFAULT 0,
  `deleted` tinyint(4) DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `kb_u_user_group_UN` (`kb_user_id`,`kb_group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed
