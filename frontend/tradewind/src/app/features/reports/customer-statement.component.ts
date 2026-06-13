import { CommonModule, DecimalPipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { ApiService } from '../../core/http/api.service';

interface Row {
  customer_id: number; customer_code: string; customer_name: string;
  credit_limit: number; total_debit: number; total_credit: number; balance: number;
  last_transaction_date?: string;
}

@Component({
  selector: 'app-customer-statement',
  imports: [CommonModule, DecimalPipe, NzTableModule, NzButtonModule, NzIconModule],
  template: `
    <div class="page">
      <div class="page-header"><h1>客户对账单</h1><button nz-button (click)="fetch()"><span nz-icon nzType="reload"></span>刷新</button></div>
      <nz-table [nzData]="items()" [nzLoading]="loading()" nzSize="middle">
        <thead>
          <tr>
            <th style="width: 120px">编码</th>
            <th>客户</th>
            <th style="width: 140px">信用额度</th>
            <th style="width: 140px">总应收</th>
            <th style="width: 140px">总收款</th>
            <th style="width: 140px">当前余额</th>
            <th style="width: 140px">最近交易</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.customer_id) {
            <tr>
              <td>{{ row.customer_code }}</td>
              <td>{{ row.customer_name }}</td>
              <td>¥ {{ row.credit_limit | number: '1.2-2' }}</td>
              <td>¥ {{ row.total_debit | number: '1.2-2' }}</td>
              <td>¥ {{ row.total_credit | number: '1.2-2' }}</td>
              <td><b [class.positive]="row.balance > 0" [class.negative]="row.balance < 0">¥ {{ row.balance | number: '1.2-2' }}</b></td>
              <td>{{ row.last_transaction_date | date: 'yyyy-MM-dd' }}</td>
            </tr>
          }
        </tbody>
      </nz-table>
    </div>
  `,
  styles: [`
    .page { background: #fff; padding: 16px; border-radius: 4px; }
    .page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
    .page-header h1 { font-size: 20px; font-weight: 600; margin: 0; }
    .positive { color: #cf1322; }
    .negative { color: #52c41a; }
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CustomerStatementComponent {
  private readonly api = inject(ApiService);
  protected readonly items = signal<Row[]>([]);
  protected readonly loading = signal(false);

  constructor() { this.fetch(); }

  protected fetch(): void {
    this.loading.set(true);
    this.api.get<Row[]>('reports/customer-statement').subscribe({
      next: (d) => { this.items.set(d ?? []); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
}
