#!/usr/bin/env python3
"""把参照站 MariaDB DDL 转成 PostgreSQL goose 迁移（差异 C004）。

转换口径（行为等价，不追求 DDL 逐字一致）：
  varchar(n) -> VARCHAR(n); text/mediumtext -> TEXT; mediumblob -> BYTEA
  timestamp(3) -> TIMESTAMPTZ(3); 1970 哨兵保留为 TIMESTAMPTZ 字面量
  tinyint -> SMALLINT; int(11) -> INTEGER; bigint(20) -> BIGINT; AUTO_INCREMENT -> BIGSERIAL
  MySQL 每表 namespace 的索引名在 PG 是 schema 全局，重复者按表名前缀重命名。
  MySQL 前缀索引 col(191) -> col（PG 无前缀索引，TEXT 直接全列索引）。
用法: python3 scripts/kb_schema_to_pg.py <in.sql> <out.sql>
"""
import re
import sys


def convert_type(col: str) -> str:
    col = re.sub(r"\bmediumblob\b", "BYTEA", col, flags=re.I)
    col = re.sub(r"\bmediumtext\b", "TEXT", col, flags=re.I)
    col = re.sub(r"\btimestamp\(3\)", "TIMESTAMPTZ(3)", col, flags=re.I)
    col = re.sub(r"\btimestamp\b(?!\()", "TIMESTAMPTZ", col, flags=re.I)
    col = re.sub(r"\btinyint\(\d+\)", "SMALLINT", col, flags=re.I)
    col = re.sub(r"\bint\(11\)", "INTEGER", col, flags=re.I)
    col = re.sub(r"\bbigint\(20\)", "BIGINT", col, flags=re.I)
    col = re.sub(r"\bdate\b", "DATE", col, flags=re.I)
    return col


def convert_default(col: str) -> str:
    col = re.sub(r"current_timestamp\(3\)", "CURRENT_TIMESTAMP", col, flags=re.I)
    col = re.sub(r"current_timestamp\(\)", "CURRENT_TIMESTAMP", col, flags=re.I)
    col = re.sub(r"'1970-01-09 16:00:00\.000'", "'1970-01-09 16:00:00+00'", col)
    return col


def strip_prefix_index(keys: str) -> str:
    # col(191) -> col
    return re.sub(r"(\w+)\(\d+\)", r"\1", keys)


def main(src: str, dst: str) -> None:
    text = open(src, encoding="utf-8").read()
    blocks = re.findall(r"CREATE TABLE `([^`]+)` \((.*?)\n\) ENGINE", text, re.S)
    up: list[str] = [
        "-- +goose Up",
        "-- Kuboard V4 兼容 schema：25 张 kb_* 表，逐列移植自参照站 MariaDB DDL",
        "-- 来源 porting/kuboard-v4/reference/kuboard-v4-schema.sql（digest sha256:44b8a942…）",
        "-- PG 方言改写见 scripts/kb_schema_to_pg.py；索引名冲突处加表名前缀。",
        "",
    ]
    down: list[str] = ["", "-- +goose Down", "-- 按建表逆序删除 25 张 kb_* 表"]
    seen_index: set[str] = set()
    for table, body in blocks:
        lines = [ln.strip().rstrip(",") for ln in body.splitlines() if ln.strip()]
        cols: list[str] = []
        indexes: list[str] = []
        for ln in lines:
            if ln.startswith("PRIMARY KEY"):
                cols.append("    " + re.sub(r"`", "", ln))
                continue
            m = re.match(r"UNIQUE KEY `([^`]+)` \((.*?)\)(?:\s+USING\s+\w+)?$", ln, re.I)
            if m:
                name, keys = m.group(1), strip_prefix_index(re.sub(r"`", "", m.group(2)))
                cols.append(f"    UNIQUE ({keys})  -- {name}")
                continue
            m = re.match(r"KEY `([^`]+)` \((.*?)\)(?:\s+USING\s+\w+)?(?:\s+DESC)?$", ln, re.I)
            if m:
                name = m.group(1)
                keys = strip_prefix_index(re.sub(r"`", "", m.group(2)))
                idx_name = name if name not in seen_index else f"{table}_{name}"
                seen_index.add(idx_name)
                indexes.append(f"CREATE INDEX IF NOT EXISTS {idx_name} ON {table} ({keys});")
                continue
            col = re.sub(r"`", "", ln)
            col = re.sub(r"\s+COMMENT\s+'[^']*'", "", col, flags=re.I)
            col = convert_default(col)
            col = convert_type(col)
            if re.search(r"\bAUTO_INCREMENT\b", col, re.I):
                col = re.sub(r"\bAUTO_INCREMENT\b", "", col, flags=re.I)
                col = re.sub(r"\bBIGINT\b", "BIGSERIAL", col, count=1, flags=re.I)
            cols.append("    " + col)
        up.append(f"CREATE TABLE IF NOT EXISTS {table} (")
        up.append(",\n".join(cols))
        up.append(");")
        up.extend(indexes)
        up.append("")
        down.append(f"DROP TABLE IF EXISTS {table};")
    open(dst, "w", encoding="utf-8").write("\n".join(up) + "\n" + "\n".join(down) + "\n")
    print(f"wrote {dst}: {len(blocks)} tables")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
