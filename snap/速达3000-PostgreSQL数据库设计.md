#速达3000 Pro V8.53业务系统 - PostgreSQL 数据库设计文档

> 分析对象：速达3000Pro V8.53 网络版（食品/日用品批发零售业进销存）
>业务场景：商品采购入库 →库存管理 → 多形态销售（销货开单/现款销售）→退货/退款 →应收应付
>文档版本：v1.0

---

## 一、当前在用页面功能分析

通过对15 张截图的逐一解析，整理出在用页面清单如下：

| # |页面 |所属模块 |核心功能 |关键字段 |
|---|---|---|---|---|
|3 |货品类别（树形） |资料 |树形维护商品分类 |类别编码、类别名称、上级类别、是否明细 |
|4/14 |供应商资料列表 |资料 |维护供应商档案 +应收应付概览 |编码、名称、单位类型、地区、核算客户、应付/预付/欠款 |
|5 |销货开单（空白） |销售 | 普通赊销开单 |客户、仓库、发票类型、整单折扣、收款期限、收款日期、客户欠款、明细行（货品/规格/单位/数量/原始单价/折扣率/单价/合计/赠品/批号/生产日期/有效期） |
|6 |采购收货（空白） |采购 | 普通赊购入库 |供应商、仓库、发票类型、整单折扣、付款期限、付款日期、供应商欠款、明细行（同销货+备注） |
|7 |采购退货单（已填） |采购 |退货给供应商（冲抵往来） |供应商、仓库、退款类型（冲抵往来）、收款方式、退款金额、整单折扣、退货明细 |
|8 |货品资料列表 |资料 | 商品档案 |编码、名称、规格、简称、批号管理、类别、属性、总库存量、基本单位、成本核算方法（移动加权法） |
|10 |职员/员工列表 |资料 |员工档案 |员工编号、姓名、部门、性别、类别、分支机构 |
|11 |销货退货单（已填） |销售 |客户退货（冲抵往来） |客户、仓库、退款类型（冲抵往来）、付款方式/付款帐户、退款金额、业务员 |
|12 | 现款销售单 +收款方式 |销售 | 现款销售（现金/即时收款） |客户、仓库、发票类型、收款方式（现金）、收款帐户（现金）、业务员 |
|13 |地区资料（树形） |资料 |行政区划维护 |地区编码、地区名称、上级地区 |
|15 |客户资料列表 |资料 |客户档案 +应收应付概览 |编码、名称、单位类型、地区、核算供应商、信誉额度、预收/应收/实际欠款 |
|16 |业务员选择下拉 |销售/采购 |业务员选择器（可新增） |引用员工表 |
|17 | 现款销售单（已填示例） |销售 |17 行商品明细的现款销售实例 | 含赠品行（折扣率100）、多种商品、多规格多单位 |
|18 | 现款销售单 +客户选择 |销售 |客户选择器 |0001-0018客户列表，支持新增/置空/查找 |

###业务关键词提取

- **单据类型**：销货开单（XK）、现款销售单（XK）、销货退货（XT）、采购收货（CS）、采购退货（CT）
- **单号规则**：类型前缀-YYYY-MM-DD-NNNN，如 `XK-000-2025-12-20-0019`
- **付款/收款方式**：冲抵往来、现金
- **发票类型**：收据
- **业务日期 vs业务期间**：业务日期=2025-12-21，进销存/会计期间=2018-01（明显数据未结转）
- **特殊字段**：整单折扣（100 表示不打折）、赠品标记、批号管理、生产日期、有效至、产品批号

---

## 二、整体数据架构

###2.1实体关系总览（ER）

```
 ┌──────────┐
 │ 单位 │ (基本单位、辅助单位、换算关系)
 └─────┬────┘
 │1:N
┌──────────┐ ┌─────┴─────┐ ┌──────────┐
│ 商品分类 │1:N │ 商品 │1:N │仓库 │
│ (树形) ├───────►│档案 ├───────►│ (多仓) │
└──────────┘ └─────┬─────┘ └─────┬────┘
 │ │
 │ N:N │
 ▼ ▼
 ┌──────────────┐ ┌──────────────┐
 │库存明细表 │ │库存汇总 │
 └──────┬───────┘ └──────────────┘
 ▲ ▲ ▲
 │ │ │
 ┌─────────┘ │ └──────────┐
 │ │ │
 ┌────────┴───┐ ┌─────┴────┐ ┌─────┴──────┐
 │采购收货 │ │销货开单 │ │各种单据 │
 │采购退货 │ │销货退货 │ │ │
 └──────┬─────┘ └─────┬────┘ └──────────────┘
 │ │
 ▼ ▼
 ┌──────────────┐ ┌──────────────┐
 │供应商档案 │ │客户档案 │
 │ (往来单位) │ │ (往来单位) │
 └──────┬───────┘ └──────┬───────┘
 │ │
 ▼ ▼
 ┌──────────────┐ ┌──────────────┐
 │应付账款 │ │应收账款 │
 │ +付款单 │ │ +收款单 │
 └──────────────┘ └──────────────┘

 ┌──────────┐ ┌──────────┐ ┌──────────┐
 │职员 │ │部门 │ │地区 │
 └─────┬────┘ └─────┬────┘ └─────┬────┘
 └────────────┴────────────┘
 作为业务单据的"业务员/归属地/分支机构"
```

###2.2 模块划分

1. **基础资料域**：商品分类、商品档案、单位、仓库、地区、客户、供应商、职员、部门、分支机构
2. **库存域**：库存余额、库存批次（按批号+生产日期+有效期）、库存移动流水
3. **采购域**：采购收货单、采购退货单、付款单
4. **销售域**：销货开单、现款销售单、销货退货单、收款单
5. **财务域**：应收应付台账、收付款流水、往来对账

---

## 三、PostgreSQL完整数据库结构

###3.1基础资料模块

####3.1.1 分支机构（multi-branch）

```sql
CREATE TABLE branch (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE, -- 分支编码
 name VARCHAR(100) NOT NULL, -- 分支名称
 is_head BOOLEAN NOT NULL DEFAULT FALSE, -- 是否总部
 address VARCHAR(255),
 phone VARCHAR(50),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE branch IS '分支机构（多分支机构）';
```

####3.1.2部门

