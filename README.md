# Kartago — 用 Go + React 重写的 OpenCart 风格独立站

> **Kartago**，发音 `/kɑːrˈtɑːɡoʊ/`（"卡-塔-构"，重音在 TA）。
> 名字三层含义：① `kart`（卡丁车）延续原 GoCart 的双关；② 尾音 `go` 致敬 Go 语言；
> ③ Kartago 是迦太基（Carthage）的德语/北欧拼法 —— 古代地中海商业帝国，愿这个引擎也能承载商业。

学习 OpenCart（PHP 老牌开源电商）的架构与数据模型，用 **Go (Gin + GORM) + React (Vite)** 重写的完整电商系统。

## 功能总览

**商城前台**（http://localhost:5173）
- 商品目录：多级分类树、品牌筛选、价格区间、关键词搜索、排序分页
- 商品详情：图集、规格选项（加价/必选）、限时特价、数量阶梯价、库存状态、相关推荐、评价（评分/审核制）
- 购物车：游客/登录用户双模式、同款合并、实时计价、免邮进度条
- 结算下单：地址快照、银行转账/货到付款、优惠券（百分比/固定额、门槛、仅登录）、事务下单（库存扣减/券核销/订单流水）
- 账户中心：注册登录(JWT)、资料、地址簿、订单历史+状态流水、取消订单、申请退货、写评价
- **多语言**（zh-cn / en-gb）**多币种**（CNY/USD/EUR，展示换算、下单落币种快照）
- **多主题**：极简奢华 LV（默认，黑白方角宽字距）/ 海洋蓝 / 新鲜绿 / 暗夜黑 / 活力橙，后台设置页一键切换（`config_theme`，OpenCart 同名设置项），前台 CSS 变量令牌 `[data-theme]` 全站换肤
- **可配置支付方式**：后台 → 设置 → 支付方式卡，可启用/停用、排序、双语名称与说明（内置 WhatsApp 下单 / 银行转账 / 货到付款，可新增如 Stripe）；结算页动态渲染，停用的方式下单时服务端一并拦截
- **多语言管理**：后台 → 设置 → 多语言卡，启用/停用即控制前台语言选择器（`languages.status`）；新增语言后补充对应译文即可生效
- **WhatsApp 下单付款**：支付方式首选 WhatsApp（号码后台可配 `whatsapp_number`），下单后订单页一键唤起 `wa.me` 并预填订单号/金额/收货人摘要

**后台管理**（http://localhost:5174，admin/admin123）
- 工作台：销售汇总卡片 + 近30天趋势图(ECharts) + 待办
- 商品管理：双语 CRUD、图片上传、上下架、分类/品牌关联
- 分类管理：两级分类 + category_path 祖先链（OpenCart 模式）
- 订单管理：搜索/筛选、详情（商品快照+totals+状态流水）、状态流转
- 客户管理：列表（订单数统计）、详情（地址簿+订单）
- 优惠券 / 退货审批 / 评价审核
- 报表：日销售额、商品浏览排行、低库存预警
- 设置：店铺信息、运费/免邮/低库存阈值、币种汇率、管理员账号

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.27 · Gin · GORM · MySQL · JWT · bcrypt · shopspring/decimal |
| 商城前台 | React 19 · Vite · Tailwind CSS 4 · react-i18next · react-router 7 |
| 后台管理 | React 19 · Vite · Ant Design 5 · ECharts |

## 快速开始

```bash
# 1. 准备 MySQL（本机 3306，root 无密码即可；可用环境变量覆盖）
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS gocart CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 2. 启动后端（首次启动自动建表 + 灌入双语演示数据）
cd backend
go run ./cmd/server            # :8080，日志会打印种子账号

# 3. 商城前台
cd frontend/shop && npm install && npm run dev   # :5173

# 4. 后台管理
cd frontend/admin && npm install && npm run dev  # :5174
```

**演示账号**

| 端 | 账号 | 密码 |
|---|---|---|
| 后台管理 | `admin` | `admin123` |
| 商城客户 | `demo@kartago.dev` | `demo1234` |
| 优惠券 | `NEW10`（登录用户9折）、`SAVE50`（满300减50） | — |

**环境变量**：`DB_HOST` `DB_PORT` `DB_USER` `DB_PASSWORD` `DB_NAME` `SERVER_PORT` `JWT_SECRET` `UPLOAD_DIR` `CORS_ORIGINS`（均有开发默认值）

