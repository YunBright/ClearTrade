import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet, Router } from '@angular/router';
import { NzLayoutModule } from 'ng-zorro-antd/layout';
import { NzMenuModule } from 'ng-zorro-antd/menu';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzSpinModule } from 'ng-zorro-antd/spin';
import { NzAvatarModule } from 'ng-zorro-antd/avatar';
import { Auth } from '../../core/auth';
import { LoadingService } from '../../core/http/loading.service';

interface MenuItem {
  path: string;
  label: string;
  icon: string;
  group?: string;
}

@Component({
  selector: 'app-shell',
  imports: [
    RouterOutlet,
    RouterLink,
    RouterLinkActive,
    NzLayoutModule,
    NzMenuModule,
    NzIconModule,
    NzSpinModule,
    NzAvatarModule,
  ],
  templateUrl: './shell.component.html',
  styleUrl: './shell.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ShellComponent {
  private readonly auth = inject(Auth);
  private readonly router = inject(Router);
  protected readonly loading = inject(LoadingService);

  protected readonly user = this.auth.user;
  protected readonly collapsed = signal(false);

  protected readonly menuItems: MenuItem[] = [
    { path: '/dashboard', label: '仪表盘', icon: 'dashboard', group: 'main' },

    { path: '/basic-data/products', label: '商品档案', icon: 'inbox', group: 'basic' },
    { path: '/basic-data/categories', label: '商品分类', icon: 'folder', group: 'basic' },
    { path: '/basic-data/units', label: '计量单位', icon: 'tool', group: 'basic' },
    { path: '/basic-data/warehouses', label: '仓库', icon: 'shop', group: 'basic' },
    { path: '/basic-data/customers', label: '客户档案', icon: 'team', group: 'basic' },
    { path: '/basic-data/suppliers', label: '供应商档案', icon: 'truck', group: 'basic' },
    { path: '/basic-data/employees', label: '员工档案', icon: 'user', group: 'basic' },

    { path: '/docs', label: '业务单据', icon: 'file-text', group: 'docs' },
    { path: '/docs/new/PO', label: '采购收货', icon: 'download', group: 'docs' },
    { path: '/docs/new/SO', label: '销售开单', icon: 'shopping-cart', group: 'docs' },
    { path: '/docs/new/CS', label: '现款销售', icon: 'dollar', group: 'docs' },
    { path: '/docs/new/CT', label: '采购退货', icon: 'rollback', group: 'docs' },
    { path: '/docs/new/ST', label: '销售退货', icon: 'retweet', group: 'docs' },

    { path: '/payment/receipts', label: '收款单', icon: 'red-envelope', group: 'finance' },
    { path: '/payment/payments', label: '付款单', icon: 'bank', group: 'finance' },
    { path: '/ledger/ar', label: '应收账款', icon: 'profile', group: 'finance' },
    { path: '/ledger/ap', label: '应付账款', icon: 'audit', group: 'finance' },

    { path: '/reports/product-stock', label: '商品库存', icon: 'stock', group: 'reports' },
    { path: '/reports/sales-by-customer', label: '销售排行', icon: 'bar-chart', group: 'reports' },
    { path: '/reports/customer-statement', label: '客户对账', icon: 'solution', group: 'reports' },
    { path: '/reports/supplier-statement', label: '供应商对账', icon: 'file-text', group: 'reports' },

    { path: '/tools/prompt-organizer', label: '商品图提示词组织器', icon: 'picture', group: 'tools' },
  ];

  protected readonly groups = computed(() => {
    const map = new Map<string, MenuItem[]>();
    for (const it of this.menuItems) {
      const g = it.group ?? 'main';
      if (!map.has(g)) map.set(g, []);
      map.get(g)!.push(it);
    }
    return [
      { key: 'main', title: '工作台', items: map.get('main') ?? [] },
      { key: 'basic', title: '基础资料', items: map.get('basic') ?? [] },
      { key: 'docs', title: '业务单据', items: map.get('docs') ?? [] },
      { key: 'finance', title: '收付往来', items: map.get('finance') ?? [] },
      { key: 'reports', title: '报表', items: map.get('reports') ?? [] },
      { key: 'tools', title: '工具', items: map.get('tools') ?? [] },
    ];
  });

  protected toggle(): void {
    this.collapsed.update((v) => !v);
  }

  protected logout(): void {
    this.auth.logout();
    void this.router.navigateByUrl('/login');
  }
}