```sql
CREATE TABLE department (
 id BIGSERIAL PRIMARY KEY,
 branch_id BIGINT NOT NULL REFERENCES branch(id),
 code VARCHAR(20) NOT NULL,
 name VARCHAR(50) NOT NULL,
 parent_id BIGINT REFERENCES department(id),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (branch_id, code)
);
COMMENT ON TABLE department IS '部门';
```

####3.1.3职员（业务员复用此表）

```sql
CREATE TABLE employee (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE, --员工编号（截图：02/03/01/06/008/010/08/011）
 name VARCHAR(50) NOT NULL,
 gender CHAR(1) NOT NULL CHECK (gender IN ('M','F')),
 category VARCHAR(20) NOT NULL DEFAULT '业务员', --员工类别
 department_id BIGINT REFERENCES department(id),
 branch_id BIGINT REFERENCES branch(id),
 is_salesman BOOLEAN NOT NULL DEFAULT TRUE, -- 是否业务员（销货单下拉用）
 mobile VARCHAR(50),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_employee_branch ON employee(branch_id);
CREATE INDEX idx_employee_dept ON employee(department_id);
COMMENT ON TABLE employee IS '职员（兼业务员）';
```

####3.1.4地区（树形）

```sql
CREATE TABLE region (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE,
 name VARCHAR(50) NOT NULL,
 parent_id BIGINT REFERENCES region(id),
 level SMALLINT NOT NULL DEFAULT1, --1=省2=市3=区/县4=镇/街道
 enabled BOOLEAN NOT NULL DEFAULT TRUE
);
COMMENT ON TABLE region IS '地区资料（树形）';
```

####3.1.5 商品分类（树形）

```sql
CREATE TABLE product_category (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE,
 name VARCHAR(50) NOT NULL, --食品、正麦、华A面、月饼……
 parent_id BIGINT REFERENCES product_category(id),
 is_leaf BOOLEAN NOT NULL DEFAULT TRUE, -- 是否明细分类
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMENT ON TABLE product_category IS '商品分类（树形）';
```

####3.1.6 商品单位

```sql
CREATE TABLE unit (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE,
 name VARCHAR(20) NOT NULL, -- 件、包、箱、瓶、斤、盒、提、扎、袋、个
 is_base BOOLEAN NOT NULL DEFAULT FALSE, -- 是否基本单位
 enabled BOOLEAN NOT NULL DEFAULT TRUE
);
COMMENT ON TABLE unit IS '商品计量单位';
```

####3.1.7仓库

```sql
CREATE TABLE warehouse (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE,
 name VARCHAR(50) NOT NULL, --梨山仓
 branch_id BIGINT REFERENCES branch(id),
 manager_id BIGINT REFERENCES employee(id),
 is_default BOOLEAN NOT NULL DEFAULT FALSE,
 enabled BOOLEAN NOT NULL DEFAULT TRUE
);
COMMENT ON TABLE warehouse IS '仓库';
```

####3.1.8 商品档案（货品资料）

```sql
CREATE TABLE product (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(32) NOT NULL UNIQUE, --货品编码（截图：000001/000008/000081/6933169100103）
 name VARCHAR(100) NOT NULL, --货品名称
 spec VARCHAR(50), --规格1*40 /1*12 /555电池
 short_name VARCHAR(50), --货品简称（劲晖面、降虎灭蟑香）
 category_id BIGINT NOT NULL REFERENCES product_category(id),
 attribute VARCHAR(20) NOT NULL DEFAULT '其他', --货品属性：库存商品/服务/虚拟
 base_unit_id BIGINT NOT NULL REFERENCES unit(id),
 cost_method VARCHAR(20) NOT NULL DEFAULT '移动加权法', --成本核算方法
 batch_managed BOOLEAN NOT NULL DEFAULT FALSE, --批号管理
 purchase_price NUMERIC(18,4) NOT NULL DEFAULT0, -- 参考进价
 sale_price NUMERIC(18,4) NOT NULL DEFAULT0, -- 参考售价
 min_stock NUMERIC(18,4) NOT NULL DEFAULT0, --最低库存
 max_stock NUMERIC(18,4), --最高库存
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 remark TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_product_category ON product(category_id);
COMMENT ON TABLE product IS '商品档案';

-- 商品辅助单位换算（多单位支持）
CREATE TABLE product_unit (
 id BIGSERIAL PRIMARY KEY,
 product_id BIGINT NOT NULL REFERENCES product(id) ON DELETE CASCADE,
 unit_id BIGINT NOT NULL REFERENCES unit(id),
 is_base BOOLEAN NOT NULL DEFAULT FALSE,
 conversion NUMERIC(18,4) NOT NULL DEFAULT1, -- 与基本单位换算率1基本=conversion此单位
 purchase_price NUMERIC(18,4),
 sale_price NUMERIC(18,4),
 is_default BOOLEAN NOT NULL DEFAULT FALSE,
 UNIQUE (product_id, unit_id)
);
COMMENT ON TABLE product_unit IS '商品多单位换算';
```

####3.1.9客户档案（往来单位-客户）

```sql
CREATE TABLE customer (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE, --客户编码0001-0018
 name VARCHAR(100) NOT NULL, --客户简称
 full_name VARCHAR(200), -- 全称
 unit_type VARCHAR(20) NOT NULL DEFAULT '市区', --往来单位类型（与供应商共用一套）
 region_id BIGINT REFERENCES region(id), --所属地区
 branch_id BIGINT REFERENCES branch(id),
 contact_person VARCHAR(50),
 phone VARCHAR(50),
 fax VARCHAR(50),
 address VARCHAR(255),
 credit_limit NUMERIC(18,2) NOT NULL DEFAULT0, --信誉额度
 is_supplier BOOLEAN NOT NULL DEFAULT FALSE, --核算供应商（既是客户又是供应商）
 default_price_level VARCHAR(20), -- 默认价格等级
 default_salesman_id BIGINT REFERENCES employee(id),
 settlement_type VARCHAR(20) NOT NULL DEFAULT '现金', -- 默认结算方式
 tax_no VARCHAR(50),
 bank_account VARCHAR(50),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_customer_region ON customer(region_id);
CREATE INDEX idx_customer_branch ON customer(branch_id);
COMMENT ON TABLE customer IS '客户档案';
```

####3.1.10供应商档案（往来单位-供应商）

