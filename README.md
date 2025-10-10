# 搭建go-zero环境
1、安装goctl
~~~shell
go install github.com/zeromicro/go-zero/tools/goctl@latest
~~~

2、goctl 1.3.3版本之前需要依次安装以下依赖：
protoc
protoc-gen-go
protoc-gen-go-grpc

3、goctl 1.3.3及其之后版本直接在命令行输入以下命令：
~~~shell
goctl env check -i -f
~~~

# 根据api文件生成代码
~~~shell
goctl api go -api user.api -dir ../  --style=gozero
~~~

# 生成model代码
goctl model mysql datasource 指令用于从数据库连接生成 model 代码。
~~~shell
#!/usr/bin/env bash

# 使用方法：
# ./genModel.sh usercenter user
# ./genModel.sh usercenter user_auth
# 再将./genModel下的文件剪切到对应服务的model目录里面，记得改package


#生成的表名
tables=$2
#表生成的genmodel目录
modeldir=./genModel

# 数据库配置
host=127.0.0.1
port=33069
dbname=looklook_$1
username=root
passwd=PXDN93VRKUm8TeE7


echo "开始创建库：$dbname 的表：$2"
# 可以使用-home指定模版路径，默认是~/.goctl
goctl model mysql datasource -url="${username}:${passwd}@tcp(${host}:${port})/${dbname}" -table="${tables}"  -dir="${modeldir}" -cache=true --style=goZero
~~~

goctl model mysql ddl 指令用于从 sql 文件生成 model 代码。
~~~shell
goctl model mysql ddl --src user.sql --dir .. -cache=true --style=go_zero
~~~

# api层使用model层功能
参考lesson7

# 数据库使用事务
参考lesson10

# 创建RPC服务
参考lesson17

# api层调用rpc层服务
参考 lesson18