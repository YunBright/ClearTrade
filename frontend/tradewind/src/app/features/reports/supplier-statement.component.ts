import { CommonModule, DecimalPipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { ApiService } from '../../core/http/api.service';

interface Row {
  supplier_id: number; supplier_code: string; supplier_name: string;
  balance: number; last_transaction_date?: string;
}

@Component({
  selector: 'app-supplier-statement',
  imports: [CommonModule, DecimalPipe, NzTableModule, NzButtonModule, NzIconModule],
  template: `
    <div class="page">
      <div class="page-header"><h1>供应商对账单</h1><button nz-button (click)="fetch()"><span nz-icon nzType="reload"></span>刷新</button></div>
      <nz-table [nzData]="items()" [nzLoading]="loading()" nzSize="middle">
        <thead>
          <tr>
            <th style="width: 120px">编码</th>
            <th>供应商</th>
            <th style="width: 160px">应付余额</th>
            <th style="width: 140px">最近交易</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.supplier_id) {
            <tr>
              <td>{{ row.supplier_code }}</td>
              <td>{{ row.supplier_name }}</td>
              <td><b [class.positive]="row.balance > 0">¥ {{ row.balance | number: '1.2-2' }}</b></td>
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
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SupplierStatementComponent {
  private readonly api = inject(ApiService);
  protected readonly items = signal<Row[]>([]);
  protected readonly loading = signal(false);

  constructor() { this.fetch(); }

  protected fetch(): void {
    this.loading.set(true);
    this.api.get<Row[]>('reports/supplier-statement').subscribe({
      next: (d) => { this.items.set(d ?? []); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
}
