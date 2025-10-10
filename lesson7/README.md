# 生成api层代码
下面例子中，api文件是user.api，api层代码输出到上一层目录，文件名风格是用“_”隔开单词
~~~shell
goctl api go -api user.api -dir ../  --style=go_zero
~~~

# 生成model层代码
goctl model mysql ddl 指令用于从 sql 文件生成 model 代码。
~~~shell
goctl model mysql ddl --src user.sql --dir .. --style=go_zero
~~~

也可以从数据库连接生成 model 代码
~~~shell
goctl model mysql datasource -url="root:Test_1234@tcp(127.0.0.1:3306)/go-zero-demo" -table="user,user_data" -dir="./" -cache=true --style=goZero
~~~

# api层调用model层接口
## 1、配置文件添加mysql连接信息
在lesson7\user\etc\user.yaml添加以下参数：
~~~shell
DB:
  DataSource: root:Test_1234@tcp(127.0.0.1:3306)/go-zero-demo?charset=utf8mb4&parseTime=True&loc=Local
~~~
## 2、配置参数结构体添加对应参数
在lesson7\user\internal\config\config.go
~~~go
type Db struct {
	DataSource string
}

type Config struct {
	rest.RestConf
	DB Db
}
~~~
## 3、依赖结构体添加数据库操作对象
在lesson7\user\internal\svc\servicecontext.go文件，依赖结构体添加表的model对象（model.UserModel）
~~~go
type ServiceContext struct {
	Config    config.Config
	UserModel model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		UserModel: model.NewUserModel(sqlx.NewMysql(c.DB.DataSource)),
	}
}
~~~
## 4、logic层调用model对象接口
参考lesson7\user\internal\logic\userinfologic.go，借助l.svcCtx.UserModel的接口实现业务功能
~~~go
func (l *UserInfoLogic) UserInfo(req *types.UserInfoReq) (resp *types.UserInfoResp, err error) {
	userInfo, sqlErr := l.svcCtx.UserModel.FindOne(l.ctx, req.UserId)
	if sqlErr != nil || userInfo == nil {
		if sqlErr == model.ErrNotFound {
			return nil, errors.New("Not Found")
		}
		return nil, errors.New("Query Error")
	}
	resp = &types.UserInfoResp{}
	resp.UserId = req.UserId
	resp.Name = userInfo.Nickname
	return resp, nil
}
~~~