**对象存储**（后台图片上传目的地，`STORAGE_DRIVER` 三选一，缺省自动：配了 `SUPABASE_URL` 走 Supabase，否则本地盘）：

| Driver | 环境变量 | 说明 |
|---|---|---|
| `local` | `UPLOAD_DIR` | 本地 `uploads/`，Go 进程经 `/uploads` 提供，适合单机 VPS |
| `s3` | `S3_ENDPOINT` `S3_REGION` `S3_BUCKET` `S3_ACCESS_KEY` `S3_SECRET_KEY`，可选 `S3_PUBLIC_BASE`（CDN 域名）、`S3_PATH_STYLE=1`（MinIO） | 走 minio-go 的 **S3 兼容协议**，AWS S3 / 阿里云 OSS / 腾讯 COS / Cloudflare R2 / 自建 MinIO 通吃，无需各厂商 SDK |
| `supabase` | `SUPABASE_URL` `SUPABASE_SERVICE_KEY` `SUPABASE_BUCKET` | 遗留路径，现有云部署继续可用 |

## 多时区设计

- **存储一律 UTC**：MySQL DSN 固定 `loc=UTC`（PG/Timestamptz 天然 UTC），`created_at`、订单流水、发货时间等全部落 UTC，时区只存在于展示层
- **传输 ISO8601**：API 输出 RFC3339（`2026-01-01T00:00:00Z`），带时区语义
- **渲染在客户端**：前台/后台都用浏览器 `new Date(iso).toLocaleString()` —— 发货时间、订单流水对每个地区的用户自动显示当地时刻
- 迁移注意：旧库若曾以本地时区（`loc=Local`）写入，切换后读数会差一个时区偏移；演示数据无妨，生产请一次性 `UPDATE ... + INTERVAL` 修正或重建

## 沟通转化层（询盘即线索）

独立站的转化一半在购物车、另一半在**沟通**。Kartago 内置一条完整的询盘→跟进链路：

