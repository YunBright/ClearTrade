import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzTagModule } from 'ng-zorro-antd/tag';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { NzInputModule } from 'ng-zorro-antd/input';
import { NzPageHeaderModule } from 'ng-zorro-antd/page-header';
import { NzDropDownModule } from 'ng-zorro-antd/dropdown';
import { NzMessageService } from 'ng-zorro-antd/message';
import { ApiService, PageData } from '../../../core/http/api.service';

const DOC_TYPE_LABELS: Record<string, string> = {
  '': '全部',
  PO: '采购收货',
  CT: '采购退货',
  SO: '销货开单',
  ST: '销货退货',
  CS: '现款销售',
};

const STATUS_LABELS: Record<string, { label: string; color: string }> = {
  DRAFT: { label: '草稿', color: 'default' },
  SAVED: { label: '已保存', color: 'blue' },
  POSTED: { label: '已过账', color: 'green' },
  VOID: { label: '已作废', color: 'red' },
  CLOSED: { label: '已关闭', color: 'default' },
};

interface DocHeader {
  id: number;
  doc_type: string;
  doc_no: string;
  biz_date: string;
  party_name: string;
  total_qty: string;
  final_amount: string;
  status: string;
}

@Component({
  selector: 'app-doc-list',
  imports: [
    CommonModule,
    FormsModule,
    RouterLink,
    NzTableModule,
    NzButtonModule,
    NzIconModule,
    NzTagModule,
    NzSelectModule,
    NzDatePickerModule,
    NzInputModule,
    NzPageHeaderModule,
    NzDropDownModule,
  ],
  templateUrl: './doc-list.component.html',
  styleUrl: './doc-list.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DocListComponent {
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);
  private readonly message = inject(NzMessageService);

  protected readonly items = signal<DocHeader[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly size = signal(20);
  protected readonly loading = signal(false);
  protected readonly docType = signal<string>('');
  protected readonly keyword = signal('');
  protected readonly dateRange = signal<[Date, Date] | null>(null);

  protected readonly typeOptions = Object.entries(DOC_TYPE_LABELS).map(([value, label]) => ({ value, label }));

  protected readonly typeLabel = (t: string) => DOC_TYPE_LABELS[t] ?? t;
  protected readonly statusInfo = (s: string) => STATUS_LABELS[s] ?? { label: s, color: 'default' };

  constructor() {
    this.fetch();
  }

  protected onTabChange(type: string): void {
    this.docType.set(type);
    this.page.set(1);
    this.fetch();
  }

  protected onSearch(): void {
    this.page.set(1);
    this.fetch();
  }

  protected fetch(): void {
    this.loading.set(true);
    const params: Record<string, unknown> = {
      page: this.page(),
      size: this.size(),
      type: this.docType() || undefined,
      q: this.keyword() || undefined,
    };
    const r = this.dateRange();
    if (r) {
      params['from'] = this.formatDate(r[0]);
      params['to'] = this.formatDate(r[1]);
    }
    this.api.get<PageData<DocHeader>>('docs', params).subscribe({
      next: (data) => {
        this.items.set(data.items ?? []);
        this.total.set(data.total ?? 0);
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

  protected newDoc(type: string): void {
    void this.router.navigate(['/docs/new', type]);
  }

  protected view(row: DocHeader): void {
    void this.router.navigate(['/docs', row.doc_type, row.id]);
  }

  protected void_(row: DocHeader): void {
    if (row.status === 'POSTED') {
      this.message.warning('已过账单据不能直接作废，请通过反向单据调整');
      return;
    }
    this.api.post<unknown>(`docs/${row.id}/void`, {}).subscribe({
      next: () => {
        this.message.success('已作废');
        this.fetch();
      },
    });
  }

  protected dateRangeModel: [Date, Date] | null = null;
  protected onDateRangeChange(v: [Date, Date] | null): void {
    this.dateRange.set(v);
  }

  private formatDate(d: Date): string {
    const y = d.getFullYear();
    const m = (d.getMonth() + 1).toString().padStart(2, '0');
    const day = d.getDate().toString().padStart(2, '0');
    return `${y}-${m}-${day}`;
  }
}
