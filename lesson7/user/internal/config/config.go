package config

import "github.com/zeromicro/go-zero/rest"

type Db struct {
	DataSource string
}

type Config struct {
	rest.RestConf
	DB Db
}
