package mysql

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/base_lib/base_lib/z_base/file"
	"github.com/base_lib/base_lib/z_base/ljlog"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接
func InitDB(my_config_path string) {
	// cfg *MysqlConfig

	var cfg MysqlConfig

	if err := file.ReadConfigFile(&cfg, my_config_path); err != nil {
		ljlog.LogError("mysql", fmt.Sprintf("mysql 读取配置文件失败：%s", err))
		return
	}
	SetMysqlConfig(&cfg)

	once.Do(func() {
		// DSN: user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

		// 配置日志输出：方便排查慢查询
		newLogger := logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
			logger.Config{
				SlowThreshold:             200 * time.Millisecond, // 慢查询阈值
				LogLevel:                  logger.Warn,            // 生产建议Warn，开发环境用Info
				IgnoreRecordNotFoundError: true,                   // 忽略ErrRecordNotFound日志
				Colorful:                  true,                   // 彩色打印
			},
		)

		var err error
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: newLogger,
		})

		if err != nil {
			ljlog.LogError("mysql", fmt.Sprintf("mysql 连接失败%s", err))
		}

		// 配置连接池
		sqlDB, _ := db.DB()
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
		sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetime) * time.Second)

		ljlog.LogError("mysql", fmt.Sprintf("MySQL 初始化成功: %s:%d/%s", cfg.Host, cfg.Port, cfg.Database))
	})
}

// GetDB 获取原始 DB 对象以便进行复杂查询
func GetDB(ctx context.Context) *gorm.DB {
	return db.WithContext(ctx)
}
