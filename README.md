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