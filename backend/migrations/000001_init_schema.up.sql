-- ============================================================================
-- 速达3000 ERP - 完整数据库结构
-- 000001_init_schema.up.sql
-- ============================================================================
-- 设计依据：snap/速达3000-PostgreSQL数据库设计.md
-- 所有金额用 NUMERIC(18,2) 显示精度、NUMERIC(18,4) 计算精度
-- 所有时间戳用 TIMESTAMPTZ
-- 所有软删字段 enabled BOOLEAN DEFAULT TRUE
-- ============================================================================

-- 启用扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ----------------------------------------------------------------------------
-- 一、基础资料域
-- ----------------------------------------------------------------------------

-- 1.1 分支机构
CREATE TABLE branch (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(100) NOT NULL,
    is_head       BOOLEAN      NOT NULL DEFAULT FALSE,
    address       VARCHAR(255),
    phone         VARCHAR(50),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE branch IS '分支机构（多分支机构）';

-- 1.2 部门
CREATE TABLE department (
    id            BIGSERIAL    PRIMARY KEY,
    branch_id     BIGINT       NOT NULL REFERENCES branch(id),
    code          VARCHAR(20)  NOT NULL,
    name          VARCHAR(50)  NOT NULL,
    parent_id     BIGINT       REFERENCES department(id),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (branch_id, code)
);
COMMENT ON TABLE department IS '部门';
CREATE INDEX idx_department_branch ON department(branch_id);
CREATE INDEX idx_department_parent ON department(parent_id);

-- 1.3 职员（业务员复用此表）
CREATE TABLE employee (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(50)  NOT NULL,
    gender        CHAR(1)      NOT NULL CHECK (gender IN ('M','F')),
    category      VARCHAR(20)  NOT NULL DEFAULT '业务员',
    department_id BIGINT       REFERENCES department(id),
    branch_id     BIGINT       REFERENCES branch(id),
    is_salesman   BOOLEAN      NOT NULL DEFAULT TRUE,
    mobile        VARCHAR(50),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE employee IS '职员（兼业务员）';
CREATE INDEX idx_employee_branch ON employee(branch_id);
CREATE INDEX idx_employee_dept   ON employee(department_id);

-- 1.3.1 系统用户（员工 1:1 关联）
CREATE TABLE sys_user (
    id            BIGSERIAL    PRIMARY KEY,
    employee_id   BIGINT       NOT NULL UNIQUE REFERENCES employee(id),
    username      VARCHAR(50)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(20)  NOT NULL DEFAULT 'admin',
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE sys_user IS '系统用户（登录账号）';

-- 1.4 地区（树形）
CREATE TABLE region (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(50)  NOT NULL,
    parent_id     BIGINT       REFERENCES region(id),
    level         SMALLINT     NOT NULL DEFAULT 1, -- 1省 2市 3区/县 4镇/街道
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE region IS '地区资料（树形）';
CREATE INDEX idx_region_parent ON region(parent_id);

-- 1.5 商品分类（树形）
CREATE TABLE product_category (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(50)  NOT NULL,
    parent_id     BIGINT       REFERENCES product_category(id),
    is_leaf       BOOLEAN      NOT NULL DEFAULT TRUE,
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE product_category IS '商品分类（树形）';
CREATE INDEX idx_product_category_parent ON product_category(parent_id);

-- 1.6 商品单位
CREATE TABLE unit (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(20)  NOT NULL,
    is_base       BOOLEAN      NOT NULL DEFAULT FALSE,
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE unit IS '商品计量单位';

-- 1.7 仓库
CREATE TABLE warehouse (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(50)  NOT NULL,
    branch_id     BIGINT       REFERENCES branch(id),
    manager_id    BIGINT       REFERENCES employee(id),
    is_default    BOOLEAN      NOT NULL DEFAULT FALSE,
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE warehouse IS '仓库';
CREATE INDEX idx_warehouse_branch ON warehouse(branch_id);

-- 1.8 商品档案
CREATE TABLE product (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(32)  NOT NULL UNIQUE,
    name          VARCHAR(100) NOT NULL,
    spec          VARCHAR(50),
    short_name    VARCHAR(50),
    category_id   BIGINT       NOT NULL REFERENCES product_category(id),
    attribute     VARCHAR(20)  NOT NULL DEFAULT '库存商品',
    base_unit_id  BIGINT       NOT NULL REFERENCES unit(id),
    cost_method   VARCHAR(20)  NOT NULL DEFAULT '移动加权法',
    batch_managed BOOLEAN      NOT NULL DEFAULT FALSE,
    purchase_price NUMERIC(18,4) NOT NULL DEFAULT 0,
    sale_price    NUMERIC(18,4) NOT NULL DEFAULT 0,
    min_stock     NUMERIC(18,4) NOT NULL DEFAULT 0,
    max_stock     NUMERIC(18,4),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    remark        TEXT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE product IS '商品档案';
CREATE INDEX idx_product_category ON product(category_id);

-- 1.8.1 商品多单位
CREATE TABLE product_unit (
    id            BIGSERIAL    PRIMARY KEY,
    product_id    BIGINT       NOT NULL REFERENCES product(id) ON DELETE CASCADE,
    unit_id       BIGINT       NOT NULL REFERENCES unit(id),
    is_base       BOOLEAN      NOT NULL DEFAULT FALSE,
    conversion    NUMERIC(18,4) NOT NULL DEFAULT 1, -- 1 基本 = conversion 此单位
    purchase_price NUMERIC(18,4),
    sale_price    NUMERIC(18,4),
    is_default    BOOLEAN      NOT NULL DEFAULT FALSE,
    UNIQUE (product_id, unit_id)
);
COMMENT ON TABLE product_unit IS '商品多单位换算';

-- 1.9 客户档案
CREATE TABLE customer (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(100) NOT NULL,
    full_name     VARCHAR(200),
    unit_type     VARCHAR(20)  NOT NULL DEFAULT '市区',
    region_id     BIGINT       REFERENCES region(id),
    branch_id     BIGINT       REFERENCES branch(id),
    contact_person VARCHAR(50),
    phone         VARCHAR(50),
    fax           VARCHAR(50),
    address       VARCHAR(255),
    credit_limit  NUMERIC(18,2) NOT NULL DEFAULT 0,
    is_supplier   BOOLEAN      NOT NULL DEFAULT FALSE,
    default_price_level VARCHAR(20),
    default_salesman_id BIGINT REFERENCES employee(id),
    settlement_type VARCHAR(20) NOT NULL DEFAULT '现金',
    tax_no        VARCHAR(50),
    bank_account  VARCHAR(50),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE customer IS '客户档案';
CREATE INDEX idx_customer_region ON customer(region_id);
CREATE INDEX idx_customer_branch ON customer(branch_id);

-- 1.10 供应商档案
CREATE TABLE supplier (
    id            BIGSERIAL    PRIMARY KEY,
    code          VARCHAR(20)  NOT NULL UNIQUE,
    name          VARCHAR(100) NOT NULL,
    full_name     VARCHAR(200),
    unit_type     VARCHAR(20)  NOT NULL DEFAULT '市区',
    region_id     BIGINT       REFERENCES region(id),
    branch_id     BIGINT       REFERENCES branch(id),
    contact_person VARCHAR(50),
    phone         VARCHAR(50),
    fax           VARCHAR(50),
    address       VARCHAR(255),
    is_customer   BOOLEAN      NOT NULL DEFAULT FALSE,
    default_purchaser_id BIGINT REFERENCES employee(id),
    settlement_type VARCHAR(20) NOT NULL DEFAULT '现金',
    tax_no        VARCHAR(50),
    bank_account  VARCHAR(50),
    enabled       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE supplier IS '供应商档案';
CREATE INDEX idx_supplier_region ON supplier(region_id);

-- ----------------------------------------------------------------------------
-- 二、库存域
-- ----------------------------------------------------------------------------

-- 2.1 库存余额（按商品+仓库+批号）
CREATE TABLE stock_balance (
    id            BIGSERIAL    PRIMARY KEY,
    product_id    BIGINT       NOT NULL REFERENCES product(id),
    warehouse_id  BIGINT       NOT NULL REFERENCES warehouse(id),
    batch_no      VARCHAR(50),
    production_date DATE,
    expire_date   DATE,
    quantity      NUMERIC(18,4) NOT NULL DEFAULT 0,
    cost_price    NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_cost    NUMERIC(18,4) NOT NULL DEFAULT 0,
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    UNIQUE (product_id, warehouse_id, batch_no, production_date, expire_date)
);
COMMENT ON TABLE stock_balance IS '库存余额表（按商品+仓库+批号）';
CREATE INDEX idx_stock_product   ON stock_balance(product_id);
CREATE INDEX idx_stock_warehouse ON stock_balance(warehouse_id);

-- 2.2 库存移动流水
CREATE TABLE stock_movement (
    id              BIGSERIAL    PRIMARY KEY,
    movement_no     VARCHAR(50)  NOT NULL UNIQUE,
    movement_type   VARCHAR(20)  NOT NULL, -- PURCHASE_IN/PURCHASE_RETURN/SALE_OUT/SALE_RETURN/ADJUST
    source_type     VARCHAR(20)  NOT NULL, -- PO/CT/SO/ST/CS/ADJ
    source_id       BIGINT       NOT NULL,
    source_no       VARCHAR(50)  NOT NULL,
    product_id      BIGINT       NOT NULL REFERENCES product(id),
    warehouse_id    BIGINT       NOT NULL REFERENCES warehouse(id),
    batch_no        VARCHAR(50),
    production_date DATE,
    expire_date     DATE,
    quantity        NUMERIC(18,4) NOT NULL,
    unit_id         BIGINT       REFERENCES unit(id),
    cost_price      NUMERIC(18,4) NOT NULL,
    total_cost      NUMERIC(18,4) NOT NULL,
    sale_price      NUMERIC(18,4),
    ref_movement_id BIGINT       REFERENCES stock_movement(id),
    biz_date        DATE         NOT NULL,
    operator_id     BIGINT       REFERENCES employee(id),
    remark          TEXT,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE stock_movement IS '库存移动流水（所有进出库动作的可追溯记录）';
CREATE INDEX idx_mv_product   ON stock_movement(product_id);
CREATE INDEX idx_mv_warehouse ON stock_movement(warehouse_id);
CREATE INDEX idx_mv_source    ON stock_movement(source_type, source_id);
CREATE INDEX idx_mv_date      ON stock_movement(biz_date);

-- ----------------------------------------------------------------------------
-- 三、单据域（统一抽象）
-- ----------------------------------------------------------------------------

-- 3.1 单据主表
CREATE TABLE doc_header (
    id                BIGSERIAL    PRIMARY KEY,
    doc_type          VARCHAR(20)  NOT NULL, -- PO/CT/SO/ST/CS
    doc_no            VARCHAR(50)  NOT NULL UNIQUE,
    biz_date          DATE         NOT NULL,
    accounting_period VARCHAR(7)   NOT NULL, -- YYYY-MM
    branch_id         BIGINT       REFERENCES branch(id),
    warehouse_id      BIGINT       REFERENCES warehouse(id),
    party_type        VARCHAR(10)  NOT NULL CHECK (party_type IN ('CUSTOMER','SUPPLIER')),
    party_id          BIGINT       NOT NULL,
    party_name        VARCHAR(100) NOT NULL,
    invoice_type      VARCHAR(20)  NOT NULL DEFAULT '收据',
    contact_person    VARCHAR(50),
    phone             VARCHAR(50),
    fax               VARCHAR(50),
    delivery_addr     VARCHAR(255),
    doc_discount      NUMERIC(8,4) NOT NULL DEFAULT 100, -- 100=不打折
    ticket_no         VARCHAR(50),
    invoice_amount    NUMERIC(18,2) NOT NULL DEFAULT 0,
    payment_term_days INT,
    payment_due_date  DATE,
    party_ar_amount   NUMERIC(18,2) NOT NULL DEFAULT 0,
    refund_type       VARCHAR(20),
    payment_method    VARCHAR(20),
    payment_account   VARCHAR(50),
    source_doc_type   VARCHAR(20),
    source_doc_id     BIGINT       REFERENCES doc_header(id),
    source_doc_no     VARCHAR(50),
    status            VARCHAR(20)  NOT NULL DEFAULT 'DRAFT', -- DRAFT/SAVED/POSTED/VOID/CLOSED
    posted_at         TIMESTAMPTZ,
    department_id     BIGINT       REFERENCES department(id),
    salesman_id       BIGINT       REFERENCES employee(id),
    operator_id       BIGINT       REFERENCES employee(id),
    summary           VARCHAR(500),
    total_qty         NUMERIC(18,4) NOT NULL DEFAULT 0,
    total_amount      NUMERIC(18,2) NOT NULL DEFAULT 0,
    total_tax         NUMERIC(18,2) NOT NULL DEFAULT 0,
    final_amount      NUMERIC(18,2) NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    created_by        BIGINT,
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_by        BIGINT,
    version           INT          NOT NULL DEFAULT 1
);
COMMENT ON TABLE doc_header IS '业务单据主表（采购/销售/退货通用）';
CREATE INDEX idx_doc_type_date ON doc_header(doc_type, biz_date);
CREATE INDEX idx_doc_party     ON doc_header(party_type, party_id);
CREATE INDEX idx_doc_status    ON doc_header(status);
CREATE INDEX idx_doc_source    ON doc_header(source_doc_type, source_doc_id);

-- 3.2 单据明细
CREATE TABLE doc_line (
    id              BIGSERIAL    PRIMARY KEY,
    doc_id          BIGINT       NOT NULL REFERENCES doc_header(id) ON DELETE CASCADE,
    line_no         INT          NOT NULL,
    product_id      BIGINT       NOT NULL REFERENCES product(id),
    product_code    VARCHAR(32)  NOT NULL,
    product_name    VARCHAR(100) NOT NULL,
    spec            VARCHAR(50),
    unit_id         BIGINT       REFERENCES unit(id),
    unit_name       VARCHAR(20),
    quantity        NUMERIC(18,4) NOT NULL,
    original_price  NUMERIC(18,4) NOT NULL DEFAULT 0,
    discount_rate   NUMERIC(8,4) NOT NULL DEFAULT 100,
    unit_price      NUMERIC(18,4) NOT NULL,
    amount          NUMERIC(18,2) NOT NULL,
    tax_rate        NUMERIC(8,4) NOT NULL DEFAULT 0,
    tax_amount      NUMERIC(18,2) NOT NULL DEFAULT 0,
    amount_with_tax NUMERIC(18,2) NOT NULL,
    is_gift         BOOLEAN      NOT NULL DEFAULT FALSE,
    batch_no        VARCHAR(50),
    production_date DATE,
    expire_date     DATE,
    is_return       BOOLEAN      NOT NULL DEFAULT FALSE,
    return_reason   VARCHAR(255),
    remark          VARCHAR(500),
    source_line_id  BIGINT       REFERENCES doc_line(id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE doc_line IS '单据明细行';
CREATE INDEX idx_line_doc     ON doc_line(doc_id);
CREATE INDEX idx_line_product ON doc_line(product_id);

-- ----------------------------------------------------------------------------
-- 四、收/付款管理
-- ----------------------------------------------------------------------------

-- 4.1 收款单
CREATE TABLE receipt (
    id              BIGSERIAL    PRIMARY KEY,
    receipt_no      VARCHAR(50)  NOT NULL UNIQUE,
    biz_date        DATE         NOT NULL,
    accounting_period VARCHAR(7) NOT NULL,
    customer_id     BIGINT       NOT NULL REFERENCES customer(id),
    amount          NUMERIC(18,2) NOT NULL,
    payment_method  VARCHAR(20)  NOT NULL,
    payment_account VARCHAR(50),
    source_doc_type VARCHAR(20),
    source_doc_id   BIGINT,
    source_doc_no   VARCHAR(50),
    operator_id     BIGINT       REFERENCES employee(id),
    summary         VARCHAR(500),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE receipt IS '收款单';
CREATE INDEX idx_receipt_customer ON receipt(customer_id);
CREATE INDEX idx_receipt_date     ON receipt(biz_date);

-- 4.2 付款单
CREATE TABLE payment (
    id              BIGSERIAL    PRIMARY KEY,
    payment_no      VARCHAR(50)  NOT NULL UNIQUE,
    biz_date        DATE         NOT NULL,
    accounting_period VARCHAR(7) NOT NULL,
    supplier_id     BIGINT       NOT NULL REFERENCES supplier(id),
    amount          NUMERIC(18,2) NOT NULL,
    payment_method  VARCHAR(20)  NOT NULL,
    payment_account VARCHAR(50),
    source_doc_type VARCHAR(20),
    source_doc_id   BIGINT,
    source_doc_no   VARCHAR(50),
    operator_id     BIGINT       REFERENCES employee(id),
    summary         VARCHAR(500),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE payment IS '付款单';
CREATE INDEX idx_payment_supplier ON payment(supplier_id);
CREATE INDEX idx_payment_date     ON payment(biz_date);

-- ----------------------------------------------------------------------------
-- 五、应收/应付台账
-- ----------------------------------------------------------------------------

-- 5.1 应收账款台账
CREATE TABLE ar_ledger (
    id              BIGSERIAL    PRIMARY KEY,
    customer_id     BIGINT       NOT NULL REFERENCES customer(id),
    biz_date        DATE         NOT NULL,
    entry_type      VARCHAR(20)  NOT NULL, -- SALE/RETURN/RECEIPT/ADJUST
    source_doc_type VARCHAR(20),
    source_doc_id   BIGINT,
    source_doc_no   VARCHAR(50),
    debit_amount    NUMERIC(18,2) NOT NULL DEFAULT 0, -- 应收增加
    credit_amount   NUMERIC(18,2) NOT NULL DEFAULT 0, -- 收款冲减
    balance         NUMERIC(18,2) NOT NULL,
    operator_id     BIGINT       REFERENCES employee(id),
    remark          VARCHAR(500),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE ar_ledger IS '应收账款台账';
CREATE INDEX idx_ar_customer ON ar_ledger(customer_id);
CREATE INDEX idx_ar_date     ON ar_ledger(biz_date);

-- 5.2 应付账款台账
CREATE TABLE ap_ledger (
    id              BIGSERIAL    PRIMARY KEY,
    supplier_id     BIGINT       NOT NULL REFERENCES supplier(id),
    biz_date        DATE         NOT NULL,
    entry_type      VARCHAR(20)  NOT NULL, -- PURCHASE/RETURN/PAYMENT/ADJUST
    source_doc_type VARCHAR(20),
    source_doc_id   BIGINT,
    source_doc_no   VARCHAR(50),
    debit_amount    NUMERIC(18,2) NOT NULL DEFAULT 0, -- 付款（应付减少）
    credit_amount   NUMERIC(18,2) NOT NULL DEFAULT 0, -- 入库（应付增加）
    balance         NUMERIC(18,2) NOT NULL,
    operator_id     BIGINT       REFERENCES employee(id),
    remark          VARCHAR(500),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE ap_ledger IS '应付账款台账';
CREATE INDEX idx_ap_supplier ON ap_ledger(supplier_id);
CREATE INDEX idx_ap_date     ON ap_ledger(biz_date);

-- ----------------------------------------------------------------------------
-- 六、系统配置
-- ----------------------------------------------------------------------------

-- 6.1 会计期间
CREATE TABLE sys_period (
    id          BIGSERIAL    PRIMARY KEY,
    period      VARCHAR(7)   NOT NULL UNIQUE, -- YYYY-MM
    start_date  DATE         NOT NULL,
    end_date    DATE         NOT NULL,
    is_closed   BOOLEAN      NOT NULL DEFAULT FALSE,
    is_current  BOOLEAN      NOT NULL DEFAULT FALSE
);
COMMENT ON TABLE sys_period IS '会计期间';

-- 6.2 资金账户
CREATE TABLE sys_account (
    id              BIGSERIAL    PRIMARY KEY,
    code            VARCHAR(20)  NOT NULL UNIQUE,
    name            VARCHAR(50)  NOT NULL,
    account_type    VARCHAR(20)  NOT NULL, -- CASH/BANK/NOTES
    bank_name       VARCHAR(50),
    account_no      VARCHAR(50),
    currency        CHAR(3)      NOT NULL DEFAULT 'CNY',
    opening_balance NUMERIC(18,2) NOT NULL DEFAULT 0,
    enabled         BOOLEAN      NOT NULL DEFAULT TRUE
);
COMMENT ON TABLE sys_account IS '资金账户';

-- 6.3 单据编号规则
CREATE TABLE sys_number_rule (
    id            BIGSERIAL    PRIMARY KEY,
    doc_type      VARCHAR(20)  NOT NULL UNIQUE,
    prefix        VARCHAR(10)  NOT NULL, -- XK/CS/XT/CT/PY/SK/FK
    date_format   VARCHAR(20)  NOT NULL DEFAULT 'YYYY-MM-DD',
    seq_length    INT          NOT NULL DEFAULT 4,
    current_seq   INT          NOT NULL DEFAULT 0,
    branch_segment VARCHAR(10) -- 000 表示按分支机构
);
COMMENT ON TABLE sys_number_rule IS '单据编号规则';

-- 6.4 系统选项
CREATE TABLE sys_option (
    option_key   VARCHAR(50) PRIMARY KEY,
    option_value TEXT,
    description  VARCHAR(255)
);
COMMENT ON TABLE sys_option IS '系统选项';

-- 6.5 通用变更日志（最小化审计）
CREATE TABLE sys_audit_log (
    id          BIGSERIAL    PRIMARY KEY,
    entity_type VARCHAR(50)  NOT NULL,
    entity_id   BIGINT       NOT NULL,
    action      VARCHAR(20)  NOT NULL, -- CREATE/UPDATE/DELETE/POST/VOID
    payload     JSONB,
    operator_id BIGINT       REFERENCES employee(id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);
COMMENT ON TABLE sys_audit_log IS '操作审计日志（关键动作）';
CREATE INDEX idx_audit_entity ON sys_audit_log(entity_type, entity_id);
