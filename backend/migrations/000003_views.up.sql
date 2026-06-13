-- ============================================================================
-- 关键报表视图
-- 000003_views.up.sql
-- ============================================================================

-- 客户对账单
CREATE OR REPLACE VIEW v_customer_statement AS
SELECT
    c.id            AS customer_id,
    c.code          AS customer_code,
    c.name          AS customer_name,
    c.credit_limit  AS credit_limit,
    COALESCE(SUM(ar.debit_amount),  0)::NUMERIC(18,2) AS total_debit,
    COALESCE(SUM(ar.credit_amount), 0)::NUMERIC(18,2) AS total_credit,
    COALESCE(SUM(ar.debit_amount - ar.credit_amount), 0)::NUMERIC(18,2) AS balance,
    MAX(ar.biz_date) AS last_transaction_date
FROM customer c
LEFT JOIN ar_ledger ar ON ar.customer_id = c.id
GROUP BY c.id, c.code, c.name, c.credit_limit;
COMMENT ON VIEW v_customer_statement IS '客户对账单视图';

-- 供应商对账单
CREATE OR REPLACE VIEW v_supplier_statement AS
SELECT
    s.id            AS supplier_id,
    s.code          AS supplier_code,
    s.name          AS supplier_name,
    COALESCE(SUM(ap.credit_amount - ap.debit_amount), 0)::NUMERIC(18,2) AS balance,
    MAX(ap.biz_date) AS last_transaction_date
FROM supplier s
LEFT JOIN ap_ledger ap ON ap.supplier_id = s.id
GROUP BY s.id, s.code, s.name;
COMMENT ON VIEW v_supplier_statement IS '供应商对账单视图';

-- 商品库存汇总
CREATE OR REPLACE VIEW v_product_stock AS
SELECT
    p.id              AS product_id,
    p.code            AS product_code,
    p.name            AS product_name,
    p.spec            AS spec,
    p.base_unit_id    AS base_unit_id,
    COALESCE(SUM(sb.quantity),   0)::NUMERIC(18,4) AS total_qty,
    COALESCE(AVG(sb.cost_price), 0)::NUMERIC(18,4) AS avg_cost,
    COALESCE(SUM(sb.total_cost), 0)::NUMERIC(18,4) AS total_cost
FROM product p
LEFT JOIN stock_balance sb ON sb.product_id = p.id
GROUP BY p.id, p.code, p.name, p.spec, p.base_unit_id;
COMMENT ON VIEW v_product_stock IS '商品库存汇总视图';

-- 销售排行（按客户）
CREATE OR REPLACE VIEW v_sales_by_customer AS
SELECT
    c.id            AS customer_id,
    c.code          AS customer_code,
    c.name          AS customer_name,
    COUNT(DISTINCT h.id)                                              AS order_count,
    COALESCE(SUM(l.amount_with_tax), 0)::NUMERIC(18,2)                AS total_amount,
    COALESCE(SUM(l.quantity),       0)::NUMERIC(18,4)                 AS total_qty,
    MAX(h.biz_date)                                                   AS last_order_date
FROM customer c
JOIN doc_header h
  ON h.party_type = 'CUSTOMER' AND h.party_id = c.id
 AND h.doc_type IN ('SO','CS') AND h.status = 'POSTED'
JOIN doc_line l ON l.doc_id = h.id
GROUP BY c.id, c.code, c.name;
COMMENT ON VIEW v_sales_by_customer IS '销售排行（按客户）';

-- 采购排行（按供应商）
CREATE OR REPLACE VIEW v_purchases_by_supplier AS
SELECT
    s.id            AS supplier_id,
    s.code          AS supplier_code,
    s.name          AS supplier_name,
    COUNT(DISTINCT h.id)                                 AS order_count,
    COALESCE(SUM(l.amount_with_tax), 0)::NUMERIC(18,2)   AS total_amount,
    COALESCE(SUM(l.quantity),       0)::NUMERIC(18,4)    AS total_qty,
    MAX(h.biz_date)                                      AS last_order_date
FROM supplier s
JOIN doc_header h
  ON h.party_type = 'SUPPLIER' AND h.party_id = s.id
 AND h.doc_type = 'PO' AND h.status = 'POSTED'
JOIN doc_line l ON l.doc_id = h.id
GROUP BY s.id, s.code, s.name;
COMMENT ON VIEW v_purchases_by_supplier IS '采购排行（按供应商）';