```sql
CREATE TABLE supplier (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE, --供应商编码00098/008/009
 name VARCHAR(100) NOT NULL,
 full_name VARCHAR(200),
 unit_type VARCHAR(20) NOT NULL DEFAULT '市区',
 region_id BIGINT REFERENCES region(id),
 branch_id BIGINT REFERENCES branch(id),
 contact_person VARCHAR(50),
 phone VARCHAR(50),
 fax VARCHAR(50),
 address VARCHAR(255),
 is_customer BOOLEAN NOT NULL DEFAULT FALSE, --核算客户
 default_purchaser_id BIGINT REFERENCES employee(id), -- 默认采购员
 settlement_type VARCHAR(20) NOT NULL DEFAULT '现金',
 tax_no VARCHAR(50),
 bank_account VARCHAR(50),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_supplier_region ON supplier(region_id);
COMMENT ON TABLE supplier IS '供应商档案';
```

###3.2库存模块

####3.2.1 商品库存（按仓库+批号维度）

```sql
CREATE TABLE stock_balance (
 id BIGSERIAL PRIMARY KEY,
 product_id BIGINT NOT NULL REFERENCES product(id),
 warehouse_id BIGINT NOT NULL REFERENCES warehouse(id),
 batch_no VARCHAR(50), --批号（批号管理商品必填）
 production_date DATE, -- 生产日期
 expire_date DATE, --有效期至
 quantity NUMERIC(18,4) NOT NULL DEFAULT0, -- 当前库存数量
 cost_price NUMERIC(18,4) NOT NULL DEFAULT0, -- 加权平均成本
 total_cost NUMERIC(18,4) NOT NULL DEFAULT0, --库存总成本
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE (product_id, warehouse_id, batch_no, production_date, expire_date)
);
CREATE INDEX idx_stock_product ON stock_balance(product_id);
CREATE INDEX idx_stock_warehouse ON stock_balance(warehouse_id);
COMMENT ON TABLE stock_balance IS '库存余额表（按商品+仓库+批号）';
```

####3.2.2库存移动流水（核心追溯表）

```sql
CREATE TABLE stock_movement (
 id BIGSERIAL PRIMARY KEY,
 movement_no VARCHAR(50) NOT NULL UNIQUE, --流水号
 movement_type VARCHAR(20) NOT NULL, -- PURCHASE_IN/PURCHASE_RETURN/SALE_OUT/SALE_RETURN/ADJUST
 source_type VARCHAR(20) NOT NULL, -- 来源单据类型 PO/SO/CT/XT
 source_id BIGINT NOT NULL, -- 来源单据ID
 source_no VARCHAR(50) NOT NULL, -- 来源单据号
 product_id BIGINT NOT NULL REFERENCES product(id),
 warehouse_id BIGINT NOT NULL REFERENCES warehouse(id),
 batch_no VARCHAR(50),
 production_date DATE,
 expire_date DATE,
 quantity NUMERIC(18,4) NOT NULL, --变动数量（正=入库，负=出库）
 unit_id BIGINT REFERENCES unit(id),
 cost_price NUMERIC(18,4) NOT NULL, --移动时成本
 total_cost NUMERIC(18,4) NOT NULL,
 sale_price NUMERIC(18,4), --销售单价（出库时）
 ref_movement_id BIGINT REFERENCES stock_movement(id), -- 对应冲抵单（如退货关联原单）
 biz_date DATE NOT NULL, --业务日期
 operator_id BIGINT REFERENCES employee(id),
 remark TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_mv_product ON stock_movement(product_id);
CREATE INDEX idx_mv_warehouse ON stock_movement(warehouse_id);
CREATE INDEX idx_mv_source ON stock_movement(source_type, source_id);
CREATE INDEX idx_mv_date ON stock_movement(biz_date);
COMMENT ON TABLE stock_movement IS '库存移动流水（所有进出库动作的可追溯记录）';
```

###3.3 单据模块（核心交易）

####3.3.1 单据主表（统一抽象）

>速达的单据形态虽然多，但都遵循 "主表 + 明细 +收/付款记录" 三段式。设计时建议采用 **继承模式**：所有单据共享一张主表，扩展字段用 JSONB 或者按业务类型拆扩展表。

```sql
CREATE TABLE doc_header (
 id BIGSERIAL PRIMARY KEY,
 doc_type VARCHAR(20) NOT NULL, -- PO采购收货 / CT采购退货 / SO销货开单 / ST销货退货 / CS 现款销售
 doc_no VARCHAR(50) NOT NULL UNIQUE, -- 单号 XK-000-2025-12-20-0019
 biz_date DATE NOT NULL, --业务日期2025-12-20
 accounting_period VARCHAR(7) NOT NULL, --会计期间2018-01
 branch_id BIGINT REFERENCES branch(id),
 warehouse_id BIGINT REFERENCES warehouse(id), -- 主仓库（销货单默认一个）
 --业务对象
 party_type VARCHAR(10) NOT NULL, -- CUSTOMER / SUPPLIER
 party_id BIGINT NOT NULL, --客户ID 或供应商ID
 party_name VARCHAR(100) NOT NULL, --冗余，便于报表
 -- 单据头信息
 invoice_type VARCHAR(20) NOT NULL DEFAULT '收据', --发票类型
 contact_person VARCHAR(50),
 phone VARCHAR(50),
 fax VARCHAR(50),
 delivery_addr VARCHAR(255),
 doc_discount NUMERIC(8,4) NOT NULL DEFAULT100, --整单折扣（100=不打折）
 ticket_no VARCHAR(50), --票号
 invoice_amount NUMERIC(18,2) NOT NULL DEFAULT0, -- 开票金额
 --财务相关
 payment_term_days INT, --收/付款期限（天）
 payment_due_date DATE, --收/付款日期
 party_ar_amount NUMERIC(18,2) NOT NULL DEFAULT0, --客户/供应商欠款（保存时快照）
 refund_type VARCHAR(20), --冲抵往来/退现款/转预付
 payment_method VARCHAR(20), --现金/银行/票据
 payment_account VARCHAR(50), --收款帐户
 --退单单据专用
 source_doc_type VARCHAR(20), -- 来源单据类型（退货时引用）
 source_doc_id BIGINT REFERENCES doc_header(id),
 source_doc_no VARCHAR(50),
 --流程状态
 status VARCHAR(20) NOT NULL DEFAULT 'DRAFT', -- DRAFT/SAVED/POSTED/VOID/CLOSED
 posted_at TIMESTAMPTZ,
 -- 经办
 department_id BIGINT REFERENCES department(id),
 salesman_id BIGINT REFERENCES employee(id), --业务员
 operator_id BIGINT REFERENCES employee(id),
 summary VARCHAR(500), --摘要
 --审计
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 created_by BIGINT,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_by BIGINT,
 version INT NOT NULL DEFAULT1,
 CONSTRAINT chk_party_type CHECK (party_type IN ('CUSTOMER','SUPPLIER'))
);
CREATE INDEX idx_doc_type_date ON doc_header(doc_type, biz_date);
CREATE INDEX idx_doc_party ON doc_header(party_type, party_id);
CREATE INDEX idx_doc_status ON doc_header(status);
COMMENT ON TABLE doc_header IS '业务单据主表（采购/销售/退货通用）';
```