- **留资入口**：商品页"获取项目报价"表单 → `inquiries` 落库，后台「询价线索」统一管理（新线索/已联系/已成交/已关闭）
- **跟进时间线**：后台点开任意线索即可记录每次沟通（谁、何时、说了什么）；**AI 自动回复也会作为时间线条目存档**，客服看得见 AI 说了什么
- **新线索邮件提醒**：配置 SMTP 后，每条新询盘即时推送到 `LEAD_NOTIFY_TO` 邮箱 —— 询盘不漏接
- **AI 自动应答**（可选）：配置 LLM 后，客户留了邮箱的询盘会收到一封"初步回应 + 追问需求"的自动邮件，把"24 小时响应"压缩到"1 分钟"
- **在线聊天聚合**（可选）：配置 `chatwoot_base_url` + `chatwoot_website_token` 后前台自动加载 [Chatwoot](https://www.chatwoot.com) widget（自托管，聚合 WhatsApp/Facebook/Telegram/LINE 网页聊天）

对应环境变量（全部可选，不配则功能静默关闭，不影响商城运行）：

| 变量 | 说明 |
|---|---|
| `SMTP_HOST` `SMTP_PORT` `SMTP_USER` `SMTP_PASS` `SMTP_FROM` | 发件账户（465 隐式 TLS / 587 STARTTLS 自动适配） |
| `LEAD_NOTIFY_TO` | 新线索提醒的收件邮箱 |
| `LLM_BASE_URL` `LLM_API_KEY` `LLM_MODEL` | OpenAI 兼容接口（OpenAI/DeepSeek/GLM/Ark/本地 vLLM 均可） |
| `chatwoot_base_url` `chatwoot_website_token`（settings 表，后台可直接改） | Chatwoot 接入 |
| `delivery_estimate`（settings 表） | 详情页交付周期文案，如 "2–6 周交付 · 合同保障" |

## 目录结构

```
backend/
├── cmd/server/            # 入口：连接 → AutoMigrate → Seed → 路由
├── internal/
│   ├── config/            # 环境变量配置
│   ├── models/            # 33 张表，对齐 OpenCart oc_* 设计
│   ├── database/          # 连接/迁移/双语种子（商品SVG占位图生成）
│   ├── middleware/        # JWT(客户/管理员双scope)、语言协商、CORS白名单
│   ├── services/          # 目录/定价/购物车/结算/订单/评价/退货/报表
│   └── api/
│       ├── shop/          # 买家端 /api/v1
│       └── admin/         # 管理端 /api/admin
└── uploads/               # 图片（种子生成SVG占位图）

frontend/shop/             # 买家商城 SPA
frontend/admin/            # 后台管理 SPA
```

## OpenCart 对照表（学到哪、怎么改）

| OpenCart 原设计 | Kartago 实现 |
|---|---|
| `oc_product` + `oc_product_description`（per-language 描述表） | 同构：`products` + `product_descriptions`，Accept-Language/?lang 协商 |
| `oc_category_path`（祖先链，面包屑/子树过滤） | 同构：`category_paths(category_id, path_id, level)`，列表查询 join 两层 |
| `oc_product_special` / `oc_product_discount` | 同构：限时特价 + 数量阶梯价，结算时取最优价（`priceForQuantity`） |
| `oc_option` / `oc_product_option_value`（+价/前缀） | 同构：规格模板 + 商品选项值（+/- 价差、merge 签名去重） |
| `oc_cart`（customer_id 或 session_id） | 同构：游客 `X-Session-Token` / 登录 customer 双模式，同款合并 |
| 结算 order_totals（sub_total/shipping/coupon/total） | 同构：`order_totals` 四行，OpenCart 语义 |
| `oc_order_history` 状态流水 | 同构：状态机 Pending→Processing→Shipped→Complete/Canceled，取消恢复库存 |
| `oc_coupon`（percent/fixed、门槛、logged） | 同构 + total_used 核销计数 |
| `oc_review`（默认审核制） | 同构：提交后 pending，后台审核后前台可见 |
| `oc_return` | 同构：pending→approved/rejected→refunded 状态机 |
| `oc_currency`（汇率换算展示，下单落币种快照） | 同构：`currency_value` 落单，展示层换算 |
| `config_theme`（后台切换 storefront 主题） | 同构：settings 表 `config_theme` + 前台 CSS 变量 `[data-theme]` 令牌（lv/blue/green/dark/warm 五套） |
| —（OpenCart 无此模式） | **WhatsApp 下单付款**：`paymentCode=whatsapp`，订单页 `wa.me/<号码>?text=<订单摘要>` 深链，号码存 `settings.whatsapp_number` |
| ocmod/vQmod 插件市场 | 未实现（一期范围外） |

**主要简化**：国家/省份改为字符串字段（原为 240 国 lookup 表）、税费体系未实现、支付为银行转账/货到付款留桩（网关可扩展）。

## 验证过的核心链路

- 游客/登录下单：规格加价 → 阶梯价（5件79元档）→ 免邮 → 优惠券 → 库存扣减 → 订单四行 totals → 券核销计数
- 评价：提交 → 后台审核 → 前台可见（评分聚合）
- 退货：订单行申请 → 后台审批 → 退款关闭
- 多语言/多币种：分类/商品英文名、$ 价格换算、下单币种快照
- 权限：客户/管理员 JWT 双 scope，越权访问 401/403

## 生产部署提示

- `GIN_MODE=release` + 自定义 `JWT_SECRET`
- 前端 `npm run build` 产物可由 Nginx 托管，`/api` 反代到 :8080
- 图片上传目录持久化（`UPLOAD_DIR`）

**单机 VPS 参考**（脱离 Vercel+Supabase 的自托管路线）：

```
nginx (443, TLS)
├─ /          → frontend/{shop,admin}/dist（纯静态）
├─ /api/      → Go :8080（单二进制，systemd/docker）
├─ /uploads/  → Go :8080（本地磁盘，volume 持久化 + 备份）
├─ /covers/   → Go :8080（种子封面内挂）
└─ MySQL/PostgreSQL（DB_DRIVER 切换，方言自动分支）
```

- 文件存储：不配 `SUPABASE_*`/`S3_*` 即自动落本地磁盘；想用对象存储填 S3 段即可（含 OSS/COS/R2）
- 从云上迁移注意：Supabase 模式下 DB 存的是完整 URL，迁本地前需把 Storage 对象拉进 `uploads/` 并批量替换 DB 中的 URL 字段

## License

[MIT](LICENSE) © 2026 爱编程网络科技有限公司 — 自由使用、修改、商用；请保留版权声明。
