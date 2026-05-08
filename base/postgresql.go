package base

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/lib/pq"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
	"log"
	"reflect"
	"sync"
)

var (
	PostgresqlDB *sql.DB
	once         sync.Once // 确保初始化只执行一次
)

type PostgresqlStarter struct {
	infra.BaseStarter
}
type postgresqlDBConfig struct {
	User     string // 用户名
	Password string // 密码
	Dbname   string // 数据库名
	Host     string // 主机地址
	Port     string // 端口号
	Sslmode  string // SSL模式（disable/require等）
}

// Init 初始化数据库连接（单例模式）
func Init(cfg postgresqlDBConfig) error {
	var err error
	once.Do(func() {
		// 构建DSN（数据源名称）
		dsn := fmt.Sprintf(
			"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
			cfg.User, cfg.Password, cfg.Dbname, cfg.Host, cfg.Port, cfg.Sslmode,
		)

		// 打开数据库连接（此时不立即建立连接，只是配置）
		PostgresqlDB, err = sql.Open("postgres", dsn)
		if err != nil {
			err = fmt.Errorf("打开数据库失败: %w", err)
			return
		}

		// 验证连接有效性
		if err = PostgresqlDB.Ping(); err != nil {
			err = fmt.Errorf("连接数据库失败: %w", err)
			return
		}

		log.Println("数据库连接初始化成功")
	})
	return err
}

// GetDB 获取数据库连接实例（供内部方法使用）
func GetDB() *sql.DB {
	if PostgresqlDB == nil {
		log.Fatal("数据库未初始化，请先调用Init方法")
	}
	return PostgresqlDB
}

// Close 关闭数据库连接
func Close() error {
	if PostgresqlDB != nil {
		return PostgresqlDB.Close()
	}
	return nil
}

// -------------------------- 以下是查询相关封装方法 --------------------------

// QueryOne 执行单条查询（返回单个结构体）
// query: 查询SQL语句
// args: SQL参数（避免SQL注入）
// dest: 接收结果的结构体指针（需与查询字段对应）
func QueryOne(query string, args []interface{}, dest interface{}) error {
	// 使用QueryRow执行查询，Scan将结果映射到dest
	err := GetDB().QueryRow(query, args...).Scan(dest)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) { // 这里必须使用完全限定的sql.ErrNoRows
			return err // 或者可以返回自定义错误如：return ErrNotFound
		}
		return fmt.Errorf("查询执行失败: %w", err)
	}
	return nil
}

// QueryMany 执行多条查询（返回结构体切片）
// query: 查询SQL语句
// args: SQL参数
// destSlice: 接收结果的切片指针（元素为结构体指针，需与查询字段对应）
func QueryMany(query string, args []interface{}, destSlice interface{}) error {
	// 执行查询，获取结果集
	rows, err := GetDB().Query(query, args...)
	if err != nil {
		return fmt.Errorf("多条查询失败: %w", err)
	}
	defer rows.Close() // 确保结果集关闭

	// 使用反射将结果集映射到切片（需要导入reflect包）
	// 这里封装了通用的反射映射逻辑，支持任意结构体切片
	if err := scanRows(rows, destSlice); err != nil {
		return fmt.Errorf("映射结果集失败: %w", err)
	}

	// 检查遍历过程中的错误
	if err := rows.Err(); err != nil {
		return fmt.Errorf("遍历结果集错误: %w", err)
	}
	return nil
}

// scanRows 反射工具：将rows结果集映射到结构体切片（内部辅助方法）
func scanRows(rows *sql.Rows, destSlice interface{}) error {
	// 检查destSlice是否为指针且指向切片
	val := reflect.ValueOf(destSlice)
	if val.Kind() != reflect.Ptr || val.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("destSlice必须是结构体切片的指针")
	}

	// 获取切片元素类型（结构体）
	elemType := val.Elem().Type().Elem()
	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("切片元素必须是结构体")
	}

	// 遍历结果集，逐行映射到结构体
	for rows.Next() {
		// 创建结构体实例（指针类型，因为Scan需要指针）
		elem := reflect.New(elemType).Elem()
		// 收集结构体字段的指针（用于Scan）
		fields := make([]interface{}, elem.NumField())
		for i := 0; i < elem.NumField(); i++ {
			fields[i] = elem.Field(i).Addr().Interface()
		}

		// 将当前行数据扫描到结构体字段
		if err := rows.Scan(fields...); err != nil {
			return err
		}

		// 将结构体添加到切片
		val.Elem().Set(reflect.Append(val.Elem(), elem))
	}
	return nil
}

func (s *PostgresqlStarter) Setup(ctx infra.StarterContext) {

	conf := ctx.Props()
	//数据库配置
	var PostgresqlDBConfig postgresqlDBConfig
	err := kvs.Unmarshal(conf, &PostgresqlDBConfig, "postgresql")
	if err != nil {
		panic(err)
	}
	Init(PostgresqlDBConfig)
}