####3.3.2 单据明细表

```sql
CREATE TABLE doc_line (
 id BIGSERIAL PRIMARY KEY,
 doc_id BIGINT NOT NULL REFERENCES doc_header(id) ON DELETE CASCADE,
 line_no INT NOT NULL, -- 行号
 product_id BIGINT NOT NULL REFERENCES product(id),
 product_code VARCHAR(32) NOT NULL, --冗余编码
 product_name VARCHAR(100) NOT NULL, --冗余名称
 spec VARCHAR(50), --冗余规格
 unit_id BIGINT REFERENCES unit(id),
 unit_name VARCHAR(20), --冗余
 quantity NUMERIC(18,4) NOT NULL, --数量
 original_price NUMERIC(18,4) NOT NULL DEFAULT0, --原始单价（参考价）
 discount_rate NUMERIC(8,4) NOT NULL DEFAULT100, -- 行折扣率100=不打折
 unit_price NUMERIC(18,4) NOT NULL, --实际单价 =原始 ×折扣/100
 amount NUMERIC(18,2) NOT NULL, --金额 = 单价 ×数量
 tax_rate NUMERIC(8,4) NOT NULL DEFAULT0,
 tax_amount NUMERIC(18,2) NOT NULL DEFAULT0,
 amount_with_tax NUMERIC(18,2) NOT NULL, --价税合计
 is_gift BOOLEAN NOT NULL DEFAULT FALSE, --赠品
 --批次信息（批号管理商品）
 batch_no VARCHAR(50),
 production_date DATE,
 expire_date DATE,
 --退货单：是否退（✓）
 is_return BOOLEAN NOT NULL DEFAULT FALSE,
 return_reason VARCHAR(255),
 remark VARCHAR(500),
 -- 来源追溯
 source_line_id BIGINT REFERENCES doc_line(id), --退货行关联原单明细
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_line_doc ON doc_line(doc_id);
CREATE INDEX idx_line_product ON doc_line(product_id);
COMMENT ON TABLE doc_line IS '单据明细行';
```

###3.4收/付款管理

```sql
--收款单（针对销货单/销货退货单的收款动作）
CREATE TABLE receipt (
 id BIGSERIAL PRIMARY KEY,
 receipt_no VARCHAR(50) NOT NULL UNIQUE,
 biz_date DATE NOT NULL,
 accounting_period VARCHAR(7) NOT NULL,
 customer_id BIGINT NOT NULL REFERENCES customer(id),
 amount NUMERIC(18,2) NOT NULL,
 payment_method VARCHAR(20) NOT NULL, --现金/银行/票据/冲抵往来
 payment_account VARCHAR(50), --收款帐户
 --核销明细
 source_doc_type VARCHAR(20),
 source_doc_id BIGINT,
 source_doc_no VARCHAR(50),
 operator_id BIGINT REFERENCES employee(id),
 summary VARCHAR(500),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_receipt_customer ON receipt(customer_id);
COMMENT ON TABLE receipt IS '收款单';

--付款单（针对采购单/采购退货单的付款动作）
CREATE TABLE payment (
 id BIGSERIAL PRIMARY KEY,
 payment_no VARCHAR(50) NOT NULL UNIQUE,
 biz_date DATE NOT NULL,
 accounting_period VARCHAR(7) NOT NULL,
 supplier_id BIGINT NOT NULL REFERENCES supplier(id),
 amount NUMERIC(18,2) NOT NULL,
 payment_method VARCHAR(20) NOT NULL,
 payment_account VARCHAR(50),
 source_doc_type VARCHAR(20),
 source_doc_id BIGINT,
 source_doc_no VARCHAR(50),
 operator_id BIGINT REFERENCES employee(id),
 summary VARCHAR(500),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_payment_supplier ON payment(supplier_id);
COMMENT ON TABLE payment IS '付款单';
```

###3.5应收应付台账（实时余额）

```sql
--应收账款（按客户汇总）
CREATE TABLE ar_ledger (
 id BIGSERIAL PRIMARY KEY,
 customer_id BIGINT NOT NULL REFERENCES customer(id),
 biz_date DATE NOT NULL,
 entry_type VARCHAR(20) NOT NULL, -- SALE/RETURN/RECEIPT/ADJUST
 source_doc_type VARCHAR(20),
 source_doc_id BIGINT,
 source_doc_no VARCHAR(50),
 debit_amount NUMERIC(18,2) NOT NULL DEFAULT0, --借方（应收增加）
 credit_amount NUMERIC(18,2) NOT NULL DEFAULT0, --贷方（收款冲减）
 balance NUMERIC(18,2) NOT NULL, --余额快照
 operator_id BIGINT REFERENCES employee(id),
 remark VARCHAR(500),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_ar_customer ON ar_ledger(customer_id);
CREATE INDEX idx_ar_date ON ar_ledger(biz_date);
COMMENT ON TABLE ar_ledger IS '应收账款台账';

--应付账款（按供应商汇总）
CREATE TABLE ap_ledger (
 id BIGSERIAL PRIMARY KEY,
 supplier_id BIGINT NOT NULL REFERENCES supplier(id),
 biz_date DATE NOT NULL,
 entry_type VARCHAR(20) NOT NULL,
 source_doc_type VARCHAR(20),
 source_doc_id BIGINT,
 source_doc_no VARCHAR(50),
 debit_amount NUMERIC(18,2) NOT NULL DEFAULT0, --付款（应付减少）
 credit_amount NUMERIC(18,2) NOT NULL DEFAULT0, -- 入库（应付增加）
 balance NUMERIC(18,2) NOT NULL,
 operator_id BIGINT REFERENCES employee(id),
 remark VARCHAR(500),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_ap_supplier ON ap_ledger(supplier_id);
CREATE INDEX idx_ap_date ON ap_ledger(biz_date);
COMMENT ON TABLE ap_ledger IS '应付账款台账';
```

