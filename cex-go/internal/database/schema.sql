-- cex 交易所数据库表结构。所有金额/数量统一 DECIMAL(30,8) 精确存储。

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS symbols (
    symbol            VARCHAR(32)  NOT NULL PRIMARY KEY,
    base              VARCHAR(16)  NOT NULL,
    quote             VARCHAR(16)  NOT NULL,
    reference_price   DECIMAL(30,8) NOT NULL DEFAULT 0,
    price_precision   INT NOT NULL DEFAULT 8,
    quantity_precision INT NOT NULL DEFAULT 8
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS balances (
    id        BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id   BIGINT UNSIGNED NOT NULL,
    asset     VARCHAR(16)  NOT NULL,
    available DECIMAL(30,8) NOT NULL DEFAULT 0,
    frozen    DECIMAL(30,8) NOT NULL DEFAULT 0,
    UNIQUE KEY uk_user_asset (user_id, asset),
    KEY idx_user (user_id),
    CONSTRAINT fk_balance_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS orders (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id         BIGINT UNSIGNED NOT NULL,
    symbol          VARCHAR(32)  NOT NULL,
    side            ENUM('buy','sell') NOT NULL,
    type            ENUM('limit','market') NOT NULL,
    price           DECIMAL(30,8) NOT NULL DEFAULT 0,
    quantity        DECIMAL(30,8) NOT NULL,
    filled_quantity DECIMAL(30,8) NOT NULL DEFAULT 0,
    status          ENUM('open','partial','filled','canceled') NOT NULL DEFAULT 'open',
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_user_status (user_id, status),
    KEY idx_symbol_status (symbol, status),
    CONSTRAINT fk_order_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS trades (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    symbol       VARCHAR(32)  NOT NULL,
    price        DECIMAL(30,8) NOT NULL,
    quantity     DECIMAL(30,8) NOT NULL,
    buy_order_id BIGINT UNSIGNED NOT NULL,
    sell_order_id BIGINT UNSIGNED NOT NULL,
    buyer_id     BIGINT UNSIGNED NOT NULL,
    seller_id    BIGINT UNSIGNED NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_symbol (symbol),
    KEY idx_buyer (buyer_id),
    KEY idx_seller (seller_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- C2C 法币订单：买币页以 CNY 通过支付宝/微信买入或卖出某个币种，等待线下转账后放币。
-- 不参与撮合、不占用 balances，用户的人民币在平台账本之外流转。
-- 注意：本文件由 migrate() 按分号切分逐条执行，且每次启动都会重跑，故只允许
-- CREATE TABLE IF NOT EXISTS 形式的追加语句，且注释与字符串中不得出现分号。
CREATE TABLE IF NOT EXISTS c2c_orders (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_no   VARCHAR(32)  NOT NULL,
    user_id    BIGINT UNSIGNED NOT NULL,
    asset      VARCHAR(16)  NOT NULL,
    fiat       VARCHAR(8)   NOT NULL DEFAULT 'CNY',
    side       ENUM('buy','sell') NOT NULL DEFAULT 'buy',
    price      DECIMAL(30,8) NOT NULL DEFAULT 0,
    quantity   DECIMAL(30,8) NOT NULL,
    amount     DECIMAL(30,8) NOT NULL,
    pay_method ENUM('alipay','wechat') NOT NULL,
    status     ENUM('pending','paid','completed','canceled','expired') NOT NULL DEFAULT 'pending',
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_c2c_order_no (order_no),
    KEY idx_c2c_user_status (user_id, status),
    CONSTRAINT fk_c2c_order_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 用户展示资料：聊天窗、订单页显示的昵称。users 表只有邮箱，且已建表不能 ALTER，
-- 所以单独一张一对一表。没有资料行时按邮箱前缀兜底。
CREATE TABLE IF NOT EXISTS user_profiles (
    user_id      BIGINT UNSIGNED NOT NULL PRIMARY KEY,
    display_name VARCHAR(64) NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_user_profile_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- C2C 订单参与双方。订单表只有一个 user_id（下单人），真实聊天需要知道对手是谁，
-- 所以把买卖双方各写一行。creator 的 role 由订单 side 决定，对手方取相反角色。
-- 老订单没有参与方行时，服务层会按订单 side 懒补（见 ensureC2CMembers）。
CREATE TABLE IF NOT EXISTS c2c_order_members (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_no   VARCHAR(32) NOT NULL,
    user_id    BIGINT UNSIGNED NOT NULL,
    role       ENUM('buyer','seller') NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_member_order_user (order_no, user_id),
    KEY idx_member_user (user_id),
    CONSTRAINT fk_member_order FOREIGN KEY (order_no) REFERENCES c2c_orders(order_no) ON DELETE CASCADE,
    CONSTRAINT fk_member_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- C2C 订单聊天消息。sender_id 允许为空：系统提示不是任何人发的。
-- kind=text 时 content 是正文，kind=image 时 content 是本站上传接口返回的图片 URL。
CREATE TABLE IF NOT EXISTS c2c_messages (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_no   VARCHAR(32) NOT NULL,
    sender_id  BIGINT UNSIGNED NULL,
    kind       ENUM('text','image','system') NOT NULL DEFAULT 'text',
    content    TEXT NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    KEY idx_msg_order_id (order_no, id),
    CONSTRAINT fk_msg_order FOREIGN KEY (order_no) REFERENCES c2c_orders(order_no) ON DELETE CASCADE,
    CONSTRAINT fk_msg_sender FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 已读位置：每个用户在每个订单上读到哪条消息。未读数由它和消息表实时算，
-- 不另存计数，避免两处状态不同步。
CREATE TABLE IF NOT EXISTS c2c_read_state (
    order_no     VARCHAR(32) NOT NULL,
    user_id      BIGINT UNSIGNED NOT NULL,
    last_read_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (order_no, user_id),
    CONSTRAINT fk_read_order FOREIGN KEY (order_no) REFERENCES c2c_orders(order_no) ON DELETE CASCADE,
    CONSTRAINT fk_read_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 闪兑成交记录。source=okx 表示报价与成交都来自 OKX 私有接口，
-- source=demo 表示只在本站账本内结算（未配置 OKX 凭据时的降级模式）。
-- 同样遵守本文件的追加规则：只允许 CREATE TABLE IF NOT EXISTS，注释里不能有分号。
CREATE TABLE IF NOT EXISTS swap_orders (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    swap_no     VARCHAR(32)  NOT NULL,
    user_id     BIGINT UNSIGNED NOT NULL,
    from_ccy    VARCHAR(16)  NOT NULL,
    to_ccy      VARCHAR(16)  NOT NULL,
    from_amount DECIMAL(30,8) NOT NULL,
    to_amount   DECIMAL(30,8) NOT NULL,
    rate        DECIMAL(30,16) NOT NULL,
    source      ENUM('okx','demo') NOT NULL,
    okx_trade_id VARCHAR(64) NULL,
    status      ENUM('filled') NOT NULL DEFAULT 'filled',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_swap_no (swap_no),
    KEY idx_swap_user (user_id, id),
    CONSTRAINT fk_swap_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- P2P 广告：认证商家发布的可交易广告。side 是「吃单方」的方向，
-- buy 表示用户可以买入该币种（商家卖出），sell 表示用户可以卖出（商家买入）。
-- quantity 是广告总量，可用量由未结束的 P2P 订单实时计算，不单独落库。
-- 遵守本文件的追加规则：只允许 CREATE TABLE IF NOT EXISTS，注释里不能有分号。
CREATE TABLE IF NOT EXISTS p2p_ads (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT UNSIGNED NOT NULL,
    asset       VARCHAR(16)  NOT NULL,
    fiat        VARCHAR(8)   NOT NULL DEFAULT 'CNY',
    side        ENUM('buy','sell') NOT NULL,
    price       DECIMAL(30,8) NOT NULL,
    quantity    DECIMAL(30,8) NOT NULL,
    min_amount  DECIMAL(30,8) NOT NULL,
    max_amount  DECIMAL(30,8) NOT NULL,
    pay_methods VARCHAR(64)  NOT NULL DEFAULT 'alipay,wechat',
    status      ENUM('active','paused') NOT NULL DEFAULT 'active',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_p2p_ads_query (status, side, asset, id),
    CONSTRAINT fk_p2p_ad_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- P2P 商家展示数据：完成单数、好评率、平均放币时长。
-- 没有统计行的商家按新商家展示，不影响广告本身。
CREATE TABLE IF NOT EXISTS p2p_merchant_stats (
    user_id             BIGINT UNSIGNED NOT NULL PRIMARY KEY,
    completed_orders    INT NOT NULL DEFAULT 0,
    completion_rate     DECIMAL(5,2) NOT NULL DEFAULT 100,
    avg_release_minutes INT NOT NULL DEFAULT 0,
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_p2p_stats_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- P2P 订单与广告的对应关系。下单时写入一行，用于计算广告已占用额度。
-- 订单取消或超时后状态变化，可用量随查询自动恢复，不需要回写广告表。
CREATE TABLE IF NOT EXISTS c2c_order_ads (
    order_no   VARCHAR(32) NOT NULL PRIMARY KEY,
    ad_id      BIGINT UNSIGNED NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_c2c_order_ads_ad (ad_id),
    CONSTRAINT fk_order_ads_order FOREIGN KEY (order_no) REFERENCES c2c_orders(order_no) ON DELETE CASCADE,
    CONSTRAINT fk_order_ads_ad FOREIGN KEY (ad_id) REFERENCES p2p_ads(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 法币充值/提现记录。充值记为 deposit，提现记为 withdraw，币种固定 CNY，
-- 余额落在 balances 表中 asset='CNY' 的那一行。本演示口径下两种操作都在提交时
-- 即时完成并直接加减可用余额，因此 status 写入 completed，pending/failed/canceled
-- 是预留给后续工单流转的值。account_* 是提现收款账户，充值时留空。
-- 遵守本文件的追加规则：只允许 CREATE TABLE IF NOT EXISTS，注释里不能有分号。
CREATE TABLE IF NOT EXISTS fiat_orders (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_no     VARCHAR(32)  NOT NULL,
    user_id      BIGINT UNSIGNED NOT NULL,
    kind         ENUM('deposit','withdraw') NOT NULL,
    fiat         VARCHAR(8)   NOT NULL DEFAULT 'CNY',
    amount       DECIMAL(30,8) NOT NULL,
    fee          DECIMAL(30,8) NOT NULL DEFAULT 0,
    net_amount   DECIMAL(30,8) NOT NULL,
    pay_method   ENUM('bank','alipay','wechat') NOT NULL,
    account_name VARCHAR(64)  NOT NULL DEFAULT '',
    account_no   VARCHAR(64)  NOT NULL DEFAULT '',
    bank_name    VARCHAR(64)  NOT NULL DEFAULT '',
    status       ENUM('completed','pending','failed','canceled') NOT NULL DEFAULT 'completed',
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_fiat_order_no (order_no),
    KEY idx_fiat_user_kind (user_id, kind, id),
    CONSTRAINT fk_fiat_order_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 一键买币订单。channel 记录用户选择的支付渠道，三个站内/演示渠道在这里落单，
-- P2P 渠道不写本表（它复用 c2c_orders，订单号与跳转地址都以 C2C 单为准）。
-- amount 是币价金额，fee 是渠道手续费，pay_total 是用户实际支付的法币总额。
-- status=completed 表示演示口径下已即时放币，pending 预留给后续审核或异步到账。
-- 遵守本文件的追加规则：只允许 CREATE TABLE IF NOT EXISTS，注释里不能有分号。
CREATE TABLE IF NOT EXISTS buy_orders (
    id         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    order_no   VARCHAR(32)  NOT NULL,
    user_id    BIGINT UNSIGNED NOT NULL,
    channel    ENUM('fiat_balance','bank_card','third_party') NOT NULL,
    asset      VARCHAR(16)  NOT NULL,
    fiat       VARCHAR(8)   NOT NULL DEFAULT 'CNY',
    price      DECIMAL(30,8) NOT NULL,
    quantity   DECIMAL(30,8) NOT NULL,
    amount     DECIMAL(30,8) NOT NULL,
    fee        DECIMAL(30,8) NOT NULL DEFAULT 0,
    pay_total  DECIMAL(30,8) NOT NULL,
    pay_method VARCHAR(32)  NOT NULL DEFAULT '',
    status     ENUM('completed','pending') NOT NULL DEFAULT 'completed',
    ref_no     VARCHAR(64)  NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_buy_order_no (order_no),
    KEY idx_buy_user (user_id, id),
    CONSTRAINT fk_buy_order_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Sumsub 实名认证结果。userId 就是本站 users.id，作为 applicant 的 externalUserId。
-- status 是归一化后的展示状态（not_started/pending/approved/resubmission/rejected），
-- 原始 reviewAnswer 与 rejectLabels 一并保留，便于排查拒绝原因。
-- 遵守本文件的追加规则：只允许 CREATE TABLE IF NOT EXISTS，注释里不能有分号。
CREATE TABLE IF NOT EXISTS kyc_profiles (
    user_id       BIGINT UNSIGNED NOT NULL PRIMARY KEY,
    applicant_id  VARCHAR(64)  NOT NULL DEFAULT '',
    level_name    VARCHAR(64)  NOT NULL DEFAULT '',
    status        VARCHAR(24)  NOT NULL DEFAULT 'not_started',
    review_answer VARCHAR(16)  NOT NULL DEFAULT '',
    reject_labels VARCHAR(512) NOT NULL DEFAULT '',
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT fk_kyc_profile_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
