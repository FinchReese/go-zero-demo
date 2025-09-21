# 从数据库连接生成 model 代码
~~~shell
goctl model mysql datasource -url="root:Test_1234@tcp(127.0.0.1:3306)/go-zero-demo" -table="user,user_data" -dir="./" -cache=true --style=goZero
~~~

# 实现同时往user表和user_data表新增记录，借助事务机制保证数据一致性
## 1、model提供指定session执行sql的方法
两个表格的model需要提供在指定session执行插入操作的方法，记得在对应接口补充方法签名。
参考customUserModel的TransInsert方法和customUserDataModel的TransInsert的方法
## 2、UserModel接口对外暴露开启事务的操作
userModel.go的UserModel接口对外暴露TransactCtx方法，logic层（createUserLogic.go的CreateUser函数）借助这个方法开启事务。
注意这里不需要再去实现customUserModel的TransactCtx方法，因为customUserModel嵌入了defaultUserModel，defaultUserModel嵌入了sqlc.CachedConn，sqlc.CachedConn实现了TransactCtx方法，所以customUserModel等于拥有了sqlc.CachedConn的TransactCtx方法
## 3、在logic层使用UserModel接口的TransactCtx方法开启事务
TransactCtx函数的第二个参数是一个回调函数，这个函数返回error类型，如果返回值不为nil，就会回滚前面的sql操作。