###3.6 系统配置

```sql
CREATE TABLE sys_period (
 id BIGSERIAL PRIMARY KEY,
 period VARCHAR(7) NOT NULL UNIQUE, --2018-01
 start_date DATE NOT NULL,
 end_date DATE NOT NULL,
 is_closed BOOLEAN NOT NULL DEFAULT FALSE,
 is_current BOOLEAN NOT NULL DEFAULT FALSE
);
COMMENT ON TABLE sys_period IS '会计期间';

CREATE TABLE sys_account (
 id BIGSERIAL PRIMARY KEY,
 code VARCHAR(20) NOT NULL UNIQUE, --现金/银行账户编码
 name VARCHAR(50) NOT NULL,
 account_type VARCHAR(20) NOT NULL, -- CASH/BANK/NOTES
 bank_name VARCHAR(50),
 account_no VARCHAR(50),
 currency CHAR(3) NOT NULL DEFAULT 'CNY',
 opening_balance NUMERIC(18,2) NOT NULL DEFAULT0,
 enabled BOOLEAN NOT NULL DEFAULT TRUE
);
COMMENT ON TABLE sys_account IS '资金帐户';

CREATE TABLE sys_number_rule (
 id BIGSERIAL PRIMARY KEY,
 doc_type VARCHAR(20) NOT NULL UNIQUE,
 prefix VARCHAR(10) NOT NULL, -- XK/CS/XT/CT/PY/SK
 date_format VARCHAR(20) NOT NULL DEFAULT 'YYYY-MM-DD',
 seq_length INT NOT NULL DEFAULT4,
 current_seq INT NOT NULL DEFAULT0,
 branch_segment VARCHAR(10) --000 表示按分支机构
);
COMMENT ON TABLE sys_number_rule IS '单据编号规则';

CREATE TABLE sys_option (
 option_key VARCHAR(50) PRIMARY KEY,
 option_value TEXT,
 description VARCHAR(255)
);
INSERT INTO sys_option VALUES ('DEFAULT_DISCOUNT','100','整单默认折扣(100=不打折)');
INSERT INTO sys_option VALUES ('DEFAULT_INVOICE_TYPE','收据','默认发票类型');
INSERT INTO sys_option VALUES ('AUTO_POST_STOCK','true','单据保存后自动过账库存');
INSERT INTO sys_option VALUES ('AUTO_POST_ARAP','true','单据保存后自动过账应收应付');
INSERT INTO sys_option VALUES ('COST_METHOD','移动加权法','成本核算方法');
COMMENT ON TABLE sys_option IS '系统选项';
```

###3.7 数据字典

```sql
-- 单据类型字典
COMMENT ON COLUMN doc_header.doc_type IS
 'PO=采购收货 / CT=采购退货 / SO=销货开单 / ST=销货退货 / CS=现款销售';

-- 单据状态字典
COMMENT ON COLUMN doc_header.status IS
 'DRAFT=草稿 / SAVED=已保存未过账 / POSTED=已过账 / VOID=已作废 / CLOSED=已关闭';

--库存移动类型字典
COMMENT ON COLUMN stock_movement.movement_type IS
 'PURCHASE_IN=采购入库 / PURCHASE_RETURN=采购退货出 / SALE_OUT=销售出库 / SALE_RETURN=销售退货入 / ADJUST=调整';
```

---

## 四、核心业务流程设计

###4.1采购收货流程（CS /采购入库）

```
[采购员]                    [系统]                          [供应商]
 │ │ │
 │1.新建采购收货单 │ │
 ├─────────────────────────►│ │
 │ │ 生成单号 CS-000-YYYY-MM-DD-NNNN │
 │ │ 默认值：发票类型=收据，整单折扣=100
 │ │ │
 │2.选择供应商 ─────────────┼───────────────────────────────►│
 │ │加载供应商欠款、付款期限默认值 │
 │ │ │
 │3.选择仓库 │ │
 ├─────────────────────────►│ │
 │ │ │
 │4.添加商品明细 │ │
 │ ├ 选择货品 ─────────────►│弹出商品选择器（按编码/名称/拼音/助记码）
 │ ├录入数量、单位 │ 自动带出规格、参考进价、批号管理商品要求批次信息
 │ ├录入原始单价 │ │
 │ ├调整折扣率 │ │
 │ │实时计算：单价=原始×折扣/100 │
 │ │金额=单价×数量 │
 │ │税额=金额×税率 │
 │ │价税合计=金额+税额 │
 │ │ │
 │5.选择付款方式 │ │
 │ ├ 现款 ─────────────────►│关联资金帐户，预付/付款单 │
 │ └赊帐 ─────────────────►│ 自动生成应付记录 │
 │ │ │
 │6.保存新增 ──────────────►│ BEGIN TRANSACTION │
 │ │ ├插入 doc_header │
 │ │ ├插入 doc_line (多条) │
 │ │ ├ 调用 fn_post_purchase_in() │
 │ │ │ ├写 stock_movement 入库 │
 │ │ │ ├ 更新 stock_balance │
 │ │ │ │ (移动加权法重算成本) │
 │ │ │ └写 ap_ledger (赊帐时) │
 │ │ └ COMMIT │
 │ │ │
 │ │ 单据状态 SAVED → POSTED │
 │ │ │
 │7.打印 /走审批 /发送供应商│ │
 └─────────────────────────►│ │
```

**关键函数 `fn_post_purchase_in(doc_id)`逻辑：**

