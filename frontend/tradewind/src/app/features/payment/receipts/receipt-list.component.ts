import { CommonModule } from '@angular/common';
import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzInputNumberModule } from 'ng-zorro-antd/input-number';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal';
import { NzMessageService } from 'ng-zorro-antd/message';
import { NzFormModule } from 'ng-zorro-antd/form';
import { NzInputModule } from 'ng-zorro-antd/input';
import { ApiService, PageData } from '../../../core/http/api.service';

interface Receipt {
  id: number;
  receipt_no: string;
  biz_date: string;
  customer_id: number;
  amount: string;
  payment_method: string;
  payment_account?: string;
  source_doc_no?: string;
  summary?: string;
}

interface PartyOpt { id: number; code: string; name: string; }

@Component({
  selector: 'app-receipt-list',
  imports: [
    CommonModule,
    FormsModule,
    NzTableModule,
    NzButtonModule,
    NzIconModule,
    NzInputNumberModule,
    NzSelectModule,
    NzDatePickerModule,
    NzModalModule,
    NzFormModule,
    NzInputModule,
  ],
  template: `
    <div class="page">
      <div class="page-header">
        <h1>收款单</h1>
        <button nz-button nzType="primary" (click)="openCreate()">
          <span nz-icon nzType="plus"></span>
          新建收款单
        </button>
      </div>

      <nz-table
        [nzData]="items()"
        [nzLoading]="loading()"
        [nzTotal]="total()"
        [nzPageIndex]="page()"
        [nzPageSize]="size()"
        nzShowSizeChanger
        (nzPageIndexChange)="onPageChange($event, size())"
        (nzPageSizeChange)="onPageChange(page(), $event)"
      >
        <thead>
          <tr>
            <th style="width: 180px">收款单号</th>
            <th style="width: 120px">业务日期</th>
            <th>客户</th>
            <th style="width: 140px">金额</th>
            <th style="width: 100px">付款方式</th>
            <th style="width: 180px">来源单据</th>
            <th>摘要</th>
            <th style="width: 100px">操作</th>
          </tr>
        </thead>
        <tbody>
          @for (row of items(); track row.id) {
            <tr>
              <td>{{ row.receipt_no }}</td>
              <td>{{ row.biz_date | date: 'yyyy-MM-dd' }}</td>
              <td>{{ customerName(row.customer_id) }}</td>
              <td>¥ {{ row.amount }}</td>
              <td>{{ row.payment_method }}</td>
              <td>{{ row.source_doc_no }}</td>
              <td>{{ row.summary }}</td>
              <td>
                <a nz-popconfirm nzPopconfirmTitle="确认删除?" (nzOnConfirm)="remove(row)">删除</a>
              </td>
            </tr>
          }
        </tbody>
      </nz-table>
    </div>

    <nz-modal
      [nzVisible]="modalOpen()"
      nzTitle="新建收款单"
      (nzOnCancel)="closeModal()"
      [nzFooter]="null"
      nzWidth="540px"
    >
      <ng-container *nzModalContent>
        <form nz-form (ngSubmit)="save()">
          <nz-form-item>
            <nz-form-label nzRequired>客户</nz-form-label>
            <nz-form-control>
              <nz-select
                [(ngModel)]="form.customer_id"
                name="customer_id"
                [nzOptions]="customers()"
                nzShowSearch
                style="width: 100%"
              ></nz-select>
            </nz-form-control>
          </nz-form-item>
          <nz-form-item>
            <nz-form-label nzRequired>金额</nz-form-label>
            <nz-form-control>
              <nz-input-number
                [(ngModel)]="form.amount"
                name="amount"
                [nzMin]="0.01"
                [nzPrecision]="2"
                style="width: 100%"
              ></nz-input-number>
            </nz-form-control>
          </nz-form-item>
          <nz-form-item>
            <nz-form-label nzRequired>付款方式</nz-form-label>
            <nz-form-control>
              <nz-select
                [(ngModel)]="form.payment_method"
                name="payment_method"
                [nzOptions]="[
                  { label: '现金', value: '现金' },
                  { label: '银行', value: '银行' },
                  { label: '冲抵往来', value: '冲抵往来' },
                ]"
                style="width: 100%"
              ></nz-select>
            </nz-form-control>
          </nz-form-item>
          <nz-form-item>
            <nz-form-label>收款帐户</nz-form-label>
            <nz-form-control>
              <input nz-input [(ngModel)]="form.payment_account" name="payment_account" />
            </nz-form-control>
          </nz-form-item>
          <nz-form-item>
            <nz-form-label>业务日期</nz-form-label>
            <nz-form-control>
              <nz-date-picker [(ngModel)]="form.biz_date" name="biz_date" style="width: 100%"></nz-date-picker>
            </nz-form-control>
          </nz-form-item>
          <nz-form-item>
            <nz-form-label>摘要</nz-form-label>
            <nz-form-control>
              <input nz-input [(ngModel)]="form.summary" name="summary" />
            </nz-form-control>
          </nz-form-item>
          <div class="form-actions">
            <button nz-button type="button" (click)="closeModal()">取消</button>
            <button nz-button nzType="primary" type="submit">保存</button>
          </div>
        </form>
      </ng-container>
    </nz-modal>
  `,
  styles: [`
    .page { background: #fff; padding: 16px; border-radius: 4px; }
    .page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
    .page-header h1 { font-size: 20px; font-weight: 600; margin: 0; }
    .form-actions { display: flex; gap: 8px; justify-content: flex-end; margin-top: 12px; }
  `],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ReceiptListComponent {
  private readonly api = inject(ApiService);
  private readonly message = inject(NzMessageService);
  private readonly modal = inject(NzModalService);

  protected readonly items = signal<Receipt[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly size = signal(20);
  protected readonly loading = signal(false);
  protected readonly customers = signal<PartyOpt[]>([]);
  protected readonly modalOpen = signal(false);

  protected form = this.emptyForm();

  constructor() {
    this.fetch();
    this.api.get<PartyOpt[]>('customers/options').subscribe((r) => this.customers.set(r ?? []));
  }

  protected customerName(id: number): string {
    return this.customers().find((c) => c.id === id)?.name ?? `#${id}`;
  }

  protected fetch(): void {
    this.loading.set(true);
    this.api.get<PageData<Receipt>>('receipts', {
      page: this.page(), size: this.size(),
    }).subscribe({
      next: (d) => {
        this.items.set(d.items ?? []);
        this.total.set(d.total ?? 0);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  protected onPageChange(p: number, s: number): void {
    this.page.set(p);
    this.size.set(s);
    this.fetch();
  }

  protected openCreate(): void {
    this.form = this.emptyForm();
    this.modalOpen.set(true);
  }

  protected closeModal(): void {
    this.modalOpen.set(false);
  }

  protected save(): void {
    if (!this.form.customer_id || !this.form.amount) {
      this.message.warning('请填写客户和金额');
      return;
    }
    this.api.post<Receipt>('receipts', this.form).subscribe({
      next: () => {
        this.message.success('已保存');
        this.closeModal();
        this.fetch();
      },
    });
  }

  protected remove(row: Receipt): void {
    this.api.delete(`receipts/${row.id}`).subscribe({
      next: () => {
        this.message.success('已删除');
        this.fetch();
      },
    });
  }

  private emptyForm() {
    return {
      customer_id: null as number | null,
      amount: 0,
      payment_method: '现金',
      payment_account: '',
      biz_date: new Date(),
      summary: '',
    };
  }
}
