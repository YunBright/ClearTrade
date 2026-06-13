import { EntityConfig } from '../shared/entity-crud.component';

/** 通用商品档案 */
export const PRODUCT_CONFIG: EntityConfig = {
  path: 'products',
  title: '商品档案',
  columns: [
    { key: 'code', label: '编码', width: '140px' },
    { key: 'name', label: '名称' },
    { key: 'spec', label: '规格', width: '120px' },
    { key: 'short_name', label: '简称' },
    { key: 'purchase_price', label: '参考进价', type: 'number', width: '120px' },
    { key: 'sale_price', label: '参考售价', type: 'number', width: '120px' },
    { key: 'batch_managed', label: '批号', type: 'boolean', width: '80px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '商品编码', type: 'text', required: true },
    { key: 'name', label: '商品名称', type: 'text', required: true },
    { key: 'spec', label: '规格', type: 'text' },
    { key: 'short_name', label: '简称', type: 'text' },
    { key: 'category_id', label: '商品分类', type: 'select-remote', optionPath: 'product-categories/options', required: true },
    { key: 'base_unit_id', label: '基本单位', type: 'select-remote', optionPath: 'units/options', required: true },
    { key: 'purchase_price', label: '参考进价', type: 'number' },
    { key: 'sale_price', label: '参考售价', type: 'number' },
    { key: 'min_stock', label: '最低库存', type: 'number' },
    { key: 'batch_managed', label: '批号管理', type: 'switch', defaultValue: false },
    { key: 'attribute', label: '属性', type: 'text', defaultValue: '库存商品' },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
    { key: 'remark', label: '备注', type: 'textarea' },
  ],
};

export const CATEGORY_CONFIG: EntityConfig = {
  path: 'product-categories',
  title: '商品分类',
  columns: [
    { key: 'code', label: '编码', width: '120px' },
    { key: 'name', label: '分类名称' },
    { key: 'parent_id', label: '父分类 ID', width: '120px' },
    { key: 'is_leaf', label: '是否明细', type: 'boolean', width: '100px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '分类编码', type: 'text', required: true },
    { key: 'name', label: '分类名称', type: 'text', required: true },
    { key: 'parent_id', label: '父分类 ID（顶级留空）', type: 'number' },
    { key: 'is_leaf', label: '是否明细分类', type: 'switch', defaultValue: true },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};

export const UNIT_CONFIG: EntityConfig = {
  path: 'units',
  title: '计量单位',
  columns: [
    { key: 'code', label: '编码', width: '120px' },
    { key: 'name', label: '名称' },
    { key: 'is_base', label: '是否基本', type: 'boolean', width: '100px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '单位编码', type: 'text', required: true },
    { key: 'name', label: '单位名称', type: 'text', required: true },
    { key: 'is_base', label: '是否基本单位', type: 'switch', defaultValue: false },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};

export const WAREHOUSE_CONFIG: EntityConfig = {
  path: 'warehouses',
  title: '仓库',
  columns: [
    { key: 'code', label: '编码', width: '120px' },
    { key: 'name', label: '仓库名称' },
    { key: 'branch_id', label: '所属机构 ID', width: '120px' },
    { key: 'manager_id', label: '管理员 ID', width: '120px' },
    { key: 'is_default', label: '是否默认', type: 'boolean', width: '100px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '仓库编码', type: 'text', required: true },
    { key: 'name', label: '仓库名称', type: 'text', required: true },
    { key: 'branch_id', label: '所属机构 ID', type: 'number' },
    { key: 'manager_id', label: '管理员 ID', type: 'number' },
    { key: 'is_default', label: '是否默认', type: 'switch', defaultValue: false },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};

export const CUSTOMER_CONFIG: EntityConfig = {
  path: 'customers',
  title: '客户档案',
  columns: [
    { key: 'code', label: '编码', width: '120px' },
    { key: 'name', label: '客户简称' },
    { key: 'full_name', label: '全称' },
    { key: 'contact_person', label: '联系人', width: '120px' },
    { key: 'phone', label: '电话', width: '140px' },
    { key: 'credit_limit', label: '信用额度', type: 'number', width: '120px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '客户编码', type: 'text', required: true },
    { key: 'name', label: '客户简称', type: 'text', required: true },
    { key: 'full_name', label: '客户全称', type: 'text' },
    { key: 'unit_type', label: '单位类型', type: 'text', defaultValue: '市区' },
    { key: 'contact_person', label: '联系人', type: 'text' },
    { key: 'phone', label: '电话', type: 'text' },
    { key: 'address', label: '地址', type: 'text' },
    { key: 'credit_limit', label: '信用额度', type: 'number' },
    { key: 'settlement_type', label: '结算方式', type: 'text', defaultValue: '现金' },
    { key: 'is_supplier', label: '同时为供应商', type: 'switch', defaultValue: false },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};

export const SUPPLIER_CONFIG: EntityConfig = {
  path: 'suppliers',
  title: '供应商档案',
  columns: [
    { key: 'code', label: '编码', width: '120px' },
    { key: 'name', label: '简称' },
    { key: 'full_name', label: '全称' },
    { key: 'contact_person', label: '联系人', width: '120px' },
    { key: 'phone', label: '电话', width: '140px' },
    { key: 'is_customer', label: '同时为客户', type: 'boolean', width: '100px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '供应商编码', type: 'text', required: true },
    { key: 'name', label: '简称', type: 'text', required: true },
    { key: 'full_name', label: '全称', type: 'text' },
    { key: 'unit_type', label: '单位类型', type: 'text', defaultValue: '市区' },
    { key: 'contact_person', label: '联系人', type: 'text' },
    { key: 'phone', label: '电话', type: 'text' },
    { key: 'address', label: '地址', type: 'text' },
    { key: 'settlement_type', label: '结算方式', type: 'text', defaultValue: '现金' },
    { key: 'is_customer', label: '同时为客户', type: 'switch', defaultValue: false },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};

export const EMPLOYEE_CONFIG: EntityConfig = {
  path: 'employees',
  title: '员工档案',
  columns: [
    { key: 'code', label: '工号', width: '100px' },
    { key: 'name', label: '姓名' },
    { key: 'gender', label: '性别', width: '80px' },
    { key: 'category', label: '类别', width: '120px' },
    { key: 'mobile', label: '手机', width: '140px' },
    { key: 'is_salesman', label: '业务员', type: 'boolean', width: '100px' },
    { key: 'enabled', label: '启用', type: 'boolean', width: '80px' },
  ],
  formFields: [
    { key: 'code', label: '工号', type: 'text', required: true },
    { key: 'name', label: '姓名', type: 'text', required: true },
    { key: 'gender', label: '性别', type: 'select', required: true, options: [{ label: '男', value: 'M' }, { label: '女', value: 'F' }] },
    { key: 'category', label: '类别', type: 'text', defaultValue: '业务员' },
    { key: 'department_id', label: '部门 ID', type: 'number' },
    { key: 'branch_id', label: '所属机构 ID', type: 'number' },
    { key: 'mobile', label: '手机', type: 'text' },
    { key: 'is_salesman', label: '是否业务员', type: 'switch', defaultValue: true },
    { key: 'enabled', label: '启用', type: 'switch', defaultValue: true },
  ],
};