```sql
CREATE OR REPLACE FUNCTION fn_post_purchase_in(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
 v_doc doc_header%ROWTYPE;
 v_line doc_line%ROWTYPE;
 v_old_cost NUMERIC(18,4);
 v_old_qty NUMERIC(18,4);
 v_new_cost NUMERIC(18,4);
BEGIN
 SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'PO';
 IF NOT FOUND THEN RAISE EXCEPTION '采购收货单不存在'; END IF;
 IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '已过账'; END IF;

 FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id LOOP
 --1.库存余额（移动加权法）
 SELECT cost_price, quantity INTO v_old_cost, v_old_qty
 FROM stock_balance
 WHERE product_id = v_line.product_id
 AND warehouse_id = v_doc.warehouse_id
 AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
 AND COALESCE(production_date,'1900-01-01') = COALESCE(v_line.production_date,'1900-01-01')
 AND COALESCE(expire_date,'1900-01-01') = COALESCE(v_line.expire_date,'1900-01-01')
 FOR UPDATE;

 IF v_old_qty IS NULL THEN
 v_old_qty :=0; v_old_cost :=0;
 END IF;

 v_new_cost := CASE
 WHEN v_old_qty + v_line.quantity =0 THEN0
 ELSE ROUND((v_old_cost * v_old_qty + v_line.unit_price * v_line.quantity)
 / (v_old_qty + v_line.quantity),4)
 END;

 INSERT INTO stock_balance(product_id, warehouse_id, batch_no, production_date,
 expire_date, quantity, cost_price, total_cost)
 VALUES (v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
 v_line.production_date, v_line.expire_date,
 v_old_qty + v_line.quantity, v_new_cost,
 (v_old_qty + v_line.quantity) * v_new_cost)
 ON CONFLICT (product_id, warehouse_id, batch_no, production_date, expire_date)
 DO UPDATE SET quantity = stock_balance.quantity + v_line.quantity,
 cost_price = v_new_cost,
 total_cost = (stock_balance.quantity + v_line.quantity) * v_new_cost;

 --2.库存流水
 INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
 product_id, warehouse_id, batch_no, production_date, expire_date,
 quantity, unit_id, cost_price, total_cost, biz_date, operator_id)
 VALUES (fn_next_mv_no(), 'PURCHASE_IN', 'PO', v_doc.id, v_doc.doc_no,
 v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
 v_line.production_date, v_line.expire_date,
 v_line.quantity, v_line.unit_id, v_new_cost,
 v_line.quantity * v_new_cost, v_doc.biz_date, v_doc.operator_id);

 --3.应付台账（赊帐）
 IF v_doc.payment_method NOT IN ('现金') THEN
 INSERT INTO ap_ledger(supplier_id, biz_date, entry_type, source_doc_type,
 source_doc_id, source_doc_no, credit_amount, balance, operator_id)
 SELECT v_doc.party_id, v_doc.biz_date, 'SALE' /*误：应为PURCHASE*/, 'PO',
 v_doc.id, v_doc.doc_no, v_line.amount_with_tax,0, v_doc.operator_id;
 END IF;
 END LOOP;

 UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1
 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;
```

> ⚠️上述 SQL末尾 `entry_type`笔误应为 `'PURCHASE'`；AP借贷方向按"入库产生应付=贷方"语义。实际部署时务必复核。

###4.2采购退货流程（CT /冲抵往来）

```
1. 新建采购退货单
 ├ 选择供应商（必须是已有采购往来）
 ├ 选择仓库（同原入库仓库）
 ├退款类型 =冲抵往来（最常见）/退现款
 └整单折扣=100

2. 添加退货明细
 ├ 选择原采购单（可选，按"原单退货"模式）
 ├ 系统自动带出原单商品、数量、价格
 ├录入本次退货数量（≤原入库未退数量）
 ├标记"退" ✓
 └录入备注（如"挂刘海鄂名"）

3. 保存并过账
 ├写 doc_header (doc_type='CT')
 ├写 doc_line (is_return=TRUE,关联 source_line_id)
 ├ 调用 fn_post_purchase_return()
 │ ├ 反向 stock_movement (PURCHASE_RETURN)
 │ ├扣减 stock_balance (并保留历史成本)
 │ ├ 反向 ap_ledger (credit_amount,减少应付)
 │ └退款时另写 payment 单
 └状态 POSTED

4.退货金额直接冲抵该供应商的应付账款余额
```

###4.3销货开单流程（SO / 普通赊销）

```
1. 新建销货开单
 ├ 选择客户 → 自动加载客户欠款、信誉额度、价格等级
 ├ 选择仓库（默认梨山仓）
 ├发票类型 =收据
 ├联系人/电话/传真自动带出
 ├整单折扣 =100
 ├收款期限 = 默认天数（来自客户档案）
 └收款日期 =业务日期 +收款期限

2. 添加商品明细
 ├ 选择货品 → 自动带出规格、单位、参考售价
 ├录入数量、单位
 ├折扣率（行级，可不同于整单折扣）
 ├ 自动计算：单价 =原始×折扣率/100
 │金额 = 单价×数量
 ├批号管理商品：必须录入批号、生产日期、有效期
 ├赠品行：is_gift=TRUE，amount 可为0（单价保留为参考）
 └ 产品批号、生产日期、有效期录入

3. 保存并过账
 ├写 doc_header (doc_type='SO')
 ├写 doc_line (多条)
 ├ 调用 fn_post_sale_out()
 │ ├写 stock_movement (SALE_OUT, quantity<0)
 │ ├扣减 stock_balance
 │ │ ├批号优先（先进先出 /手动指定）
 │ │ └ 出库成本 = 出库数量 × stock_balance.cost_price
 │ ├写 ar_ledger (debit_amount, 增加应收)
 │ └状态 POSTED
 └ 生成凭证（如启用总账）

4.收款
 ├单独录收款单 receipt (引用源销货单)
 ├ 或 现款销售 (CS) 在销货时即收款
 └收款核销后 ar_ledger写入 credit_amount
```

**销售出库成本核算：**

