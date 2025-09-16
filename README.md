### 运行环境要求
* Golang 1.16+

* TODO: 升级 golang 版本、升级引用包的版本?

### 参考项目
* 在绝大多数情况下，Go 开发中更【推荐】使用**指针接收器（pointer receiver）**
    * 避免不必要的值拷贝，提升性能
    * 可以修改接收者本身
    * 保持一致性（Consistency） - 有一个方法用了`指针接收器`，建议所有方法`都用`指针接收器
    * 与标准库和主流库风格一致

* 什么时候可以用值接收器？ - 了解就行, 上面的更重要!
    * 小型不可变类型
    * 基本类型的包装: `type MyInt int` 小且不可变.
    * 实现接口且常以值使用: `type Status int ; func (s Status) String() string`
    * 函数式风格，返回新实例: `func (r Request) WithHeader(...) Request`, 明确表示不修改原对象.

* k8s: https://github.com/kubernetes/kubernetes

* drone: https://github.com/drone/drone

* 标准Go项目布局: Standard Go Project Layout:
    * https://github.com/golang-standards/project-layout
    * `https://github.com/golang-standards/project-layout/blob/master/README_zh.md`
    * 笔记已整理到 `books` 项目


### 主要依赖列表
* go module: https://learnku.com/articles/27401
    * 【问】执行`go tidy`后还是感觉有没使用的包在 `go.mod` 文件中:
    * 【答】存在 **间接依赖 (Indirect)**：你的直接依赖所依赖的包（即依赖的依赖）.

* cobra v1.2.1, CLI框架:
    * https://github.com/spf13/cobra
    * https://cobra.dev
    * 放在 `main` 包, 用命令行作为各种服务启动的入口

* cron/v3 v3.0.1: 定时任务管理|调度器(chron | crontab)
    * https://github.com/robfig/cron 

* godotenv v1.4.0, 从`.env`文件加载**环境变量**:
    * https://github.com/joho/godotenv
    * 放在 `main` 包, 从 `.env` 文件讲配置加载到进程的**环境变量**中.
    * 但是加载完后并没有使用 `os.Getenv()` 依次获取.
    * 而是用第三方包 `envconfig` 一次性读取环境变量到`结构体`中.
    * 很久没更新了, 也不好用, goland 不支持跳转.

* envconfig v1.4.0, 管理来自`环境变量`的配置数据:
    * https://github.com/kelseyhightower/envconfig
    * 可一次性读取环境变量到`结构体`中

* yaml.v2 v2.4.0, 对 YAML 格式文件进行编码和解码
    * https://github.com/go-yaml/yaml/tree/v2.4.0
    * 这里仅仅是用来把 .env 文件从环境变量读取后, 编码成 yaml 格式打印.
    * 主要是验证(查看)配置是否载入成功, 项目中没有看到别的用法 .

* gin v1.7.2: 高性能 HTTP web 框架
    * https://github.com/gin-gonic/gin
    * https://gin-gonic.com/zh-cn/
    * 零分配路由器、高性能、中间件支持、无故障(`panic` 拦截-保证可用性)、JSON验证、路由分组、错误管理、内置渲染、可扩展性

* validator/v10 v10.6.1, 结构和字段验证: 包括嵌入字段, 嵌入结构, 映射, 切片和数组切片:
  * https://github.com/go-playground/validator

* swag, 使用 Swagger 2.0自动生成 `RESTful` API文档
    * https://github.com/swaggo/swag

* gorm v1.21.11, 全功能ORM: 模型关联、钩子方法、预加载、(嵌套)事务、Migration 迁移、复合索引、索引
    * https://github.com/go-gorm/gorm 
    * https://gorm.io/zh_CN/
    * https://github.com/go-gorm/mysql - GORM MySQL 驱动
    * https://github.com/go-gorm/gen 代码生成器等工具

* redis/v8 v8.10.0, Redis 客户端
    * https://github.com/redis/go-redis
    * https://redis.uptrace.dev/zh/

* go-hashids/v2 v2.0.1, 哈希ID生成工具
    * https://github.com/speps/go-hashids
    * 实现自 http://www.hashids.org
    * 使用场景: **不想在URL、POS请求等地方暴露数据的自增ID, 可用此库**

* zap v1.17.0, 快速、结构化、水平化的日志记录
    * https://github.com/uber-go/zap

### 优雅终止”（Graceful Shutdown）
* __优雅终止”（Graceful Shutdown）__ 指的是：当服务收到关闭信号（如 `Ctrl+C` 或 `SIGTERM`）时, 不立即退出, 而是：
    * 停止接收新的请求.
    * 继续处理已经接收但尚未完成的请求.
    * 在所有请求处理完成后, 再关闭服务并释放资源.
    * 见源码 `src/net/http/server.go:3049`

* 这样可以避免正在执行的业务被中断（比如订单未处理完、文件写入一半、数据库事务未提交等）, 从而保证系统的稳定性和数据一致性.


### 基础安装
* 本地开发必须配置 (同理, 线上 `SERVER_RUNMODE` 不能为 `debug`).
```env
MYSQL_DEBUG=true
SERVER_RUNMODE=debug
```

#### 1. 克隆源代码
克隆源代码到本地: `git clone` 

#### 2. 生成配置文件
* `cp .env.example .env`

#### 3. 启动服务
* api 接口: `go run cmd/main.go api` | `go run -race cmd/main.go api`

* cron 定时任务: `go run cmd/main.go cron`

* artisan 命令行: `go run cmd/main.go artisan demoQueue`


### 单元测试
* `cd tests` 运行单测 `go test -v -run TestBaseBusiness_IsAdult`


### 编译脚本、打包 docker 镜像、docker compose 部署说明
* 编译脚本: `sh scripts/build.sh` - 可执行二进制文件

* 打包镜像: `docker build -t my/golayout:v1 -f docker/Dockerfile .`

* 部署: 使用 `docker compose` 部署, 把 `.env` 的配置设置到 `compose.yml` 里, 并覆盖 `ENTRYPOINT` 启动不同的服务(`api` 和 `cron` 分不同容器执行).


### 【重要】静态分析命令 `go vet ./...`
* **检查 Go 源代码中可能存在的错误、可疑的代码结构和不符合惯例的写法。**

* 项目根目录执行 `go vet ./...`, 根据提示调整、问IA

* 它能检测哪些问题: 函数格式化错误、无法到达的代、无效的切片操作、拷贝锁、空接口比较、循环变量引用、结构体标签语法错误、冗余的 else、方法签名错误.



### 【重要】try/multi-schdule-data-race 说明: 尝试封装多定时任务 支持 多队列 -- 却导致【数据竞争问题】
* 定时任务每秒触发一次，但是内部进行了for循环，所以【不代表每秒才消费一条消 息】, 只是这样的封装整体`消费能力还是差`的!

* `try/multi-schdule-data-race` 分支尝试多个队列并发，但 `go run --race cmd/main.go cron` 发现了数据竞争问题【`WARNING: DATA RACE`】

* 【分析】因为自定义的定时任务多开，不像web那样 `net/http`【为每个 HTTP 请求启动一个独立的 goroutine】, 导致 DemoQueue.Process 只有一个实例却被【并发】调用！
