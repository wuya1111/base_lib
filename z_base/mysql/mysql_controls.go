package mysql

import (
	"context"
	"log"

	"gorm.io/gorm"
)

// 使用教程

/*------------------------------------ 通用 CRUD 操作 ------------------------------------*/

// Create 插入记录
func Create[T any](ctx context.Context, value *T) error {
	return GetDB(ctx).Create(value).Error
}

// GetByID 根据 ID 查询单条记录
func GetByID[T any](ctx context.Context, id interface{}) (*T, error) {
	var dest T
	err := GetDB(ctx).First(&dest, id).Error
	if err != nil {
		return nil, err
	}
	return &dest, nil
}

// FindList 简单列表查询
func FindList[T any](ctx context.Context, query interface{}, args ...interface{}) ([]*T, error) {
	var list []*T
	err := GetDB(ctx).Where(query, args...).Find(&list).Error
	return list, err
}

// UpdateById 根据 ID 更新非零值字段
func UpdateById[T any](ctx context.Context, id interface{}, data interface{}) error {
	// data 可以是 map[string]interface{} 或 struct
	return GetDB(ctx).Model(new(T)).Where("id = ?", id).Updates(data).Error
}

// DeleteById 根据 ID 删除记录
func DeleteById[T any](ctx context.Context, id interface{}) error {
	return GetDB(ctx).Delete(new(T), id).Error
}

// PageResult 分页返回结果容器
type PageResult[T any] struct {
	List     []*T  `json:"list"`     // 数据列表
	Total    int64 `json:"total"`    // 总记录数
	Page     int   `json:"page"`     // 当前页码
	PageSize int   `json:"pageSize"` // 每页条数
}

// Count 获取符合条件的记录总数
func Count[T any](ctx context.Context, query interface{}, args ...interface{}) (int64, error) {
	var count int64
	// 使用 Model(new(T)) 是为了让 GORM 知道查询哪张表
	err := GetDB(ctx).Model(new(T)).Where(query, args...).Count(&count).Error
	if err != nil {
		log.Printf("[MySQL Error] Count failed: %v", err)
		return 0, err
	}
	return count, nil
}

// FindPage 分页查询
// page: 页码 (从1开始)
// pageSize: 每页数量
// order: 排序规则 (例如 "id DESC" 或 "created_at ASC")
// query: 查询条件 (如 "name = ?" 或 map)
func FindPage[T any](ctx context.Context, page, pageSize int, order string, query interface{}, args ...interface{}) (*PageResult[T], error) {
	var list []*T
	var total int64

	// 1. 自动校准参数
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	// 2. 获取 DB 对象
	db := GetDB(ctx).Model(new(T)).Where(query, args...)

	// 3. 并行或顺序获取总数 (只有获取总数后才能计算总页数)
	if err := db.Count(&total).Error; err != nil {
		log.Printf("[MySQL Error] FindPage Count failed: %v", err)
		return nil, err
	}

	// 4. 如果总数为0，直接返回空结果，没必要继续查列表
	if total == 0 {
		return &PageResult[T]{
			List:     []*T{},
			Total:    0,
			Page:     page,
			PageSize: pageSize,
		}, nil
	}

	// 5. 执行分页查询
	offset := (page - 1) * pageSize
	err := db.Order(order).Limit(pageSize).Offset(offset).Find(&list).Error
	if err != nil {
		log.Printf("[MySQL Error] FindPage List failed: %v", err)
		return nil, err
	}

	return &PageResult[T]{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

/*------------------------------------ 原生 SQL 操作 ------------------------------------*/

// QueryRaw 原生 SQL 查询多行 (返回切片)
// 使用示例: users, err := mysql.QueryRaw[User](ctx, "SELECT * FROM users WHERE age > ? AND status = ?", 18, "active")
func QueryRaw[T any](ctx context.Context, sql string, args ...interface{}) ([]*T, error) {
	var list []*T
	err := GetDB(ctx).Raw(sql, args...).Scan(&list).Error
	if err != nil {
		log.Printf("[MySQL Error] QueryRaw failed | SQL: %s | Args: %v | Err: %v", sql, args, err)
		return nil, err
	}
	return list, err
}

// QueryRawFirst 原生 SQL 查询单行
// 使用示例: user, err := mysql.QueryRawFirst[User](ctx, "SELECT id, username FROM users WHERE id = ?", 1)
func QueryRawFirst[T any](ctx context.Context, sql string, args ...interface{}) (*T, error) {
	var dest T
	// 使用 Scan 将结果映射到结构体
	result := GetDB(ctx).Raw(sql, args...).Scan(&dest)
	if result.Error != nil {
		log.Printf("[MySQL Error] QueryRawFirst failed | SQL: %s | Err: %v", sql, result.Error)
		return nil, result.Error
	}
	// 如果没有查询到数据
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &dest, nil
}

// ExecRaw 执行原生 SQL (用于 UPDATE, DELETE, INSERT 或 DDL 语句)
// 返回受影响的行数
func ExecRaw(ctx context.Context, sql string, args ...interface{}) (int64, error) {
	result := GetDB(ctx).Exec(sql, args...)
	if result.Error != nil {
		log.Printf("[MySQL Error] ExecRaw failed | SQL: %s | Err: %v", sql, result.Error)
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

/*------------------------------------ 事务支持 ------------------------------------*/

// Transaction 事务包装器
func Transaction(fn func(tx *gorm.DB) error) error {
	return db.Transaction(fn)
}