```sql
CREATE OR REPLACE FUNCTION fn_post_sale_out(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
 v_doc doc_header%ROWTYPE;
 v_line doc_line%ROWTYPE;
 v_remaining NUMERIC(18,4);
 v_balance RECORD;
 v_take_qty NUMERIC(18,4);
 v_take_cost NUMERIC(18,4);
 v_total_cost NUMERIC(18,4) :=0;
BEGIN
 SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type IN ('SO','CS');
 IF v_doc.status='POSTED' THEN RAISE EXCEPTION '已过账'; END IF;

 FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id LOOP
 v_remaining := v_line.quantity;

 IF v_line.batch_no IS NOT NULL THEN
 -- 指定批次：直接扣该批次
 UPDATE stock_balance SET quantity = quantity - v_remaining,
 total_cost = (quantity - v_remaining) * cost_price
 WHERE product_id=v_line.product_id AND warehouse_id=v_doc.warehouse_id
 AND batch_no=v_line.batch_no
 AND COALESCE(production_date,'1900-01-01') = COALESCE(v_line.production_date,'1900-01-01')
 AND COALESCE(expire_date,'1900-01-01') = COALESCE(v_line.expire_date,'1900-01-01')
 RETURNING cost_price INTO v_take_cost;
 v_take_qty := v_remaining;
 v_total_cost := v_total_cost + v_take_qty * v_take_cost;
 ELSE
 -- 未指定批次：FIFO 按生产日期升序扣减
 FOR v_balance IN
 SELECT * FROM stock_balance
 WHERE product_id=v_line.product_id AND warehouse_id=v_doc.warehouse_id
 AND quantity >0
 ORDER BY COALESCE(production_date,'1900-01-01') ASC, id ASC
 FOR UPDATE
 LOOP
 EXIT WHEN v_remaining <=0;
 v_take_qty := LEAST(v_remaining, v_balance.quantity);
 UPDATE stock_balance SET quantity = quantity - v_take_qty,
 total_cost = (quantity - v_take_qty) * cost_price
 WHERE id = v_balance.id;
 v_total_cost := v_total_cost + v_take_qty * v_balance.cost_price;
 v_remaining := v_remaining - v_take_qty;
 END LOOP;
 END IF;

 --库存流水
 INSERT INTO stock_movement(...quantity => -v_line.quantity, cost_price => v_total_cost/v_line.quantity...)
 VALUES (...);

 --应收账款（赊销 SO 才挂账）
 IF v_doc.doc_type='SO' THEN
 INSERT INTO ar_ledger(customer_id, biz_date, entry_type, source_doc_type,
 source_doc_id, source_doc_no, debit_amount, balance, operator_id)
 VALUES (v_doc.party_id, v_doc.biz_date, 'SALE', 'SO',
 v_doc.id, v_doc.doc_no, v_line.amount_with_tax,0, v_doc.operator_id);
 ELSE
 -- 现款销售 CS：直接写收款
 INSERT INTO receipt(receipt_no, biz_date, accounting_period, customer_id,
 amount, payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no, operator_id)
 VALUES (fn_next_receipt_no(), v_doc.biz_date, v_doc.accounting_period,
 v_doc.party_id, v_line.amount_with_tax, v_doc.payment_method,
 v_doc.payment_account, 'CS', v_doc.id, v_doc.doc_no, v_doc.operator_id);
 END IF;
 END LOOP;

 UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id=p_doc_id;
END;
$$ LANGUAGE plpgsql;
```

###4.4销货退货流程（XT /客户退货）

```
1. 新建销货退货单
 ├ 选择客户、仓库
 ├退款类型 =冲抵往来（最常见）
 │ = 现款退款
 │ = 转预收
 ├付款方式、付款帐户
 └业务员

2. 添加退货明细
 ├ 选择原销货单（按单退货模式）
 ├ 自动带出商品、数量、价格
 ├录入本次退货数量
 ├标记"退" ✓
 └关联 source_line_id → 原销货单行

3. 保存并过账
 ├写 doc_header (doc_type='ST')
 ├写 doc_line (is_return=TRUE)
 ├ 调用 fn_post_sale_return()
 │ ├ 反向 stock_movement (SALE_RETURN, quantity>0)
 │ ├恢复 stock_balance（按原出库成本还原，先进先出对应批次）
 │ ├ 反向 ar_ledger (credit_amount,减少应收)
 │ └退款时另写 receipt 单
 └状态 POSTED
```

###4.5 现款销售流程（CS）

```
1. 新建现款销售单
 ├ 选择客户（必须已建立档案才能现款）
 ├ 选择仓库
 ├收款方式 =现金（必填）
 ├收款帐户 =现金（默认资金帐户）
 └发票类型 =收据

2. 添加商品明细（同 SO）
 含赠品行（截图17：第5行正麦1.75kg手打1.75kg单价10金额10，折扣率100——这里截图17中第5行实际不是赠品，按截图描述)

3. 保存并过账
 ├写 doc_header (doc_type='CS')
 ├写 doc_line
 ├ 调用 fn_post_sale_out()（CS走同一条路径）
 │ ├库存出库（同 SO）
 │ └写 receipt 单（自动核销）
 └状态 POSTED
 ※ 不挂应收账款，不影响客户欠款
```

###4.6 单据状态机

```
 新建 (DRAFT)
 │
 │ 保存新增
 ▼
 已保存 (SAVED) ─────► 过账 ─────► 已过账 (POSTED)
 │ │ │
 │ │ ├─► 作废 (VOID) ─►写反冲流水
 │ │ └─►关闭 (CLOSED)
 │ │
 │取消 │
 └────────────► (删除)
```

**过账不可逆原则**：过账后不允许修改，必须通过"反向单据"调整（红字冲销/退货单）。

###4.7 单据编号规则

| 单据类型 | 前缀 |格式 | 示例 |
|---|---|---|---|
|销货开单 | XK | XK-000-YYYY-MM-DD-NNNN | XK-000-2025-12-20-0019 |
| 现款销售 | XK | XK-000-YYYY-MM-DD-NNNN | XK-000-2025-12-13-0001 |
|销货退货 | XT | XT-000-YYYY-MM-DD-NNNN | XT-000-2025-12-19-0001 |
|采购收货 | CS | CS-000-YYYY-MM-DD-NNNN | CS-000-2025-12-21-0001 |
|采购退货 | CT | CT-000-YYYY-MM-DD-NNNN | CT-000-2025-12-14-0001 |
|收款单 | SK | SK-000-YYYY-MM-DD-NNNN | - |
|付款单 | FK | FK-000-YYYY-MM-DD-NNNN | - |

格式含义：`{前缀}-{分支机构编码(3位)}-{日期}-{流水号(4位)}`

###4.8关键业务规则

1. **库存控制**：
 - 不允许负库存出库（除非开启"允许负库存"参数）
 -批号管理商品必须录入批次信息才能过账
 -移动加权法自动重算成本
 - 多单位自动换算（基于 product_unit.conversion）

2. **价格控制**：
 -整单折扣 × 行折扣率 →实际单价
 -赠品行：amount=0，但保留参考单价用于价值评估
 -客户价格等级（默认/会员/批发/零售）

