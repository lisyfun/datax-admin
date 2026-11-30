package models

import (
	"database/sql"
	"datax-admin/config"
	"datax-admin/utils/logger"
	"fmt"

	"gorm.io/gorm"
)

// explicitIDTables 列出默认数据初始化时使用显式主键写入的表。
// PostgreSQL 在显式写入主键时不会推进关联序列，后续自增插入会与已有主键冲突
// （例如 fresh 初始化后创建用户触发 users_pkey 重复）。初始化完成后需要把
// 这些表的序列推进到 MAX(id)。
var explicitIDTables = []string{"users", "permissions"}

// isPostgresDialect 判断数据库类型是否使用 PostgreSQL 风格的序列。
func isPostgresDialect(dbType string) bool {
	switch dbType {
	case "postgres", "postgresql", "gaussdb":
		return true
	default:
		return false
	}
}

// buildSequenceSyncSQL 生成把序列推进到 MAX(id) 的 SQL。
// pg_get_serial_sequence 兼容 schema/序列名差异；COALESCE 处理空表。
// 该语句只调整序列，不修改表数据，且可重复执行。
func buildSequenceSyncSQL(table string) string {
	return fmt.Sprintf(
		"SELECT setval(pg_get_serial_sequence('%s', 'id'), COALESCE(MAX(id), 1)) FROM %s",
		table, table,
	)
}

// syncExplicitIDSequences 把显式 ID 表的自增序列推进到 MAX(id)。
//
// 仅 PostgreSQL/GaussDB 需要；MySQL 的 AUTO_INCREMENT 会在显式插入时自动抬高，
// 无需处理，也不应执行无意义的 SQL。表或关联序列不存在时安全跳过并记录日志，
// 整个操作幂等、可重复执行，且不覆盖任何已有数据。
func syncExplicitIDSequences(db *gorm.DB) error {
	dbType := config.GlobalConfig.Database.Type
	if dbType == "" {
		dbType = "mysql"
	}
	if !isPostgresDialect(dbType) {
		logger.Info("数据库类型 %s 无需同步自增序列，跳过", dbType)
		return nil
	}

	var firstErr error
	for _, table := range explicitIDTables {
		if !db.Migrator().HasTable(table) {
			logger.Info("自增序列同步跳过：表 %s 不存在", table)
			continue
		}

		// 没有关联序列（例如非 serial/bigserial 主键）时 pg_get_serial_sequence 返回 NULL。
		var seqName sql.NullString
		if err := db.Raw("SELECT pg_get_serial_sequence(?, 'id')", table).Scan(&seqName).Error; err != nil {
			logger.Error("查询表 %s 的自增序列失败，跳过: %v", table, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if !seqName.Valid || seqName.String == "" {
			logger.Info("自增序列同步跳过：表 %s 没有关联序列", table)
			continue
		}

		if err := db.Exec(buildSequenceSyncSQL(table)).Error; err != nil {
			logger.Error("同步表 %s 的自增序列失败: %v", table, err)
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		logger.Info("已同步表 %s 的自增序列到 MAX(id)", table)
	}
	return firstErr
}
