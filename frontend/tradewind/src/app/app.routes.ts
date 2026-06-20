import { Routes } from '@angular/router';
import { authGuard } from './core/auth/auth.guard';

export const routes: Routes = [
  {
    path: '',
    pathMatch: 'full',
    redirectTo: 'dashboard',
  },
  {
    path: 'login',
    loadComponent: () =>
      import('./pages/login/login').then((m) => m.Login),
    title: '登录 · ClearTrade',
  },
  {
    path: '',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./layout/shell/shell.component').then((m) => m.ShellComponent),
    children: [
      {
        path: 'dashboard',
        loadComponent: () =>
          import('./pages/dashboard/dashboard').then((m) => m.Dashboard),
        title: '仪表盘 · ClearTrade',
      },
      // ===== 基础资料 =====
      {
        path: 'basic-data/products',
        loadComponent: () =>
          import('./features/basic-data/product-list/product-list.component').then((m) => m.ProductListComponent),
        title: '商品档案',
      },
      {
        path: 'basic-data/categories',
        loadComponent: () =>
          import('./features/basic-data/category-list/category-list.component').then((m) => m.CategoryListComponent),
        title: '商品分类',
      },
      {
        path: 'basic-data/units',
        loadComponent: () =>
          import('./features/basic-data/unit-list/unit-list.component').then((m) => m.UnitListComponent),
        title: '计量单位',
      },
      {
        path: 'basic-data/warehouses',
        loadComponent: () =>
          import('./features/basic-data/warehouse-list/warehouse-list.component').then((m) => m.WarehouseListComponent),
        title: '仓库',
      },
      {
        path: 'basic-data/customers',
        loadComponent: () =>
          import('./features/basic-data/customer-list/customer-list.component').then((m) => m.CustomerListComponent),
        title: '客户档案',
      },
      {
        path: 'basic-data/suppliers',
        loadComponent: () =>
          import('./features/basic-data/supplier-list/supplier-list.component').then((m) => m.SupplierListComponent),
        title: '供应商档案',
      },
      {
        path: 'basic-data/employees',
        loadComponent: () =>
          import('./features/basic-data/employee-list/employee-list.component').then((m) => m.EmployeeListComponent),
        title: '员工档案',
      },
      // ===== 单据 =====
      {
        path: 'docs',
        loadComponent: () =>
          import('./features/docs/doc-list/doc-list.component').then((m) => m.DocListComponent),
        title: '业务单据',
      },
      {
        path: 'docs/new/:type',
        loadComponent: () =>
          import('./features/docs/doc-editor/doc-editor.component').then((m) => m.DocEditorComponent),
      },
      {
        path: 'docs/:type/:id',
        loadComponent: () =>
          import('./features/docs/doc-editor/doc-editor.component').then((m) => m.DocEditorComponent),
      },
      // ===== 收付款 =====
      {
        path: 'payment/receipts',
        loadComponent: () =>
          import('./features/payment/receipts/receipt-list.component').then((m) => m.ReceiptListComponent),
        title: '收款单',
      },
      {
        path: 'payment/payments',
        loadComponent: () =>
          import('./features/payment/payments/payment-list.component').then((m) => m.PaymentListComponent),
        title: '付款单',
      },
      // ===== 应收应付 =====
      {
        path: 'ledger/ar',
        loadComponent: () =>
          import('./features/ledger/ar-ledger.component').then((m) => m.ArLedgerComponent),
        title: '应收账款',
      },
      {
        path: 'ledger/ap',
        loadComponent: () =>
          import('./features/ledger/ap-ledger.component').then((m) => m.ApLedgerComponent),
        title: '应付账款',
      },
      // ===== 报表 =====
      {
        path: 'reports/product-stock',
        loadComponent: () =>
          import('./features/reports/product-stock.component').then((m) => m.ProductStockComponent),
        title: '商品库存',
      },
      {
        path: 'reports/sales-by-customer',
        loadComponent: () =>
          import('./features/reports/sales-by-customer.component').then((m) => m.SalesByCustomerComponent),
        title: '销售排行',
      },
      {
        path: 'reports/customer-statement',
        loadComponent: () =>
          import('./features/reports/customer-statement.component').then((m) => m.CustomerStatementComponent),
        title: '客户对账',
      },
      {
        path: 'reports/supplier-statement',
        loadComponent: () =>
          import('./features/reports/supplier-statement.component').then((m) => m.SupplierStatementComponent),
        title: '供应商对账',
      },
      // ===== 工具 =====
      {
        path: 'tools/prompt-organizer',
        loadComponent: () =>
          import('./features/tools/prompt-organizer/prompt-organizer.component').then((m) => m.PromptOrganizerComponent),
        title: '商品图提示词组织器 · ClearTrade',
      },
    ],
  },
  {
    path: '**',
    redirectTo: 'dashboard',
  },
];