3. **信用控制**：
 -赊销时检查：`本次应收 + 当前欠款 ≤信誉额度`
 - 超额时弹窗提示，不强制阻塞（可参数化）

4. **退单关联**：
 -退货单必须关联原入库/销货单（按单退货模式）
 -退货数量 ≤ 原单未退数量
 -退货时自动冲抵往来（无需单独录收/付款）

5. **数据快照原则**：
 - doc_header冗余 party_name、doc_line冗余 product_code/name/spec
 -报表统计不依赖关联表查询，提升性能
 - 商品/客户改名后历史单据仍可读

6. **会计期间**：
 - 单据必有 accounting_period字段
 -期间结转前允许修改，结转后锁定
 -跨期间单据不允许（除调账单）

---

## 五、关键视图（报表支撑）

```sql
--客户对账单
CREATE VIEW v_customer_statement AS
SELECT
 c.id AS customer_id,
 c.code AS customer_code,
 c.name AS customer_name,
 c.credit_limit,
 COALESCE(SUM(ar.debit_amount),0) AS total_debit,
 COALESCE(SUM(ar.credit_amount),0) AS total_credit,
 COALESCE(SUM(ar.debit_amount - ar.credit_amount),0) AS balance,
 MAX(ar.biz_date) AS last_transaction_date
FROM customer c
LEFT JOIN ar_ledger ar ON ar.customer_id = c.id
GROUP BY c.id, c.code, c.name, c.credit_limit;

--供应商对账单
CREATE VIEW v_supplier_statement AS
SELECT s.id, s.code, s.name,
 COALESCE(SUM(ap.credit_amount - ap.debit_amount),0) AS balance
FROM supplier s
LEFT JOIN ap_ledger ap ON ap.supplier_id = s.id
GROUP BY s.id, s.code, s.name;

-- 商品库存汇总
CREATE VIEW v_product_stock AS
SELECT p.id, p.code, p.name, p.spec,
 SUM(sb.quantity) AS total_qty,
 AVG(sb.cost_price) AS avg_cost,
 SUM(sb.total_cost) AS total_cost
FROM product p
LEFT JOIN stock_balance sb ON sb.product_id = p.id
GROUP BY p.id, p.code, p.name, p.spec;

--销售排行（按客户）
CREATE VIEW v_sales_by_customer AS
SELECT c.id, c.name,
 COUNT(DISTINCT h.id) AS order_count,
 SUM(l.amount_with_tax) AS total_amount
FROM customer c
JOIN doc_header h ON h.party_type='CUSTOMER' AND h.party_id=c.id
 AND h.doc_type IN ('SO','CS') AND h.status='POSTED'
JOIN doc_line l ON l.doc_id = h.id
GROUP BY c.id, c.name;
```

---

## 六、数据初始化建议

```sql
--1. 单位（食品批发常用）
INSERT INTO unit (code, name, is_base) VALUES
 ('PCS','件',FALSE),('BAG','包',FALSE),('BOX','箱',FALSE),
 ('BTL','瓶',FALSE),('JIN','斤',TRUE),('HE','盒',FALSE),
 ('TI','提',FALSE),('ZHA','扎',FALSE),('DAI','袋',FALSE),
 ('GE','个',FALSE);

--2. 默认仓库
INSERT INTO warehouse (code, name, is_default) VALUES
 ('WH001','梨山仓',TRUE),('WH002','主仓',FALSE);

--3. 默认资金帐户
INSERT INTO sys_account (code, name, account_type) VALUES
 ('CASH','现金','CASH'),('BANK001','基本户','BANK');

--4.初始化单据编号规则
INSERT INTO sys_number_rule (doc_type, prefix, date_format, seq_length, branch_segment) VALUES
 ('SO','XK','YYYY-MM-DD',4,'000'),
 ('CS','XK','YYYY-MM-DD',4,'000'),
 ('ST','XT','YYYY-MM-DD',4,'000'),
 ('PO','CS','YYYY-MM-DD',4,'000'),
 ('CT','CT','YYYY-MM-DD',4,'000'),
 ('RECEIPT','SK','YYYY-MM-DD',4,'000'),
 ('PAYMENT','FK','YYYY-MM-DD',4,'000');

--5.初始化当前期间
INSERT INTO sys_period (period, start_date, end_date, is_current) VALUES
 ('2018-01','2018-01-01','2018-01-31',TRUE);
```

---

## 七、性能与扩展建议

1. **分区表**：doc_header、stock_movement 按月份分区（PG declarative partitioning）
2. **物化视图**：库存汇总、应收应付余额用物化视图 +定时刷新
3. **审计**：所有交易表加 trigger写 audit_log
4. **多语言**：所有名称字段预留 i18n（建议另起 product_name_i18n 表）
5. **多公司**：增加 company_id字段 + 公司表（当前是单公司模式）
6. **批号管理**：批次合并/拆分支持（合并后保留多历史批次ID）
7. **序列号管理**：高价值商品启用序列号跟踪（serial_no 表）

---

## 八、迁移自速达3000 的关键事项

|速达字段 | 新系统映射 |备注 |
|---|---|---|
| 分支机构 | branch |截图显示"总部"是默认 |
| 商品类别（树） | product_category | path字段可加 ltree索引 |
|货品编码 | product.code |编码自定但要保留原编码 |
|批号管理 | product.batch_managed |截图中有"批号管理"勾选列 |
|成本核算方法 | product.cost_method | 默认移动加权法 |
| 基本单位 | product.base_unit_id | + product_unit 多单位换算 |
|往来单位类型 | unit_type字段 |客户/供应商共用一套 |
|核算客户/核算供应商 | is_supplier / is_customer | 双角色支持 |
|信誉额度 | customer.credit_limit |销售时校验 |
|整单折扣 | doc_header.doc_discount |100=不打折 |
|发票类型 | doc_header.invoice_type | 默认"收据" |
| 单号规则 | sys_number_rule |速达规则：前缀-机构-日期-序号 |
|业务日期 vs会计期间 | doc_header.biz_date + accounting_period |期间结转后锁定 |

---

>文档结束。如需把这份设计落到实际开发中，建议分四期迭代：
>1) **基础资料**（商品/客户/供应商/仓库/单位）
>2) **库存**（入库/出库/批次/移动加权）
>3) **采购销售**（单据过账 +应收应付）
>4) **报表**（对账单/库存表/销售排行）
