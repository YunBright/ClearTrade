-- ============================================================================
-- 业务过账函数
-- 000002_functions.up.sql
-- ============================================================================
-- 所有 fn_post_* 函数均在事务内被调用（Go 侧负责 BEGIN/COMMIT/ROLLBACK）
-- 函数内部对 stock_balance 行使用 SELECT ... FOR UPDATE 加行锁
-- 金额/数量全程 NUMERIC；不修改原始表数据，全部用 UPSERT 或新行
-- ============================================================================

-- ----------------------------------------------------------------------------
-- 1. 单据号分配：原子地读取并自增 sys_number_rule.current_seq
-- 返回：格式化的单据号 {prefix}-{branch_segment}-{YYYY-MM-DD}-{seq:04d}
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_next_doc_no(p_doc_type VARCHAR, p_branch_id BIGINT, p_biz_date DATE)
RETURNS VARCHAR AS $$
DECLARE
    v_rule       sys_number_rule%ROWTYPE;
    v_seq        INT;
    v_date_part  VARCHAR(20);
    v_branch_seg VARCHAR(10);
    v_doc_no     VARCHAR(50);
BEGIN
    -- 锁定编号规则行（FOR UPDATE 防并发）
    SELECT * INTO v_rule
    FROM sys_number_rule
    WHERE doc_type = p_doc_type
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION '单据类型 % 的编号规则未配置', p_doc_type;
    END IF;

    v_seq := v_rule.current_seq + 1;
    UPDATE sys_number_rule SET current_seq = v_seq WHERE doc_type = p_doc_type;

    v_date_part := TO_CHAR(p_biz_date, v_rule.date_format);

    -- 分支段（取 branch.code 的右 3 位，不足补 0）
    IF p_branch_id IS NOT NULL THEN
        SELECT LPAD(RIGHT(code, 3), 3, '0') INTO v_branch_seg FROM branch WHERE id = p_branch_id;
        IF v_branch_seg IS NULL THEN v_branch_seg := '000'; END IF;
    ELSE
        v_branch_seg := COALESCE(v_rule.branch_segment, '000');
    END IF;

    v_doc_no := v_rule.prefix || '-' || v_branch_seg || '-' || v_date_part
             || '-' || LPAD(v_seq::TEXT, v_rule.seq_length, '0');

    RETURN v_doc_no;
END;
$$ LANGUAGE plpgsql;

-- 库存流水号（独立于单据号体系）
CREATE OR REPLACE FUNCTION fn_next_mv_no()
RETURNS VARCHAR AS $$
DECLARE
    v_no VARCHAR(50);
BEGIN
    v_no := 'MV-' || TO_CHAR(now(), 'YYYYMMDD') || '-' ||
            LPAD(nextval('stock_movement_id_seq')::TEXT, 10, '0');
    RETURN v_no;
END;
$$ LANGUAGE plpgsql;

-- 收款单号
CREATE OR REPLACE FUNCTION fn_next_receipt_no(p_biz_date DATE)
RETURNS VARCHAR AS $$
DECLARE v_no VARCHAR(50);
BEGIN
    v_no := 'SK-' || TO_CHAR(p_biz_date, 'YYYY-MM-DD') || '-' ||
            LPAD(nextval('receipt_id_seq')::TEXT, 6, '0');
    RETURN v_no;
END;
$$ LANGUAGE plpgsql;

-- 付款单号
CREATE OR REPLACE FUNCTION fn_next_payment_no(p_biz_date DATE)
RETURNS VARCHAR AS $$
DECLARE v_no VARCHAR(50);
BEGIN
    v_no := 'FK-' || TO_CHAR(p_biz_date, 'YYYY-MM-DD') || '-' ||
            LPAD(nextval('payment_id_seq')::TEXT, 6, '0');
    RETURN v_no;
END;
$$ LANGUAGE plpgsql;

