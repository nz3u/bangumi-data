# bangumi-subject-go

本地化的 [Bangumi](https://bgm.tv) 数据服务。利用 Archive 每周导出的 wiki 数据，导入本地 SQLite，
并提供 REST 查询 API，支撑前端网页的复杂查询筛选（条目/人物/角色/章节搜索、合作人物、制作人员、关联关系等）。
单二进制、跨平台（无 CGO）、支持 Docker。

## 数据来源

- 导出说明与表结构：[wiki_database.md](./wiki_database.md)
- 最新导出：[bangumi/Archive releases](https://github.com/bangumi/Archive/releases/tag/archive)（每周三更新，也可解析其 `aux/latest.json`）
- id 常量 yaml：[bangumi/common](https://github.com/bangumi/common)（本仓库 `common/` 子模块，编译时内嵌进二进制）

## 技术栈

| 组件 | 选择 | 说明 |
|---|---|---|
| 语言 | Go 1.25+ | 标准工具链交叉编译 |
| 数据库 | SQLite（[modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)） | 纯 Go 驱动，无 CGO，WAL 模式，FTS5 trigram 中文搜索 |
| Web | [Gin](https://github.com/gin-gonic/gin) | REST API + 静态文件托管 |
| 前端 | [Svelte 5](https://svelte.dev) + [Tailwind CSS 4](https://tailwindcss.com) + [Vite](https://vite.dev) | 七页路由（[svelte5-router](https://www.npmjs.com/package/svelte5-router)），详情抽屉，构建后内嵌进二进制（`web/`） |
| YAML | [goccy/go-yaml](https://github.com/goccy/go-yaml) | 支持 common yaml 的 anchor/alias |
| 部署 | Docker 多阶段构建 | alpine 最终镜像，数据卷持久化 |

## 快速开始

### 0. 获取程序

- **Release 二进制**：从 [Releases](https://github.com/nz3u/bangumi-data/releases) 下载对应平台的压缩包（推送 `v*` 标签自动构建，见下方「发布」）
- **源码构建**：`make build`（前端构建 + go build），或按下面步骤手动执行

### 1. 导入数据

```bash
# 一键下载最新导出并导入（推荐）：自动从 aux/latest.json 获取最新 dump，
# 多线程下载压缩包到 data/ 后走完整导入流程，版本号记录在 data/config.json
go run ./cmd/bangumi update
```

也可以手动导入：

```bash
# 获取 dump（zip 或解压目录均可）
# 从 https://github.com/bangumi/Archive/releases 下载，或解析 aux/latest.json

# 导入（全量重建，~1.7GB 数据约需数分钟）
go run ./cmd/bangumi import -file dump-2026-07-28.210449Z.zip

# 测试用小样本
go run ./cmd/bangumi import -file dump.zip -limit 1000
```

### 2. 更新数据

```bash
# 对比 data/config.json 中记录的版本与 Archive 最新导出，
# 落后则：下载 -> 导入临时库 -> 完整性检查 -> 原子换库（失败不影响旧库）；
# config.json 未记录版本（旧版本程序创建的库）默认视为落后。
# 已是最新时跳过；更新期间请先停止 serve 服务。
go run ./cmd/bangumi update
```

### 2. 启动服务

```bash
go run ./cmd/bangumi serve
# 默认监听 :8080，数据库 data/bangumi.db
```

### 3. Docker

```bash
docker compose build
# 一键下载最新导出并导入/更新（无需手动放 dump）
docker compose run --rm update
# 或手动导入（把 dump 放入 ./data/）
docker compose run --rm import /app/data/dump.zip
# 启动服务
docker compose up -d bangumi
```

## 前端页面（内嵌）

`web/` 是 Svelte 5 + Tailwind 4 的多页搜索前端，经 svelte5-router 提供七个直达页面
（刷新/前进后退/URL 直达均可，根路径默认进入「人物合作」并聚焦首个标签）：

| 路径 | 页面 | 说明 |
|---|---|---|
| `/collaborations` | 人物合作 | 人物简介 + 合作人物棋盘（职位标签筛选、共同条目） |
| `/pairworks` | 双人合作 | 两人物共同参与的条目及双方职务 |
| `/singleworks` | 单人作品 | 单人物参与的全部条目，按职务分组，支持职位筛选；出演作品展示对应角色的中文名（未收录时为原名）、主角/配角/客串等角色类型与出演方式（CV/演员/中配等），点击角色打开详情，快速筛选可直接检索角色名或「主角」 |
| `/subjects` | 条目搜索 | 多条件筛选 + 分页；标签实时建议（普通标签与元标签合并检索，支持拼音首字母如 `xs`→小说、`qh`→奇幻）与多标签组合（`+必须包含,-必须排除`）；停顿 2s 自动搜索，标签框激活时需静默 3s |
| `/episodes` | 章节搜索 | 章节级检索（表头含义同 Archive 的 episode 表）：关键词同时命中章节标题与所属条目标题（原名/中文名），支持条目 ID、作品类型、章节类型（正篇/SP/OP/ED…）、光盘、播出时间范围、排序；停顿 2s 自动搜索 |
| `/persons` | 人物搜索 | 搜索建议（输入停顿 1s 自动执行） |
| `/characters` | 角色搜索 | 同上 |

通用能力：

- **详情抽屉**：任意行点击弹出右侧抽屉（人物含 infobox「资料」栏），左侧快速跳转导航随滚动高亮当前区块；
  有章节的条目（动画/电视剧/音乐碟轨等）在抽屉内按类型+集数分组展示章节，连续的空章节（无标题且无日期/时长/简介）
  压缩为一条区间行（如「14–16（无标题 ×3）」）避免占满页面；超过 200 条仅显示前 200 条并可一键跳转「章节搜索」
  （游戏/电影等无章节的条目不显示该区块）；
  人物条目内可单选关联人物直接跳转「双人合作」页自动查询
- **重名提示**：人物/角色搜索建议检测到同名时顶部提示，确认后跳转人物搜索页发起同名搜索；
  纯数字输入且精确 ID 命中时不提示（意图明确无歧义）
- **明暗主题**：右上角切换，跟随系统记忆
- **数据版本徽标**：右下角固定显示数据库导出文件的创建时间；config.json 无版本记录时显示「旧版本」；
  serve 启动即后台对比 Archive 最新导出，检测到新版本时徽标琥珀色高亮提示「可更新」（日志同步提醒）
- **站点设置**：页头齿轮按钮（GitHub/主题切换左侧），配置实时保存在浏览器本地，改动即时生效
  - **外部链接**：镜像站 bgm.tv / bangumi.tv / chii.in / 自定义
  - **图片接口**：lain.bgm.tv / 自定义
  - **高亮功能**：搜索建议、页内快速筛选、条目标题、条目标签四项独立开关；
    首行总开关可统一开启/关闭（部分开启显示为中间态），下方四项各自独立调整
  - **高亮颜色**：slate-200 / amber-100 / 自定义（取色器）；四项高亮全部关闭时该项自动隐藏
  - 命中判定与页内筛选一致：字面子串（不区分大小写）+ 拼音全拼/首字母回退
- **统计追踪（后台配置）**：`/admin` 页可开启 Umami，上报页面路由切换，并可选上报表单提交与按钮点击事件；
  「自定义 JS」原样注入页面底部，用于接入 Plausible/GA 等其他追踪器。两项互相独立、各自可关，
  配置写入 `data/config.json` 的 `tracking` 字段，保存后刷新页面生效

构建产物 `web/dist` 通过 `go:embed` 内嵌进二进制，单文件即可同时提供 API 与页面。
`serve` 时若指定了 `-web` 目录（且存在）则优先托管磁盘目录，否则回退到内嵌页面。

```bash
cd web
npm install
npm run build          # 生成 web/dist
cd ..
go build ./cmd/bangumi # 重新编译即带上最新页面（或 cd web && go generate）
```

开发模式（页面改动热更新，/api 代理到 :8080）：

```bash
go run ./cmd/bangumi serve -web web/dist   # 或直接跑内嵌版
cd web && npm run dev
```

后续扩展复杂检索：表单字段与查询参数映射集中在 `web/src/lib/api.js`，新增筛选只需在视图表单加字段并在对应函数中映射；API 侧扩展见 `internal/api/`。

## 命令行

```
bangumi import -file <dump.zip 或目录> [-db 路径] [-limit N]  导入数据
bangumi update  [-db 路径] [-threads N] [-force] [-keep]     下载最新导出并导入/更新
bangumi serve   [-listen :8080] [-db 路径] [-web 目录]        启动 API 服务
bangumi version                                               版本号
```

环境变量：`BANGUMI_DB`、`BANGUMI_LISTEN`、`BANGUMI_WEB`、`BANGUMI_COMMON`。
常量默认内嵌进二进制（`common/*.yml` 通过 go:embed），如需热加载最新子模块，用 `-common-dir ./common`。

## REST API

统一响应：`{"ok": true, "data": ...}`，错误：`{"ok": false, "error": "..."}`。

**交互式文档（Swagger UI）**：服务启动后访问 `/docs` 或 `/swagger/index.html`，可在线浏览并直接调试接口；
规范为 **OpenAPI 3.0**（`/openapi.json`），由 [swag](https://github.com/swaggo/swag) 从 handler 注解自动生成
（`make docs`，Swagger 2.0 产物经 openapi2conv 转换，提交在 `docs/`），`info.version` 在运行时注入程序版本号
（发布构建为 git 标签）；CI 每次构建重新生成并校验是否与提交内容一致。

| 接口 | 说明 |
|---|---|
| `GET /api/health` | 健康检查 |
| `GET /api/stats` | 各表行数统计 |
| `GET /api/dbinfo` | 数据库版本状态：本地版本记录（无记录=旧版本）、上游最新导出、是否落后（serve 启动即后台检查，之后每 6h 复查；前端右下角徽标与「可更新」提醒数据源） |
| `GET /api/constants` | 全部 id→名称 常量（类型/平台/关联/职位），前端据此渲染 |
| `GET /api/tracking` | 公开的统计追踪配置（Umami 开关/脚本地址/站点 ID、是否采集表单与按钮事件、页面底部自定义 JS），供前端启动时注入；不含任何密钥 |
| `GET /api/pics/:kind/:id?size=` | 图片解析（轮询）：kind 取 person（人物头像）/ subject（条目封面）/ character（角色头像），size 支持 l/m/s/grid，返回 `{status: ok\|pending\|failed, path}`，path 为不含主机的 CDN 路径，由前端按设置拼接图片主机（默认 lain.bgm.tv，可在前端设置面板自定义） |
| `GET /api/subjects/search?q=&type=&platform=&tag=&rank_min=&score_min=&date_from=&date_to=&nsfw=&sort=&order=&page=&size=` | 条目搜索/筛选（q 经符号归一化后匹配原名、中文名与 infobox 别名，见「全文搜索」；`tag` 同时匹配普通标签与元标签，支持多标签组合：`+必须包含,-必须排除`，逗号分隔多选，无前缀视为 `+`；`meta_tag` 参数保留向后兼容；`sort` 留空为默认排序——有关键词时按匹配位置（原名＞中文名＞别名＞归一化）加人气，无关键词时按 ID） |
| `GET /api/subjects/tags?kind=tag\|meta\|all&q=&limit=` | 条目标签/元标签实时建议（`kind=all` 合并两张表并去重，`kind=tag`/`meta` 单独查；按使用次数降序，前缀命中优先；前端拉取候选池后做拼音首字母本地过滤） |
| `GET /api/subjects/:id` | 条目详情（双向关联、制作人员、角色、章节数） |
| `GET /api/subjects/:id/episodes?type=&sort=&page=&size=` | 条目章节列表（`sort=type` 按章节类型分组排序，供条目抽屉使用；默认按集数 sort） |
| `GET /api/episodes/search?q=&subject_id=&type=&ep_type=&disc=&airdate_from=&airdate_to=&sort=&order=&page=&size=` | 章节搜索/筛选（`q` 同时命中章节标题与所属条目标题的原名/中文名，归一化口径同条目搜索；`type` 为所属条目作品类型，`ep_type` 为章节类型 0正篇/1特别篇/2OP/3ED/4Trailer/5MAD/6其他；`airdate` 为原文文本，范围匹配对 ISO 日期格式有效；`sort` 支持 id/集数(sort)/播出日期(airdate)/条目(subject)/条目人气(popularity)，留空默认——有关键词按匹配分级+条目人气，无关键词按 ID） |
| `GET /api/persons/search?q=&type=` | 人物搜索（q 归一化后匹配原名、infobox 简体中文名与别名（含罗马字，`Mizuki Nana` 可命中「水树奈奈」）；结果按匹配位置分级：原名/中文名精确＞原名/中文名子串＞仅别名命中） |
| `GET /api/persons/:id` | 人物详情（含人物/角色关联） |
| `GET /api/persons/:id/works?position=&subject_type=&page=&size=` | 人物参与的作品（按职位/类型筛选） |
| `GET /api/persons/:id/collaborators?page=&size=` | 与「X」合作的人物（共同作品数降序） |
| `GET /api/persons/:id/collaboration?page=&size=&positions_a=&positions_b=` | 「人物合作」页数据：人物简介 + 分页的合作人物及共同条目（含声优等，职位 id 已转常量文本）；`positions_a`/`positions_b` 为棋盘筛选的职位标签（`作品类型:职位id` 或 `cv`，逗号分隔多选，两组取交集） |
| `GET /api/persons/:id/collaboration/positions` | 「人物合作」棋盘筛选职位标签：self = 当前人物在共同条目中的职位，other = 合作人物的职位（含 CV）；同名职位跨类型合并（key 为原始键逗号连接，可直接回传筛选），CV 有声优出演即计 |
| `GET /api/persons/:id/collaboration/:other` | 双人合作：两人物共同参与的条目及双方职务（前端按职位双向合并分组展示） |
| `GET /api/persons/:id/roles` | 「单人作品」页数据：人物参与的全部条目及职务（含 CV 出演，前端按职务分组）；出演职务附带 `character`：`id`/`name`/`name_cn`、`char_type`（1 主角 / 2 配角 / 3 客串 / 4 闲角 / 5 旁白 / 6 声库，0 = 条目未收录该角色）、`cast_type`（0 CV / 1 译配 / 2 演员 / 3 中配 / 4 日配 / 5 英配 / 6 韩配）及各自中文名 |
| `GET /api/characters/search?q=&role=` | 角色搜索（q 归一化后匹配原名、infobox 简体中文名与别名（含罗马字，`Hirasawa Yui` 可命中「平泽唯」）；分级排序同上） |
| `GET /api/characters/:id` | 角色详情（出演作品 + CV） |

### 搜索示例

```bash
# 2020 年后评分 8 分以上、rank 前 5000 的动画
curl "localhost:8080/api/subjects/search?type=2&score_min=8&rank_min=1&date_from=2020-01-01&sort=rank&size=20"

# 按标签筛选漫画（单标签）
curl "localhost:8080/api/subjects/search?type=1&tag=奇幻&sort=score&order=desc"

# 多标签组合：必须含「奇幻」且不含「科幻」（普通标签与元标签统一检索）
curl "localhost:8080/api/subjects/search?tag=%2B奇幻,-科幻"

# 标签建议（合并普通标签与元标签，kind=all）
curl "localhost:8080/api/subjects/tags?kind=all&q=奇幻"

# 全文搜索（中文子串匹配）
curl "localhost:8080/api/subjects/search?q=路人女主的养成方法"

# 章节搜索：关键词「光るなら」命中章节标题或所属条目标题（含符号归一化）
curl "localhost:8080/api/episodes/search?q=光るなら&size=20"

# 章节搜索：某条目的全部 OP/ED（章节类型筛选），按集数排序
curl "localhost:8080/api/episodes/search?subject_id=265&ep_type=2&sort=sort"

# 全文搜索容忍符号差异并覆盖 infobox 别名：
# 「少女歌剧」可命中「少女☆歌剧」、「Kaguya Hime」可命中别名「Chou Kaguya-hime!」。
# 原理：检索文本 = name + name_cn + 别名，经归一化（去符号、全角转半角、小写）后
# 建单列 trigram 索引，查询词同样归一化后匹配；结果按匹配位置分级（原名＞中文名＞
# 别名＞仅归一化命中）再按人气排序。
curl "localhost:8080/api/subjects/search?q=少女歌剧"

# 角色/人物按罗马字检索：infobox「别名」→「罗马字」（[罗马字|Hirasawa Yui]）在导入时
# 抽出并入库（aliases / search_norm），大小写、空格与语序差异都能命中。
curl "localhost:8080/api/characters/search?q=Hirasawa%20Yui"   # -> 平沢唯 / 平泽唯
curl "localhost:8080/api/persons/search?q=Mizuki%20Nana"       # -> 水樹奈々 / 水树奈奈

# 与人物 1 合作的声优/制作人员（对应前端合作板块）
curl "localhost:8080/api/persons/1/collaborators"

# 「人物合作」页（左侧人物简介 + 右侧合作人物及共同条目，含 CV 出演，按共同条目数倒序分页）
curl "localhost:8080/api/persons/7906/collaboration?page=1&size=20"

# 「人物合作」棋盘筛选（当前人物担任导演 × 合作人物担任分镜；标签先经 positions 接口获取）
curl "localhost:8080/api/persons/7906/collaboration/positions"
curl "localhost:8080/api/persons/7906/collaboration?positions_a=2:2&positions_b=2:4&page=1&size=20"

# 双人合作（两人共同参与的作品，含双方职务）
curl "localhost:8080/api/persons/7906/collaboration/596"

# 单人作品（该人物参与的全部作品及职务）
curl "localhost:8080/api/persons/7906/roles"
```

### Wiki dump 批量接口

`POST /api/wiki/batch` 按 ID 批量读取当前 data 库的 wiki dump 行。请求示例：

```json
{"subject_ids":[1,2],"person_ids":[],"character_ids":[],"include":["subjects","episodes","subject_relations","subject_persons","persons"]}
```

`include` 可选值为 `subjects`、`episodes`、`subject_relations`、`persons`、`characters`、`subject_persons`、`subject_characters`、`person_characters`、`person_relations`。省略时返回全部表。每类 ID 最多 100 个，至少传入一类。响应沿用 `{ "ok": true, "data": ... }`，其中 `data.version` 为 `1`，`data.tables` 按表名返回原始列名和数值；未请求的表返回空数组。关联双向查找但保留 dump 中原来的方向；请求了相应实体表时，响应也会带上关联另一端的基础资料（只展开一层）。人物和角色资料根据所请求的关联表自动收集 ID；也可单独传入 ID 获取。已有 `/api/subjects/:id` 等展示接口及其响应不变。

## 项目结构

```
cmd/bangumi/           CLI 入口（import / update / serve / version）
embedded.go            根级包：go:embed 内嵌 common/*.yml
web/
  src/views/           七个页面视图
  src/components/      抽屉、导航、建议、分页等组件
  src/lib/             API 封装、常量、主题、图片状态
common/                bangumi/common 子模块（id 常量）
internal/
  common/              yaml 常量解析（anchor/alias），id→中文名
  model/               jsonlines 数据结构
  config/              data/config.json（API Key、数据库版本记录）
  db/                  SQLite 连接与 schema（表/索引/FTS/倒排映射表/完整性检查）
  download/            latest.json 解析 + 多线程分块下载（Range 并发 + SHA256 校验）
  update/              下载最新导出并导入/更新的编排（临时库换库）
  importer/            zip/jsonlines 流式导入（事务批量）
  wiki/                轻量 infobox 解析（完整语法见 bangumi/wiki-parser-go）
  api/                 REST 接口（含 swag 注解，供 docs 自动生成）
docs/                 swag 自动生成的 OpenAPI 规范与嵌入包（make docs）
.github/workflows/     CI（Go 测试+前端构建+API 文档一致性、Release 流水线）
Dockerfile / docker-compose.yml
Makefile               make build / make serve / make docs 快捷命令
```

## 发布

推送 `v*` 标签自动触发 Release 流水线（`.github/workflows/release.yml`）：

1. 构建前端 `web/dist`
2. 交叉编译全平台二进制（linux / windows / darwin × x86 / arm，版本号经 `-ldflags "-X main.version=…"` 注入）
3. 创建 GitHub Release，附压缩包与 SHA256 校验和
4. 构建多架构 Docker 镜像并推送至 `ghcr.io`

```bash
git tag v0.2.0
git push origin v0.2.0
```

## 说明与限制

- 导入为**全量重建**（每周导出均为全量快照）；如需增量，可把旧库改名后对比。
- `infobox` 的完整 wiki 语法解析（层级列表/嵌套模板等）尚未实现，当前只提取 `{{Infobox}}` 的 key/value；
  复杂语法可参考 [bangumi/wiki-parser-go](https://github.com/bangumi/wiki-parser-go) 扩展 `internal/wiki`。
- 搜索使用 FTS5 trigram：≥3 字符走索引，短查询退化为全表扫描，量级上（百万行）可接受。
  章节搜索对短查询做了专门优化：命中集临时表单次扫描（计数与取数共用，不再扫两遍），
  无检索词的浏览计数也不走 LEFT JOIN（SQLite 不消除该连接，170 万行逐行回表是浏览页耗时主因）。
  条目检索把 name + name_cn + infobox 别名归一化（去符号、全角转半角、小写）后存入
  `subjects.search_norm` 单列索引，查询词同口径归一化，因此「少女歌剧」能命中「少女☆歌剧」、
  「Kaguya Hime」能命中别名「Chou Kaguya-hime!」；查询统一走 `LIKE '%x%'`，
  由 SQLite 自动改写为 trigram 索引查找（注意不可加 `ESCAPE`，否则索引改写失效）。
  人物/角色同构：`persons.search_norm` / `characters.search_norm` = name + name_cn + 别名
  （`aliases` 只存子类值，罗马字/英文名/日文名/昵称的前缀被剥掉），因此「Hirasawa Yui」
  这类罗马字、以及「鲁鲁修」「Zero」这类常见译名/别名都能命中；旧库启动迁移会补列回填并
  重建 `persons_fts` / `characters_fts`（约 32 万行，一次性约 15 秒）。
  章节检索同理：`episodes.search_norm`（章节 name + name_cn 归一化）建 `episodes_fts`，
  「命中所属条目标题」的部分由查询侧复用 `subjects_fts` 完成（OR 合并，multi-index OR
  分别经主键与 subject_id 索引取候选），因此搜条目名可列出其全部章节。
  旧库由启动迁移自动补列回填并重建对应 FTS（episodes 约 170 万行，一次性 1~2 分钟）。
  迁移在服务监听后的后台执行：网页立即可访问，数据接口短暂返回维护中并由前端横幅提示，
  完成后自动恢复；空库或标记齐全（无需迁移）时仅做毫秒级检查，不执行任何回填/重建流程。
  未覆盖：繁简混写（如「輝夜姬」对「輝夜姫/辉夜姬」）与错字模糊匹配。
- 上游 wiki 导出的文本字段（条目/章节/人物/角色的标题、中文名、简介、infobox 等）带
  MediaWiki 转义（`&amp;`、`&lt;`、`&#39;` 等），导入时统一解码为原字符显示；
  旧库由 serve 启动迁移一次性解码并重建 FTS（`entities_decoded` 标记）——
  否则「A&amp;B」会原样显示，且归一化检索无法命中（"&" 被丢弃后折叠为 "aampb"）。

### 标签搜索性能优化

条目搜索页面的标签/元标签组合筛选（`+必须包含,-必须排除`）曾因 SQLite 子查询逐行扫描导致查询耗时 2-3 秒。
现已引入**倒排映射表**（`subject_tags_map` / `subject_meta_tags_map`）：导入或启动时自动从 `subjects.tags` JSON 数组
反向展开为 `(tag_name, subject_id)` 行，覆盖全部 680K 条目的 260 万+映射行。查询时走覆盖索引 `PRIMARY KEY (tag_name, subject_id)`，
纯标签查询从 ~3000ms 降至 **<200ms**。

映射表在以下时机自动构建：
- `import` 时通过 `FinalizeSchema` 一次性生成
- `serve` 启动时通过 `UpgradeSchema` 增量补建（检测 `tag_maps_built` 标志）

构建耗时约 3-4 秒，仅首次运行或数据库迁移后触发。
