import { CommonModule } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { ApiService, PageData } from '../../core/http/api.service';

interface ApRow {
  id: number; supplier_id: number; biz_date: string; entry_type: string;
  source_doc_no?: string; debit_amount: string; credit_amount: string; balance: string;
}
interface PartyOpt { id: number; code: string; name: string; }

@Component({
  selector: 'app-ap-ledger',
  imports: [CommonModule, FormsModule, NzTableModule, NzDatePickerModule, NzButtonModule, NzIconModule, NzSelectModule],
  template: `
    <div class="page">
      <div class="page-header"><h1>应付账款流水</h1></div>
      <div class="search-bar">
        <nz-select [(ngModel)]="supplierId" name="supplier_id" [nzOptions]="suppliers()" nzShowSearch nzAllowClear placeholder="选择供应商" style="width: 200px"></nz-select>
        <nz-range-picker [(ngModel)]="dateRange" name="dateRange" (ngModelChange)="fetch()"></nz-range-picker>
        <button nz-button nzType="primary" (click)="fetch()"><span nz-icon nzType="search"></span>查询</button>
      </div>
      <nz-table [nzData]="items()" [nzLoading]="loading()" [nzTotal]="total()" [nzPageIndex]="page()" [nzPageSize]="size()" nzShowSizeChanger
        (nzPageIndexChange)="onPageChange($event, size())" (nzPageSizeChange)="onPageChange(page(), $event)">
        <thead>
          <tr>
            <th style="width: 120px">日期</th>
            <th>供应商</th>
            <th style="width: 100px">类型</th>
            <th style="width: 180px">来源单据</th>
            <th style="width: 120px">借方(付款)</th>
            <th style="width: 120px">贷方(入库)</th>
            <th style="width: 120px">余额</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.id) {
            <tr>
              <td>{{ row.biz_date | date: 'yyyy-MM-dd' }}</td>
              <td>{{ supplierName(row.supplier_id) }}</td>
              <td>{{ entryLabel(row.entry_type) }}</td>
              <td>{{ row.source_doc_no }}</td>
              <td>¥ {{ row.debit_amount }}</td>
              <td>¥ {{ row.credit_amount }}</td>
              <td>¥ {{ row.balance }}</td>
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
export class ApLedgerComponent {
  private readonly api = inject(ApiService);
  protected readonly items = signal<ApRow[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly size = signal(20);
  protected readonly loading = signal(false);
  protected readonly suppliers = signal<PartyOpt[]>([]);
  protected supplierId: number | null = null;
  protected dateRange: [Date, Date] | null = null;

  constructor() {
    this.fetch();
    this.api.get<PartyOpt[]>('suppliers/options').subscribe((r) => this.suppliers.set(r ?? []));
  }

  protected supplierName(id: number): string {
    return this.suppliers().find((s) => s.id === id)?.name ?? `#${id}`;
  }

  protected entryLabel(t: string): string {
    return { PURCHASE: '采购', RETURN: '退货', PAYMENT: '付款', ADJUST: '调整' }[t] ?? t;
  }

  protected fetch(): void {
    this.loading.set(true);
    const params: Record<string, unknown> = { page: this.page(), size: this.size() };
    if (this.supplierId) params['supplier_id'] = this.supplierId;
    if (this.dateRange) {
      const [from, to] = this.dateRange;
      params['from'] = this.fmt(from);
      params['to'] = this.fmt(to);
    }
    this.api.get<PageData<ApRow>>('ap-ledger', params).subscribe({
      next: (d) => { this.items.set(d.items ?? []); this.total.set(d.total ?? 0); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }

  protected onPageChange(p: number, s: number): void { this.page.set(p); this.size.set(s); this.fetch(); }

  private fmt(d: Date): string {
    return d.getFullYear() + '-' + (d.getMonth() + 1).toString().padStart(2, '0') + '-' + d.getDate().toString().padStart(2, '0');
  }
}
