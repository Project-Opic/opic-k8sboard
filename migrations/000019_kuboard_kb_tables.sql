-- +goose Up
-- Kuboard V4 兼容 schema：25 张 kb_* 表，逐列移植自参照站 MariaDB DDL
-- 来源 porting/kuboard-v4/reference/kuboard-v4-schema.sql（digest sha256:44b8a942…）
-- PG 方言改写见 scripts/kb_schema_to_pg.py；索引名冲突处加表名前缀。

CREATE TABLE IF NOT EXISTS kb_audit_event_202612 (
    id varchar(36) NOT NULL,
    request_id varchar(36) NOT NULL,
    app_name varchar(42) NOT NULL,
    host_name varchar(128) DEFAULT NULL,
    user_id varchar(36) DEFAULT NULL,
    user_name varchar(120) DEFAULT NULL,
    user_agent varchar(512) DEFAULT NULL,
    user_source varchar(10) DEFAULT NULL,
    remote_ip varchar(40) DEFAULT NULL,
    verb varchar(64) DEFAULT NULL,
    method varchar(64) DEFAULT NULL,
    scope_type varchar(10) DEFAULT NULL,
    api_group varchar(128) DEFAULT NULL,
    resource varchar(64) DEFAULT NULL,
    cluster_id varchar(36) DEFAULT NULL,
    namespace varchar(64) DEFAULT NULL,
    instance text DEFAULT NULL,
    req_body BYTEA DEFAULT NULL,
    resp_body BYTEA DEFAULT NULL,
    request_uri text DEFAULT NULL,
    status INTEGER DEFAULT NULL,
    req_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    resp_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    duration BIGINT DEFAULT NULL,
    uid varchar(36) DEFAULT NULL,
    client_kind varchar(32) DEFAULT NULL,
    client_name varchar(64) DEFAULT NULL,
    client_version varchar(64) DEFAULT NULL,
    session_id varchar(64) DEFAULT NULL,
    access_key_id varchar(64) DEFAULT NULL,
    session_id_origin varchar(128) DEFAULT NULL,
    plan_id varchar(64) DEFAULT NULL,
    plan_step_id varchar(64) DEFAULT NULL,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_audit_event_req_id_IDX ON kb_audit_event_202612 (request_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_user_id_IDX ON kb_audit_event_202612 (user_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_user_name_IDX ON kb_audit_event_202612 (user_name);
CREATE INDEX IF NOT EXISTS kb_audit_event_verb_IDX ON kb_audit_event_202612 (verb);
CREATE INDEX IF NOT EXISTS kb_audit_event_scope_type_IDX ON kb_audit_event_202612 (scope_type);
CREATE INDEX IF NOT EXISTS kb_audit_event_api_group_IDX ON kb_audit_event_202612 (api_group);
CREATE INDEX IF NOT EXISTS kb_audit_event_resource_IDX ON kb_audit_event_202612 (resource);
CREATE INDEX IF NOT EXISTS kb_audit_event_cluster_id_IDX ON kb_audit_event_202612 (cluster_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_namespace_IDX ON kb_audit_event_202612 (namespace);
CREATE INDEX IF NOT EXISTS kb_audit_event_instance_IDX ON kb_audit_event_202612 (instance);
CREATE INDEX IF NOT EXISTS kb_audit_event_status_IDX ON kb_audit_event_202612 (status);
CREATE INDEX IF NOT EXISTS kb_audit_event_req_time_IDX ON kb_audit_event_202612 (req_time);
CREATE INDEX IF NOT EXISTS kb_audit_event_access_key_id_IDX ON kb_audit_event_202612 (access_key_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_session_id_IDX ON kb_audit_event_202612 (session_id);

CREATE TABLE IF NOT EXISTS kb_audit_event_202701 (
    id varchar(36) NOT NULL,
    request_id varchar(36) NOT NULL,
    app_name varchar(42) NOT NULL,
    host_name varchar(128) DEFAULT NULL,
    user_id varchar(36) DEFAULT NULL,
    user_name varchar(120) DEFAULT NULL,
    user_agent varchar(512) DEFAULT NULL,
    user_source varchar(10) DEFAULT NULL,
    remote_ip varchar(40) DEFAULT NULL,
    verb varchar(64) DEFAULT NULL,
    method varchar(64) DEFAULT NULL,
    scope_type varchar(10) DEFAULT NULL,
    api_group varchar(128) DEFAULT NULL,
    resource varchar(64) DEFAULT NULL,
    cluster_id varchar(36) DEFAULT NULL,
    namespace varchar(64) DEFAULT NULL,
    instance text DEFAULT NULL,
    req_body BYTEA DEFAULT NULL,
    resp_body BYTEA DEFAULT NULL,
    request_uri text DEFAULT NULL,
    status INTEGER DEFAULT NULL,
    req_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    resp_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    duration BIGINT DEFAULT NULL,
    uid varchar(36) DEFAULT NULL,
    client_kind varchar(32) DEFAULT NULL,
    client_name varchar(64) DEFAULT NULL,
    client_version varchar(64) DEFAULT NULL,
    session_id varchar(64) DEFAULT NULL,
    access_key_id varchar(64) DEFAULT NULL,
    session_id_origin varchar(128) DEFAULT NULL,
    plan_id varchar(64) DEFAULT NULL,
    plan_step_id varchar(64) DEFAULT NULL,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_req_id_IDX ON kb_audit_event_202701 (request_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_user_id_IDX ON kb_audit_event_202701 (user_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_user_name_IDX ON kb_audit_event_202701 (user_name);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_verb_IDX ON kb_audit_event_202701 (verb);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_scope_type_IDX ON kb_audit_event_202701 (scope_type);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_api_group_IDX ON kb_audit_event_202701 (api_group);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_resource_IDX ON kb_audit_event_202701 (resource);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_cluster_id_IDX ON kb_audit_event_202701 (cluster_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_namespace_IDX ON kb_audit_event_202701 (namespace);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_instance_IDX ON kb_audit_event_202701 (instance);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_status_IDX ON kb_audit_event_202701 (status);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_req_time_IDX ON kb_audit_event_202701 (req_time);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_access_key_id_IDX ON kb_audit_event_202701 (access_key_id);
CREATE INDEX IF NOT EXISTS kb_audit_event_202701_kb_audit_event_session_id_IDX ON kb_audit_event_202701 (session_id);

CREATE TABLE IF NOT EXISTS kb_backup_record (
    id varchar(36) NOT NULL,
    export_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    user_id varchar(36) DEFAULT NULL,
    user_name varchar(120) DEFAULT NULL,
    sections varchar(1000) DEFAULT NULL,
    include_sensitive SMALLINT DEFAULT 0,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_backup_record_export_time_IDX ON kb_backup_record (export_time);

CREATE TABLE IF NOT EXISTS kb_cluster (
    id varchar(36) NOT NULL,
    name varchar(120) NOT NULL,
    description varchar(1024) DEFAULT NULL,
    import_type varchar(24) NOT NULL,
    import_secret_info text NOT NULL,
    import_status varchar(42) DEFAULT NULL,
    api_server_url varchar(512) NOT NULL,
    api_server_skip_verify_hostname SMALLINT NOT NULL DEFAULT 0,
    api_server_reverse_port INTEGER DEFAULT NULL,
    cache_k8s_version varchar(1024) DEFAULT NULL,
    cache_last_update_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    cache_health_status varchar(42) DEFAULT 'unknown',
    cache_health_status_reason TEXT DEFAULT NULL,
    cache_health_status_last_check_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted SMALLINT DEFAULT 0,
    resource_version BIGINT DEFAULT 0,
    proxy_url varchar(300) DEFAULT NULL,
    time_zone varchar(60) DEFAULT NULL,
    service_node_port_range varchar(32) DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE (name)  -- cluster_UN
);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_cache_health ON kb_cluster (cache_health_status);

CREATE TABLE IF NOT EXISTS kb_cluster_sync_data (
    id varchar(64) NOT NULL,
    cluster_id varchar(36) NOT NULL,
    cluster_sync_task_id varchar(128) NOT NULL,
    full_sync_batch_id varchar(36) DEFAULT NULL,
    k8s_uid varchar(36) NOT NULL,
    k8s_api_group varchar(128) NOT NULL,
    k8s_api_version varchar(512) NOT NULL,
    k8s_kind varchar(128) NOT NULL,
    k8s_resource_name varchar(128) NOT NULL,
    k8s_namespace varchar(128) DEFAULT NULL,
    cluster_id_and_k8s_namespace varchar(128) NOT NULL,
    k8s_name varchar(253) NOT NULL,
    k8s_resource_version varchar(48) DEFAULT NULL,
    k8s_owner_uid_1 varchar(253) DEFAULT NULL,
    k8s_owner_uid_2 varchar(36) DEFAULT NULL,
    k8s_owner_uid_3 varchar(36) DEFAULT NULL,
    k8s_object_content TEXT DEFAULT NULL,
    k8s_creation_timestamp TIMESTAMPTZ(3) NULL DEFAULT NULL,
    column_1 varchar(253) DEFAULT NULL,
    column_2 varchar(128) DEFAULT NULL,
    column_3 varchar(128) DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    delete_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    health_value SMALLINT DEFAULT 0,
    request_cpu_milli BIGINT DEFAULT NULL,
    request_memory_byte BIGINT DEFAULT NULL,
    k8s_resource_version_num BIGINT DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE (k8s_uid,cluster_id)  -- kb_cluster_sync_data_k8s_uid_UN
);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_k8s_name_IDX ON kb_cluster_sync_data (k8s_name);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_creation_time ON kb_cluster_sync_data (k8s_creation_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_events_2 ON kb_cluster_sync_data (k8s_api_group,k8s_resource_name,cluster_id_and_k8s_namespace,k8s_owner_uid_1);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_health_value_IDX ON kb_cluster_sync_data (health_value);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_list_order ON kb_cluster_sync_data (cluster_id,k8s_api_group,k8s_resource_name,k8s_namespace,k8s_name,health_value);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_request ON kb_cluster_sync_data (cluster_id,k8s_api_group,k8s_resource_name,column_1,request_cpu_milli,request_memory_byte);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_task_batch_rv ON kb_cluster_sync_data (cluster_sync_task_id,full_sync_batch_id,k8s_resource_version_num);

CREATE TABLE IF NOT EXISTS kb_cluster_sync_data_deleted (
    id varchar(64) NOT NULL,
    cluster_id varchar(36) NOT NULL,
    cluster_sync_task_id varchar(128) NOT NULL,
    full_sync_batch_id varchar(36) DEFAULT NULL,
    k8s_uid varchar(36) NOT NULL,
    k8s_api_group varchar(128) NOT NULL,
    k8s_api_version varchar(512) NOT NULL,
    k8s_kind varchar(128) NOT NULL,
    k8s_resource_name varchar(128) NOT NULL,
    k8s_namespace varchar(128) DEFAULT NULL,
    cluster_id_and_k8s_namespace varchar(128) NOT NULL,
    k8s_name varchar(253) NOT NULL,
    k8s_resource_version varchar(48) DEFAULT NULL,
    k8s_owner_uid_1 varchar(253) DEFAULT NULL,
    k8s_owner_uid_2 varchar(36) DEFAULT NULL,
    k8s_owner_uid_3 varchar(36) DEFAULT NULL,
    k8s_object_content TEXT DEFAULT NULL,
    k8s_creation_timestamp TIMESTAMPTZ(3) NULL DEFAULT NULL,
    column_1 varchar(253) DEFAULT NULL,
    column_2 varchar(128) DEFAULT NULL,
    column_3 varchar(128) DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    delete_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    health_value SMALLINT DEFAULT 0,
    request_cpu_milli BIGINT DEFAULT NULL,
    request_memory_byte BIGINT DEFAULT NULL,
    k8s_resource_version_num BIGINT DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE (k8s_uid,cluster_id)  -- kb_cluster_sync_data_k8s_uid_UN
);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_cluster_id_IDX ON kb_cluster_sync_data_deleted (cluster_id);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_k8s_xxx_IDX ON kb_cluster_sync_data_deleted (k8s_uid,k8s_api_version,k8s_kind);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_deleted_kb_cluster_sync_data_k8s_name_IDX ON kb_cluster_sync_data_deleted (k8s_name);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_deleted_idx_kb_cluster_sync_data_creation_time ON kb_cluster_sync_data_deleted (k8s_creation_timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_task_id ON kb_cluster_sync_data_deleted (cluster_sync_task_id);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_namespace ON kb_cluster_sync_data_deleted (cluster_id_and_k8s_namespace);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_deleted_idx_kb_cluster_sync_data_events_2 ON kb_cluster_sync_data_deleted (k8s_api_group,k8s_resource_name,cluster_id_and_k8s_namespace,k8s_owner_uid_1);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_delete_time ON kb_cluster_sync_data_deleted (delete_time);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_data_deleted_health_value_IDX ON kb_cluster_sync_data_deleted (health_value);
CREATE INDEX IF NOT EXISTS idx_kb_cluster_sync_data_list_order_deleted ON kb_cluster_sync_data_deleted (cluster_id,k8s_api_group,k8s_resource_name,k8s_namespace,k8s_name,health_value);

CREATE TABLE IF NOT EXISTS kb_cluster_sync_task (
    id varchar(128) NOT NULL,
    cluster_id varchar(36) NOT NULL,
    k8s_api_group varchar(128) NOT NULL,
    k8s_api_version varchar(512) NOT NULL,
    k8s_kind varchar(128) NOT NULL,
    k8s_resource_name varchar(128) NOT NULL,
    k8s_resource_version varchar(128) DEFAULT NULL,
    object_count BIGINT DEFAULT 0,
    full_sync_status varchar(36) NOT NULL,
    full_sync_start_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    full_sync_end_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    incremental_sync_status varchar(36) DEFAULT NULL,
    incremental_sync_start_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    incremental_sync_end_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    incremental_sync_cycle_count BIGINT DEFAULT 0,
    incremental_sync_owner varchar(128) DEFAULT NULL,
    incremental_resume_attempts INTEGER DEFAULT 0,
    sync_degraded SMALLINT DEFAULT 0,
    sync_degraded_since TIMESTAMPTZ(3) NULL DEFAULT NULL,
    sync_degraded_reason varchar(64) DEFAULT NULL,
    sync_degraded_evidence TEXT DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (cluster_id,k8s_api_version,k8s_resource_name)  -- kb_cluster_sync_task_UN
);

CREATE TABLE IF NOT EXISTS kb_cluster_sync_task_log (
    id varchar(36) NOT NULL,
    cluster_sync_task_id varchar(128) NOT NULL,
    sync_type varchar(36) NOT NULL,
    request_url varchar(512) DEFAULT NULL,
    response_code INTEGER DEFAULT NULL,
    response text DEFAULT NULL,
    exception_message text DEFAULT NULL,
    exception_stack text DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_cluster_sync_task_log_task_id_IDX ON kb_cluster_sync_task_log (cluster_sync_task_id);

CREATE TABLE IF NOT EXISTS kb_ddl_history (
    id varchar(36) NOT NULL,
    script_name varchar(191) NOT NULL,
    phase varchar(16) NOT NULL,
    sql_mode varchar(16) NOT NULL,
    checksum varchar(64) NOT NULL,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE (script_name)  -- kb_ddl_history_script_UN
);

CREATE TABLE IF NOT EXISTS kb_helm_chart_repo (
    id varchar(36) NOT NULL,
    name varchar(128) NOT NULL,
    url varchar(512) NOT NULL,
    username varchar(128) DEFAULT NULL,
    password varchar(256) DEFAULT NULL,
    insecure_skip_tls_verify SMALLINT DEFAULT 0,
    pass_credentials_all SMALLINT DEFAULT 0,
    status varchar(36) DEFAULT 'pending',
    last_update_time TIMESTAMPTZ(3) NULL DEFAULT CURRENT_TIMESTAMP,
    last_error text DEFAULT NULL,
    chart_count INTEGER DEFAULT 0,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (name)  -- kb_helm_chart_repo_UN
);

CREATE TABLE IF NOT EXISTS kb_instance_runtime (
    id varchar(36) NOT NULL,
    owner_id varchar(64) NOT NULL,
    owner_host varchar(256) NOT NULL,
    started_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    heartbeat_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS kb_jwt_blacklist (
    jti varchar(36) NOT NULL,
    user_id varchar(36) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (jti)
);
CREATE INDEX IF NOT EXISTS kb_jwt_blacklist_user_id_IDX ON kb_jwt_blacklist (user_id);
CREATE INDEX IF NOT EXISTS kb_jwt_blacklist_expires_at_IDX ON kb_jwt_blacklist (expires_at);

CREATE TABLE IF NOT EXISTS kb_license (
    id varchar(36) NOT NULL,
    name varchar(128) NOT NULL,
    content text NOT NULL,
    sign_data text NOT NULL,
    valid_until DATE NOT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (name)  -- kb_license_name_UN
);

CREATE TABLE IF NOT EXISTS kb_mcp_change_plan (
    id varchar(36) NOT NULL,
    user_id varchar(36) NOT NULL,
    agent_session_id varchar(64) DEFAULT NULL,
    client_name varchar(64) DEFAULT NULL,
    description varchar(512) NOT NULL DEFAULT '',
    status varchar(32) NOT NULL,
    danger_level varchar(16) DEFAULT NULL,
    approval_token varchar(64) DEFAULT NULL,
    approver_user_id varchar(36) DEFAULT NULL,
    approved_at TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    apply_started_at TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    apply_finished_at TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    current_step_id varchar(64) DEFAULT NULL,
    client_task_id varchar(64) DEFAULT NULL,
    task_title varchar(256) DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (approval_token)  -- kb_mcp_change_plan_token_UN
);
CREATE INDEX IF NOT EXISTS kb_mcp_change_plan_task_IDX ON kb_mcp_change_plan (user_id,client_task_id,status);
CREATE INDEX IF NOT EXISTS kb_mcp_change_plan_user_status_IDX ON kb_mcp_change_plan (user_id,status);
CREATE INDEX IF NOT EXISTS kb_mcp_change_plan_expires_IDX ON kb_mcp_change_plan (expires_at);
CREATE INDEX IF NOT EXISTS kb_mcp_change_plan_user_status_ctime_IDX ON kb_mcp_change_plan (user_id,status,create_time);

CREATE TABLE IF NOT EXISTS kb_mcp_change_plan_step (
    id varchar(64) NOT NULL,
    plan_id varchar(36) NOT NULL,
    seq INTEGER NOT NULL,
    tool_name varchar(64) NOT NULL,
    description varchar(512) NOT NULL DEFAULT '',
    cluster_id varchar(36) DEFAULT NULL,
    namespace varchar(128) DEFAULT NULL,
    resource varchar(256) DEFAULT NULL,
    danger_level varchar(16) DEFAULT NULL,
    approved SMALLINT DEFAULT 1,
    status varchar(32) NOT NULL,
    args_json TEXT DEFAULT NULL,
    before_obj_json TEXT DEFAULT NULL,
    after_obj_json TEXT DEFAULT NULL,
    dry_run_status_code INTEGER DEFAULT NULL,
    dry_run_resp_body TEXT DEFAULT NULL,
    dry_run_unsupported SMALLINT DEFAULT 0,
    apply_status_code INTEGER DEFAULT NULL,
    apply_resp_body TEXT DEFAULT NULL,
    error_message varchar(1024) DEFAULT NULL,
    dry_run_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    applied_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_mcp_change_plan_step_plan_IDX ON kb_mcp_change_plan_step (plan_id);

CREATE TABLE IF NOT EXISTS kb_mcp_event_cursor (
    user_id varchar(36) NOT NULL,
    touched_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id)
);

CREATE TABLE IF NOT EXISTS kb_mcp_plan_event (
    id BIGSERIAL NOT NULL ,
    event_id varchar(40) NOT NULL,
    user_id varchar(36) NOT NULL,
    plan_id varchar(36) NOT NULL,
    client_task_id varchar(64) DEFAULT NULL,
    plan_seq BIGINT DEFAULT 0,
    event varchar(32) NOT NULL,
    status varchar(32) NOT NULL,
    payload TEXT DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE (event_id)  -- kb_mcp_plan_event_event_UN
);
CREATE INDEX IF NOT EXISTS kb_mcp_plan_event_user_IDX ON kb_mcp_plan_event (user_id,id);
CREATE INDEX IF NOT EXISTS kb_mcp_plan_event_user_task_IDX ON kb_mcp_plan_event (user_id,client_task_id,id);
CREATE INDEX IF NOT EXISTS kb_mcp_plan_event_create_time_IDX ON kb_mcp_plan_event (create_time);

CREATE TABLE IF NOT EXISTS kb_system_config (
    id varchar(36) NOT NULL,
    name varchar(128) NOT NULL,
    value text NOT NULL,
    is_current SMALLINT NOT NULL,
    is_inject SMALLINT NOT NULL,
    target_type varchar(64) NOT NULL,
    target_service varchar(128) NOT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_system_config_name_IDX ON kb_system_config (name);

CREATE TABLE IF NOT EXISTS kb_u_group (
    id varchar(36) NOT NULL,
    name varchar(120) NOT NULL,
    description varchar(500) NOT NULL,
    status varchar(30) NOT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    deleted SMALLINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (name)  -- kb_u_group_name_UN
);

CREATE TABLE IF NOT EXISTS kb_u_group_role (
    id varchar(36) NOT NULL,
    kb_group_id varchar(36) NOT NULL,
    kb_role_id varchar(36) NOT NULL,
    scope_cluster varchar(36) NOT NULL DEFAULT '',
    scope_namespace varchar(256) NOT NULL DEFAULT '',
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    deleted SMALLINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (kb_role_id,kb_group_id,scope_cluster,scope_namespace)  -- kb_u_group_role_UN
);

CREATE TABLE IF NOT EXISTS kb_u_key_secret (
    id varchar(36) NOT NULL,
    kb_user_id varchar(36) NOT NULL,
    user_source varchar(42) NOT NULL,
    secret varchar(128) NOT NULL,
    description text NOT NULL,
    status varchar(30) NOT NULL,
    expiry_date DATE DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    PRIMARY KEY (id)
);

CREATE TABLE IF NOT EXISTS kb_u_oidc_session (
    id varchar(36) NOT NULL,
    user_id varchar(36) NOT NULL,
    idp_sub varchar(255) DEFAULT NULL,
    idp_sid varchar(255) DEFAULT NULL,
    idp_id_token text DEFAULT NULL,
    idp_refresh_token text DEFAULT NULL,
    idp_access_token text DEFAULT NULL,
    idp_id_token_expires_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    idp_refresh_expires_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    created_at TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_refresh_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    refresh_lock_until TIMESTAMPTZ(3) NULL DEFAULT NULL,
    PRIMARY KEY (id)
);
CREATE INDEX IF NOT EXISTS kb_u_oidc_session_user_IDX ON kb_u_oidc_session (user_id);
CREATE INDEX IF NOT EXISTS kb_u_oidc_session_sub_IDX ON kb_u_oidc_session (idp_sub);

CREATE TABLE IF NOT EXISTS kb_u_role (
    id varchar(36) NOT NULL,
    name varchar(120) NOT NULL,
    description varchar(500) NOT NULL,
    scope_type varchar(20) NOT NULL,
    role_rules text NOT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    deleted SMALLINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (name)  -- kb_u_role_UN
);

CREATE TABLE IF NOT EXISTS kb_u_user (
    id varchar(36) NOT NULL,
    username varchar(120) DEFAULT NULL,
    full_name varchar(120) DEFAULT NULL,
    email varchar(180) DEFAULT NULL,
    source varchar(20) NOT NULL DEFAULT 'dao',
    password varchar(120) DEFAULT NULL,
    status varchar(30) NOT NULL,
    password_expiry_date DATE DEFAULT NULL,
    password_try_count INTEGER DEFAULT 0,
    password_try_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    user_expiry_date DATE DEFAULT NULL,
    last_login_token_id varchar(36) DEFAULT NULL,
    last_login_time TIMESTAMPTZ(3) NULL DEFAULT '1970-01-09 16:00:00+00',
    last_login_ip varchar(60) DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    mfa_secret varchar(255) DEFAULT NULL,
    mfa_bound_at TIMESTAMPTZ(3) NULL DEFAULT NULL,
    mfa_recovery_codes text DEFAULT NULL,
    mfa_emergency_codes text DEFAULT NULL,
    sync_failed_todo_muted_until TIMESTAMPTZ(3) NULL DEFAULT NULL,
    resource_version BIGINT DEFAULT 0,
    deleted SMALLINT DEFAULT 0,
    password_modify_history text DEFAULT NULL,
    password_lock_time TIMESTAMPTZ(3) NULL DEFAULT NULL,
    password_lock_count INTEGER DEFAULT NULL,
    terminal_theme varchar(5000) DEFAULT NULL,
    backup_reminder_muted_until TIMESTAMPTZ(3) NULL DEFAULT NULL,
    sync_degraded_todo_muted_until TIMESTAMPTZ(3) NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE (source,username)  -- kb_u_username_UN
);

CREATE TABLE IF NOT EXISTS kb_u_user_group (
    id varchar(36) NOT NULL,
    kb_user_id varchar(36) NOT NULL,
    kb_user_source varchar(36) NOT NULL DEFAULT 'dao',
    kb_group_id varchar(36) NOT NULL,
    status varchar(30) NOT NULL,
    expiry_date DATE DEFAULT NULL,
    create_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resource_version BIGINT DEFAULT 0,
    deleted SMALLINT DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE (kb_user_id,kb_group_id)  -- kb_u_user_group_UN
);


-- +goose Down
-- 按建表逆序删除 25 张 kb_* 表
DROP TABLE IF EXISTS kb_audit_event_202612;
DROP TABLE IF EXISTS kb_audit_event_202701;
DROP TABLE IF EXISTS kb_backup_record;
DROP TABLE IF EXISTS kb_cluster;
DROP TABLE IF EXISTS kb_cluster_sync_data;
DROP TABLE IF EXISTS kb_cluster_sync_data_deleted;
DROP TABLE IF EXISTS kb_cluster_sync_task;
DROP TABLE IF EXISTS kb_cluster_sync_task_log;
DROP TABLE IF EXISTS kb_ddl_history;
DROP TABLE IF EXISTS kb_helm_chart_repo;
DROP TABLE IF EXISTS kb_instance_runtime;
DROP TABLE IF EXISTS kb_jwt_blacklist;
DROP TABLE IF EXISTS kb_license;
DROP TABLE IF EXISTS kb_mcp_change_plan;
DROP TABLE IF EXISTS kb_mcp_change_plan_step;
DROP TABLE IF EXISTS kb_mcp_event_cursor;
DROP TABLE IF EXISTS kb_mcp_plan_event;
DROP TABLE IF EXISTS kb_system_config;
DROP TABLE IF EXISTS kb_u_group;
DROP TABLE IF EXISTS kb_u_group_role;
DROP TABLE IF EXISTS kb_u_key_secret;
DROP TABLE IF EXISTS kb_u_oidc_session;
DROP TABLE IF EXISTS kb_u_role;
DROP TABLE IF EXISTS kb_u_user;
DROP TABLE IF EXISTS kb_u_user_group;
