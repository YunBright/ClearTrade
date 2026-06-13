import { CommonModule, DecimalPipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { ApiService } from '../../core/http/api.service';

interface Row {
  product_id: number; product_code: string; product_name: string; spec?: string;
  total_qty: number; avg_cost: number; total_cost: number;
}

@Component({
  selector: 'app-product-stock',
  imports: [CommonModule, DecimalPipe, NzTableModule, NzButtonModule, NzIconModule],
  template: `
    <div class="page">
      <div class="page-header">
        <h1>商品库存汇总</h1>
        <button nz-button (click)="fetch()"><span nz-icon nzType="reload"></span>刷新</button>
      </div>
      <nz-table [nzData]="items()" [nzLoading]="loading()" nzSize="middle">
        <thead>
          <tr>
            <th style="width: 140px">编码</th>
            <th>名称</th>
            <th style="width: 120px">规格</th>
            <th style="width: 120px">总数量</th>
            <th style="width: 140px">平均成本</th>
            <th style="width: 160px">总成本</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.product_id) {
            <tr>
              <td>{{ row.product_code }}</td>
              <td>{{ row.product_name }}</td>
              <td>{{ row.spec }}</td>
              <td>{{ row.total_qty | number: '1.0-4' }}</td>
              <td>¥ {{ row.avg_cost | number: '1.0-4' }}</td>
              <td>¥ {{ row.total_cost | number: '1.2-2' }}</td>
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
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProductStockComponent {
  private readonly api = inject(ApiService);
  protected readonly items = signal<Row[]>([]);
  protected readonly loading = signal(false);

  constructor() { this.fetch(); }

  protected fetch(): void {
    this.loading.set(true);
    this.api.get<Row[]>('reports/product-stock').subscribe({
      next: (d) => { this.items.set(d ?? []); this.loading.set(false); },
      error: () => this.loading.set(false),
    });
  }
}
