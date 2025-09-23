# api层调用rpc服务接口（使用etcd做服务发现）
1、rpc配置文件添加etcd服务器地址和rpc服务的key
lesson18\user-rpc\etc\user.yaml
~~~yaml
Etcd:
  Hosts:
  - 127.0.0.1:2379
  Key: user.rpc
~~~
rpc层把key和rpc服务地址的键值对注册到etcd服务器

2、api配置文件添加etcd服务器地址和rpc服务的key
lesson18\user-api\etc\user.yaml
~~~yaml
UserRpcConf:
  Etcd:
    Hosts:
    -127.0.0.1:2379
    Key: user.rpc
~~~
后面api层可根据rpc服务的key去etcd服务器查找键值对，拿到rpc服务地址

3、api层配置参数结构体添加rpc服务相关参数
user-api\internal\config\config.go 结构体Config添加zrpc.RpcClientConf类型成员
~~~go
type Config struct {
	rest.RestConf
	UserRpcConf zrpc.RpcClientConf
}
~~~

4、依赖结构体添加rpc客户端
lesson18\user-api\internal\svc\serviceContext.go文件的结构体ServiceContext添加rpc客户端（也就是lesson18\user-rpc\userservice\userService.go定义的UserService）
zrpc.MustNewClient函数传入UserRpcConf，即可创建zrpc.Client
创建rpc客户端过程包括根据rpc服务的key去etcd服务器拿到rpc服务地址
~~~go
type ServiceContext struct {
	Config        config.Config
	UserRpcClient userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:        c,
		UserRpcClient: userservice.NewUserService(zrpc.MustNewClient(c.UserRpcConf)),
	}
}
~~~

5、logic层通过依赖结构体的rpc客户端调用rpc服务接口
参考lesson18\user-api\internal\logic\userInfoLogic.go的UserInfo方法

# api层调用rpc服务接口（直连方式服务发现）
1、rpc层的配置文件不需要配置etcd相关参数，就会使用直连方式做服务发现
lesson18\user-rpc\etc\user.yaml
~~~yaml
Name: user.rpc
ListenOn: 0.0.0.0:8087
Mode: dev
# Etcd:
#   Hosts:
#   - 127.0.0.1:2379
#   Key: user.rpc
~~~
2、api层配置文件直接配置rpc服务的地址
在lesson18\user-api\etc\user.yaml配置Endpoints参数，即rpc服务的地址
~~~yaml
Name: user
Host: 0.0.0.0
Port: 8889
UserRpcConf:
  # Etcd:
  #   Hosts:
  #   - 127.0.0.1:2379
  #   Key: user.rpc
  Endpoints:
  - 127.0.0.1:8087
~~~
3、其他步骤和使用etcd做服务发现的相同