-- ----------------------------------------------------------------------------
-- 2. 采购收货过账（PO）— 移动加权平均法
--    行为：插入 stock_movement（PURCHASE_IN, qty>0）；更新 stock_balance；
--          若非现金付款，写 ap_ledger 贷方
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_post_purchase_in(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_new_cost   NUMERIC(18,4);
    v_total_in   NUMERIC(18,2);
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'PO';
    IF NOT FOUND THEN RAISE EXCEPTION '采购收货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账，不能重复过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        -- 锁住目标库存行
        SELECT quantity, cost_price
          INTO v_old_qty, v_old_cost
          FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'')       = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01')
               = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01')
               = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN
            v_old_qty  := 0;
            v_old_cost := 0;
        END IF;

        -- 移动加权平均：新成本 = (旧成本×旧数量 + 入库单价×入库数量) / 总数量
        IF v_old_qty + v_line.quantity = 0 THEN
            v_new_cost := 0;
        ELSE
            v_new_cost := ROUND(
                (v_old_cost * v_old_qty + v_line.unit_price * v_line.quantity)
                / (v_old_qty + v_line.quantity), 4);
        END IF;

        -- UPSERT 库存余额
        INSERT INTO stock_balance(product_id, warehouse_id, batch_no, production_date, expire_date,
                                  quantity, cost_price, total_cost)
        VALUES (v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_old_qty + v_line.quantity, v_new_cost,
                (v_old_qty + v_line.quantity) * v_new_cost)
        ON CONFLICT (product_id, warehouse_id, batch_no, production_date, expire_date)
        DO UPDATE SET
            quantity   = stock_balance.quantity + v_line.quantity,
            cost_price = v_new_cost,
            total_cost = (stock_balance.quantity + v_line.quantity) * v_new_cost,
            updated_at = now();

        -- 写库存流水
        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'PURCHASE_IN', 'PO', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_line.quantity, v_line.unit_id, v_new_cost,
                v_line.quantity * v_new_cost, v_doc.biz_date, v_doc.operator_id, v_doc.summary);

        -- 赊帐判断移到循环外统一处理（见下方 ap_ledger INSERT）
    END LOOP;

    -- 应付台账（一条对应整单汇总；非现金 = 赊帐 → 贷方）
    IF COALESCE(v_doc.payment_method, '') NOT IN ('现金', '') THEN
        SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_in FROM doc_line WHERE doc_id = p_doc_id;
        INSERT INTO ap_ledger(supplier_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                              debit_amount, credit_amount, balance, operator_id, remark)
        VALUES (v_doc.party_id, v_doc.biz_date, 'PURCHASE', 'PO', v_doc.id, v_doc.doc_no,
                0, v_total_in, v_total_in, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

-- ----------------------------------------------------------------------------
-- 3. 销售出库过账（SO / CS）— 批号 FIFO
--    SO 写 ar_ledger（借方，应收增加）
--    CS 写 receipt（已收款）
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_post_sale_out(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_remaining  NUMERIC(18,4);
    v_balance    RECORD;
    v_take_qty   NUMERIC(18,4);
    v_take_cost  NUMERIC(18,4);
    v_total_cost NUMERIC(18,4) := 0;
    v_unit_cost  NUMERIC(18,4);
    v_total_out  NUMERIC(18,2);
    v_allow_neg  BOOLEAN;
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type IN ('SO','CS');
    IF NOT FOUND THEN RAISE EXCEPTION '销货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    -- 读取 ALLOW_NEGATIVE_STOCK 选项
    SELECT COALESCE(BOOL(option_value), FALSE) INTO v_allow_neg
    FROM sys_option WHERE option_key = 'ALLOW_NEGATIVE_STOCK';

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        v_remaining := v_line.quantity;
        v_total_cost := 0;

        IF v_line.batch_no IS NOT NULL AND v_line.batch_no <> '' THEN
            -- 指定批次：直接扣该批次
            UPDATE stock_balance
               SET quantity   = quantity - v_remaining,
                   total_cost = (quantity - v_remaining) * cost_price,
                   updated_at = now()
             WHERE product_id   = v_line.product_id
               AND warehouse_id = v_doc.warehouse_id
               AND batch_no     = v_line.batch_no
               AND COALESCE(production_date, DATE '1900-01-01')
                   = COALESCE(v_line.production_date, DATE '1900-01-01')
               AND COALESCE(expire_date, DATE '1900-01-01')
                   = COALESCE(v_line.expire_date, DATE '1900-01-01')
            RETURNING cost_price INTO v_take_cost;

            IF v_take_cost IS NULL THEN
                IF NOT v_allow_neg THEN
                    RAISE EXCEPTION '商品 % 批次 % 库存不足', v_line.product_code, v_line.batch_no;
                END IF;
                v_take_cost := 0;
            END IF;
            v_total_cost := v_remaining * v_take_cost;
        ELSE
            -- 未指定批次：FIFO 按生产日期升序扣减
            FOR v_balance IN
                SELECT * FROM stock_balance
                 WHERE product_id   = v_line.product_id
                   AND warehouse_id = v_doc.warehouse_id
                   AND quantity     > 0
                 ORDER BY COALESCE(production_date, DATE '1900-01-01') ASC, id ASC
                 FOR UPDATE
            LOOP
                EXIT WHEN v_remaining <= 0;
                v_take_qty  := LEAST(v_remaining, v_balance.quantity);
                UPDATE stock_balance
                   SET quantity   = quantity - v_take_qty,
                       total_cost = (quantity - v_take_qty) * cost_price,
                       updated_at = now()
                 WHERE id = v_balance.id;
                v_total_cost := v_total_cost + v_take_qty * v_balance.cost_price;
                v_remaining  := v_remaining - v_take_qty;
            END LOOP;

            IF v_remaining > 0 AND NOT v_allow_neg THEN
                RAISE EXCEPTION '商品 % 库存不足（缺 %）', v_line.product_code, v_remaining;
            END IF;
        END IF;

        v_unit_cost := CASE WHEN v_line.quantity > 0
                            THEN ROUND(v_total_cost / v_line.quantity, 4)
                            ELSE 0 END;

        -- 写库存流水（出库 quantity 为负）
        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, sale_price,
                                   biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'SALE_OUT', v_doc.doc_type, v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                -v_line.quantity, v_line.unit_id, v_unit_cost, -v_total_cost, v_line.unit_price,
                v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_out FROM doc_line WHERE doc_id = p_doc_id;

    IF v_doc.doc_type = 'SO' THEN
        -- 赊销：ar_ledger 借方
        INSERT INTO ar_ledger(customer_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                              debit_amount, credit_amount, balance, operator_id, remark)
        VALUES (v_doc.party_id, v_doc.biz_date, 'SALE', 'SO', v_doc.id, v_doc.doc_no,
                v_total_out, 0, v_total_out, v_doc.operator_id, v_doc.summary);
    ELSE
        -- 现款销售：写 receipt
        INSERT INTO receipt(receipt_no, biz_date, accounting_period, customer_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_receipt_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_out, v_doc.payment_method, v_doc.payment_account,
                'CS', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

-- ----------------------------------------------------------------------------
-- 4. 采购退货过账（CT）— 反向 PURCHASE_RETURN
--    退给供应商：库存减少，ap_ledger 借方（应付减少）
--    退款方式：冲抵往来 / 退现款
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_post_purchase_return(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_total_ret  NUMERIC(18,2);
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'CT';
    IF NOT FOUND THEN RAISE EXCEPTION '采购退货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        SELECT quantity, cost_price INTO v_old_qty, v_old_cost
          FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN v_old_qty := 0; v_old_cost := 0; END IF;

        UPDATE stock_balance
           SET quantity   = quantity - v_line.quantity,
               total_cost = (quantity - v_line.quantity) * cost_price,
               updated_at = now()
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01');

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'PURCHASE_RETURN', 'CT', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                -v_line.quantity, v_line.unit_id, v_old_cost,
                -v_line.quantity * v_old_cost, v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_ret FROM doc_line WHERE doc_id = p_doc_id;

    -- 应付台账借方（应付减少）
    INSERT INTO ap_ledger(supplier_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                          debit_amount, credit_amount, balance, operator_id, remark)
    VALUES (v_doc.party_id, v_doc.biz_date, 'RETURN', 'CT', v_doc.id, v_doc.doc_no,
            v_total_ret, 0, -v_total_ret, v_doc.operator_id, v_doc.summary);

    -- 若退现款，写付款单
    IF v_doc.payment_method = '现金' THEN
        INSERT INTO payment(payment_no, biz_date, accounting_period, supplier_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_payment_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_ret, v_doc.payment_method, v_doc.payment_account,
                'CT', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;

-- ----------------------------------------------------------------------------
-- 5. 销售退货过账（ST）— 反向 SALE_RETURN
--    客户退货：库存增加，ar_ledger 贷方（应收减少）
--    退款方式：冲抵往来 / 退现款
-- ----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_post_sale_return(p_doc_id BIGINT)
RETURNS VOID AS $$
DECLARE
    v_doc        doc_header%ROWTYPE;
    v_line       doc_line%ROWTYPE;
    v_old_qty    NUMERIC(18,4);
    v_old_cost   NUMERIC(18,4);
    v_total_ret  NUMERIC(18,2);
    v_ref_mv     BIGINT;
BEGIN
    SELECT * INTO v_doc FROM doc_header WHERE id = p_doc_id AND doc_type = 'ST';
    IF NOT FOUND THEN RAISE EXCEPTION '销货退货单不存在 (id=%)', p_doc_id; END IF;
    IF v_doc.status = 'POSTED' THEN RAISE EXCEPTION '单据已过账'; END IF;
    IF v_doc.status = 'VOID'   THEN RAISE EXCEPTION '单据已作废'; END IF;

    FOR v_line IN SELECT * FROM doc_line WHERE doc_id = p_doc_id ORDER BY line_no LOOP
        -- 优先按 source_line_id 找原出库流水，确定原始成本
        IF v_line.source_line_id IS NOT NULL THEN
            SELECT cost_price, id INTO v_old_cost, v_ref_mv
              FROM stock_movement
             WHERE source_type = 'SO' AND source_id = (
                       SELECT doc_id FROM doc_line WHERE id = v_line.source_line_id)
               AND product_id = v_line.product_id
               AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
             ORDER BY id DESC LIMIT 1;
        END IF;

        IF v_old_cost IS NULL THEN
            -- 回退到 stock_balance 的当前成本
            SELECT cost_price INTO v_old_cost FROM stock_balance
             WHERE product_id   = v_line.product_id
               AND warehouse_id = v_doc.warehouse_id
               AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
             LIMIT 1;
        END IF;
        IF v_old_cost IS NULL THEN v_old_cost := 0; END IF;

        -- 库存增加（移动加权平均法重算）
        SELECT quantity INTO v_old_qty FROM stock_balance
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01')
         FOR UPDATE;

        IF v_old_qty IS NULL THEN v_old_qty := 0; END IF;

        -- 退货按原成本入账
        UPDATE stock_balance
           SET quantity   = quantity + v_line.quantity,
               total_cost = (quantity + v_line.quantity) * v_old_cost,
               updated_at = now()
         WHERE product_id   = v_line.product_id
           AND warehouse_id = v_doc.warehouse_id
           AND COALESCE(batch_no,'') = COALESCE(v_line.batch_no,'')
           AND COALESCE(production_date, DATE '1900-01-01') = COALESCE(v_line.production_date, DATE '1900-01-01')
           AND COALESCE(expire_date, DATE '1900-01-01') = COALESCE(v_line.expire_date, DATE '1900-01-01');

        INSERT INTO stock_movement(movement_no, movement_type, source_type, source_id, source_no,
                                   product_id, warehouse_id, batch_no, production_date, expire_date,
                                   quantity, unit_id, cost_price, total_cost, ref_movement_id,
                                   biz_date, operator_id, remark)
        VALUES (fn_next_mv_no(), 'SALE_RETURN', 'ST', v_doc.id, v_doc.doc_no,
                v_line.product_id, v_doc.warehouse_id, v_line.batch_no,
                v_line.production_date, v_line.expire_date,
                v_line.quantity, v_line.unit_id, v_old_cost,
                v_line.quantity * v_old_cost, v_ref_mv,
                v_doc.biz_date, v_doc.operator_id, v_doc.summary);
    END LOOP;

    SELECT COALESCE(SUM(amount_with_tax), 0) INTO v_total_ret FROM doc_line WHERE doc_id = p_doc_id;

    INSERT INTO ar_ledger(customer_id, biz_date, entry_type, source_doc_type, source_doc_id, source_doc_no,
                          debit_amount, credit_amount, balance, operator_id, remark)
    VALUES (v_doc.party_id, v_doc.biz_date, 'RETURN', 'ST', v_doc.id, v_doc.doc_no,
            0, v_total_ret, -v_total_ret, v_doc.operator_id, v_doc.summary);

    IF v_doc.payment_method = '现金' THEN
        INSERT INTO receipt(receipt_no, biz_date, accounting_period, customer_id, amount,
                            payment_method, payment_account, source_doc_type, source_doc_id, source_doc_no,
                            operator_id, summary)
        VALUES (fn_next_receipt_no(v_doc.biz_date), v_doc.biz_date, v_doc.accounting_period,
                v_doc.party_id, v_total_ret, v_doc.payment_method, v_doc.payment_account,
                'ST', v_doc.id, v_doc.doc_no, v_doc.operator_id, v_doc.summary);
    END IF;

    UPDATE doc_header SET status='POSTED', posted_at=now(), version=version+1 WHERE id = p_doc_id;
END;
$$ LANGUAGE plpgsql;
