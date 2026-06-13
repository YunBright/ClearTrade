import { CommonModule, DecimalPipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../../core/http/api.service';

interface Row {
  customer_id: number; customer_code: string; customer_name: string;
  order_count: number; total_amount: number; total_qty: number;
  last_order_date?: string;
}

@Component({
  selector: 'app-sales-by-customer',
  imports: [CommonModule, DecimalPipe, FormsModule, NzTableModule, NzButtonModule, NzIconModule, NzDatePickerModule],
  template: `
    <div class="page">
      <div class="page-header"><h1>销售排行（按客户）</h1></div>
      <div class="search-bar">
        <nz-range-picker [(ngModel)]="dateRange" (ngModelChange)="fetch()"></nz-range-picker>
        <button nz-button nzType="primary" (click)="fetch()"><span nz-icon nzType="search"></span>查询</button>
      </div>
      <nz-table [nzData]="items()" [nzLoading]="loading()" nzSize="middle">
        <thead>
          <tr>
            <th style="width: 100px">排名</th>
            <th style="width: 120px">编码</th>
            <th>客户</th>
            <th style="width: 100px">订单数</th>
            <th style="width: 140px">总金额</th>
            <th style="width: 120px">总数量</th>
            <th style="width: 120px">最后下单</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.customer_id; let i = $index) {
            <tr>
              <td>{{ i + 1 }}</td>
              <td>{{ row.customer_code }}</td>
              <td>{{ row.customer_name }}</td>
              <td>{{ row.order_count }}</td>
              <td>¥ {{ row.total_amount | number: '1.2-2' }}</td>
              <td>{{ row.total_qty | number: '1.0-4' }}</td>
              <td>{{ row.last_order_date | date: 'yyyy-MM-dd' }}</td>
            </tr>
          }
        </tbody>
      </nz-table>
    </div>
  `,
  styles: [`
    .page { background: #fff; padding: 16px; border-radius: 4px; }
    .page-header h1 { font-size: 20px; font-weight: 600; margin: 0 0 16px; }
    .search-bar { display: flex; gap: 8px; margin-bottom: 16px; }
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SalesByCustomerComponent {
  private readonly api = inject(ApiService);
  protected readonly items = signal<Row[]>([]);
  protected readonly loading = signal(false);
  protected dateRange: [Date, Date] | null = null;

  constructor() { this.fetch(); }

  protected fetch(): void {
    this.loading.set(true);
    const params: Record<string, unknown> = {};
    if (this.dateRange) {
      const [f, t] = this.dateRange;
      params['from'] = this.fmt(f);
      params['to'] = this.fmt(t);
    }
    this.api.get<Row[]>('reports/sales-by-customer', params).subscribe({
      next: (d) => { this.items.set(d ?? []); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }

  private fmt(d: Date): string {
    return d.getFullYear() + '-' + (d.getMonth() + 1).toString().padStart(2, '0') + '-' + d.getDate().toString().padStart(2, '0');
  }
}
