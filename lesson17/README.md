# goctl 根据proto文件生成grpc代码
~~~shell
goctl rpc protoc user.proto --go_out=.. --go-grpc_out=.. --zrpc_out=.. --style=goZero
~~~

# 使用grpcui调试grpc服务
1、安装依赖
~~~shell
go install github.com/fullstorydev/grpcui/cmd/grpcui@latest
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
~~~
2、etc\user.yaml的Mode配置为test或者dev
~~~shell
Mode: dev
~~~
3、使用 grpcui 连接服务(示例grpc服务器地址是localhost:8080，根据情况自行调整)
~~~shell
grpcui -plaintext localhost:8080
~~~