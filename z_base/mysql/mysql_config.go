package mysql

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"gorm.io/gorm"
)

var (
	db   *gorm.DB
	once sync.Once
)

// MysqlConfig 配置结构
type MysqlConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	User         string `json:"user"`
	Password     string `json:"password"`
	Database     string `json:"database"`
	MaxIdleConns int    `json:"max_idle_conns"` // 最大空闲连接
	MaxOpenConns int    `json:"max_open_conns"` // 最大打开连接
	MaxLifetime  int    `json:"max_lifetime"`   // 连接最大存活时间(秒)
}

var mysqlConfig unsafe.Pointer

func SetMysqlConfig(c *MysqlConfig) {
	atomic.StorePointer(&mysqlConfig, unsafe.Pointer(c))
}

func GetMysqlConfig() *MysqlConfig {
	return (*MysqlConfig)(atomic.LoadPointer(&mysqlConfig))
}
