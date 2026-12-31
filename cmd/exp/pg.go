package main

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib" // init函数，会向database/sql 注册一个数据库驱动
)

// PostgresConfig 存储 PostgreSQL 连接配置
type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	SSLMode  string
}

func (cfg PostgresConfig) String() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Database,
		cfg.SSLMode,
	)
}

func main() {

	cfg := PostgresConfig{
		Host:     "12.0.0.200",
		Port:     "5432",
		User:     "baloo",
		Password: "junglebook",
		Database: "lenslocked",
		SSLMode:  "disable",
	}

	//dsn := "host=12.0.0.200 port=5432 user=baloo password=junglebook dbname=lenslocked sslmode=disable"

	// Go 可以在本地内存中创建一个数据库管理对象，记录以下信息。
	// - 使用哪个数据库驱动。
	// - 未来连接哪个数据库。
	// - 使用什么用户名和密码。
	// - 最大允许建立多少个连接。
	// - 最大允许保留多少个空闲连接。
	// - 当前存在多少个连接。
	// - 哪些连接正在使用。
	// - 哪些连接处于空闲状态。
	// 这些信息都可以在本地初始化，数据库管理对象已经建立。暂时不需要与远程数据库通信。

	db, err := sql.Open(
		"pgx",
		cfg.String(),
	)

	if err != nil {
		panic(err)
	}
	// main函数退出时，关闭数据库连接池
	defer db.Close()

	err = db.Ping()
	if err != nil {
		panic(err)
	}

	fmt.Println("Connected!")

	// 执行建表语句
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            name TEXT,
            email TEXT NOT NULL
        );

        CREATE TABLE IF NOT EXISTS orders (
            id SERIAL PRIMARY KEY,
            user_id INT NOT NULL,
            amount INT,
            description TEXT
        );
    `)

	if err != nil {
		panic(err)
	}

	fmt.Println("Tables created.")

	name := "New User"
	email := "new@calhoun.io"
	// 如果执行 SQL 时发生错误，错误信息会保存在返回的 *sql.Row 对象中，等到调用 Scan() 的时候再返回给调用者。
	// QueryRow() 采用了延迟报告错误的设计

	var id int

	// err := db.QueryRow(`
	//     INSERT INTO users (name, email)
	//     VALUES ($1, $2)
	//     RETURNING id;
	// `, name, email).Scan(&id)

	// if err != nil {
	//     panic(err)
	// }

	row := db.QueryRow(`
        INSERT INTO users (name, email)
        VALUES ($1, $2)
        RETURNING id;
       `, name, email)

	err = row.Scan(&id)
	if err != nil {
		panic(err)
	}

	fmt.Println("User created. id =", id)

}
