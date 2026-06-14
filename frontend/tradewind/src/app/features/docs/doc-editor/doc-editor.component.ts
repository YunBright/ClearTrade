import { CommonModule } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  Input,
  OnInit,
  computed,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormArray, FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { NzPageHeaderModule } from 'ng-zorro-antd/page-header';
import { NzCardModule } from 'ng-zorro-antd/card';
import { NzFormModule } from 'ng-zorro-antd/form';
import { NzInputModule } from 'ng-zorro-antd/input';
import { NzInputNumberModule } from 'ng-zorro-antd/input-number';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { NzSwitchModule } from 'ng-zorro-antd/switch';
import { NzTagModule } from 'ng-zorro-antd/tag';
import { NzModalModule } from 'ng-zorro-antd/modal';
import { NzMessageService } from 'ng-zorro-antd/message';
import { ApiService } from '../../../core/http/api.service';
import {
  RemoteSearchItem,
  RemoteSearchSelectComponent,
} from '../../../shared/remote-search-select/remote-search-select.component';

interface PartyOpt { id: number; code: string; name: string; }
interface WarehouseOpt { id: number; code: string; name: string; }
interface ProductOpt { id: number; code: string; name: string; spec?: string; sale_price?: number; purchase_price?: number; base_unit_id?: number; }

/** 商品下拉的 label 格式：code name / spec。 */
function formatProductLabel(o: RemoteSearchItem): string {
  return o.code ? `${o.code} ${o.name}${o.spec ? ' / ' + o.spec : ''}` : o.name;
}

/** 行内的多单位选项(开单页用) */
interface LineUnitOpt {
  label: string;
  value: number;
  is_base: boolean;
  conversion: number;
  purchase_price: number | null;
  sale_price: number | null;
}

/**
 * 把任意输入安全地转成有限数字；空串/null/undefined/NaN/Infinity → fallback
 * 用于防止 .toFixed / DecimalPipe 在非法值上抛 TypeError
 */
function safeNum(v: unknown, fallback = 0): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
}

/**
 * 把任意输入安全地转成字符串后做 toFixed。
 * DecimalPipe 内部会调用 .toFixed(2)，非 number 会炸，这里直接兜成 0。
 */
function safeFixed(v: unknown, digits: number): number {
  const n = safeNum(v, 0);
  return Number(n.toFixed(digits));
}

@Component({
  selector: 'app-doc-editor',
  imports: [
    CommonModule,
    ReactiveFormsModule,
    NzPageHeaderModule,
    NzCardModule,
    NzFormModule,
    NzInputModule,
    NzInputNumberModule,
    NzSelectModule,
    NzButtonModule,
    NzTableModule,
    NzIconModule,
    NzDatePickerModule,
    NzSwitchModule,
    NzTagModule,
    NzModalModule,
    RemoteSearchSelectComponent,
  ],
  templateUrl: './doc-editor.component.html',
  styleUrl: './doc-editor.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DocEditorComponent implements OnInit {
  @Input() type?: string;        // PO / CS / SO / CT / ST
  @Input() id?: string;          // 编辑模式下的 doc id

  private readonly fb = inject(FormBuilder);
  private readonly api = inject(ApiService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly message = inject(NzMessageService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly docType = signal<string>('');
  protected readonly docNo = signal<string>('');
  protected readonly status = signal<string>('DRAFT');
  protected readonly finalAmount = signal(0);
  protected readonly totalAmount = signal(0);
  protected readonly totalQty = signal(0);
  protected readonly totalTax = signal(0);
  protected readonly docDiscount = signal(100);

  protected readonly customers = signal<PartyOpt[]>([]);
  protected readonly suppliers = signal<PartyOpt[]>([]);
  protected readonly warehouses = signal<WarehouseOpt[]>([]);
  protected readonly products = signal<ProductOpt[]>([]);
  /** units 全量 cache,用于把 unit_id 翻译成中文名 */
  protected readonly unitCache = signal<Array<{ id: number; code: string; name: string }>>([]);

  /**
   * 每行的多单位选项,按行索引保存。
   * key 是 linesArray 里的索引;选了商品后填,删行/换商品时刷新。
   * 用一个 signal 持有整张 map,改动时整体替换以触发 OnPush。
   */
  protected readonly lineUnits = signal<Record<number, LineUnitOpt[]>>({});

  protected readonly headerForm: FormGroup = this.fb.group({
    biz_date: [new Date()],
    party_id: [null, Validators.required],
    warehouse_id: [null, Validators.required],
    invoice_type: ['收据'],
    doc_discount: [100, [Validators.required, Validators.min(0), Validators.max(100)]],
    contact_person: [''],
    phone: [''],
    payment_method: ['现金'],
    payment_account: [''],
    summary: [''],
  });

  protected readonly linesArray: FormArray = this.fb.array([]);

  protected readonly titleMap: Record<string, string> = {
    PO: '采购收货单', CS: '现款销售单', SO: '销售开单',
    CT: '采购退货单', ST: '销售退货单',
  };

  protected readonly isReturn = computed(() => this.docType() === 'CT' || this.docType() === 'ST');
  protected readonly partyType = computed(() =>
    this.docType() === 'PO' || this.docType() === 'CT' ? 'SUPPLIER' : 'CUSTOMER',
  );

  /** 商品下拉 label 格式化函数，传给 RemoteSearchSelectComponent 的 formatter 输入。 */
  protected readonly formatProduct = formatProductLabel;

  ngOnInit(): void {
    this.fetchOptions();
    // 订阅参数变化：同组件不同 :type 复用实例时,ngOnInit 只跑一次,
    // 必须监听 paramMap 才能把 docType 同步到信号里、重置表单
    this.route.paramMap.pipe(takeUntilDestroyed(this.destroyRef)).subscribe((p) => {
      const t = p.get('type') ?? this.type ?? '';
      const id = p.get('id') ?? this.id ?? '';
      this.resetForm();
      this.docType.set(t);
      if (id) {
        this.loadDoc(Number(id));
      } else {
        this.addLine();
      }
    });
  }

  /** 切单据类型/进入编辑前的清场,避免上一张单据的数据残留 */
  private resetForm(): void {
    this.docNo.set('');
    this.status.set('DRAFT');
    this.docDiscount.set(100);
    this.headerForm.reset({
      biz_date: new Date(),
      party_id: null,
      warehouse_id: null,
      invoice_type: '收据',
      doc_discount: 100,
      contact_person: '',
      phone: '',
      payment_method: '现金',
      payment_account: '',
      summary: '',
    });
    this.linesArray.clear();
    this.lineUnits.set({});
    this.totalQty.set(0);
    this.totalAmount.set(0);
    this.totalTax.set(0);
    this.finalAmount.set(0);
  }

  private fetchOptions(): void {
    this.api.get<PartyOpt[]>('customers/options').subscribe((r) => this.customers.set(r ?? []));
    this.api.get<PartyOpt[]>('suppliers/options').subscribe((r) => this.suppliers.set(r ?? []));
    this.api.get<WarehouseOpt[]>('warehouses/options').subscribe((r) => this.warehouses.set(r ?? []));
    this.api.get<ProductOpt[]>('products/options').subscribe((r) => this.products.set(r ?? []));
    this.api.get<Array<{ id: number; code: string; name: string }>>('units/options')
      .subscribe((r) => this.unitCache.set(r ?? []));
  }

  private loadDoc(id: number): void {
    this.api.get<{ header: any; lines: any[] }>(`docs/${id}`).subscribe((doc) => {
      this.docNo.set(doc.header.doc_no);
      this.status.set(doc.header.status);
      this.docDiscount.set(safeNum(doc.header.doc_discount, 100));
      // 数值字段必须 safeNum 兜底，null/字符串/"100" 都不能直接进 nz-input-number 的 FormControl
      this.headerForm.patchValue({
        biz_date: new Date(doc.header.biz_date),
        party_id: doc.header.party_id,
        warehouse_id: doc.header.warehouse_id,
        invoice_type: doc.header.invoice_type,
        doc_discount: safeNum(doc.header.doc_discount, 100),
        contact_person: doc.header.contact_person,
        phone: doc.header.phone,
        payment_method: doc.header.payment_method,
        payment_account: doc.header.payment_account,
        summary: doc.header.summary,
      });
      this.linesArray.clear();
      for (const l of doc.lines) {
        this.linesArray.push(this.fb.group({
          product_id: [l.product_id, Validators.required],
          unit_id: [l.unit_id],
          quantity: [safeNum(l.quantity, 0), [Validators.required, Validators.min(0.0001)]],
          original_price: [safeNum(l.original_price, 0), Validators.required],
          discount_rate: [safeNum(l.discount_rate, 100), [Validators.required, Validators.min(0), Validators.max(100)]],
          tax_rate: [safeNum(l.tax_rate, 0), [Validators.min(0)]],
          is_gift: [l.is_gift],
          batch_no: [l.batch_no ?? ''],
          production_date: [l.production_date ? new Date(l.production_date) : null],
          expire_date: [l.expire_date ? new Date(l.expire_date) : null],
          remark: [l.remark ?? ''],
        }));
      }
      // 回填多单位选项(每行独立查一次;失败不致命)
      this.loadLineUnitsForExisting(doc.lines);
      this.recalc();
    });
  }

  /** 编辑已存在单据时,逐行拉多单位选项,以便“单位”下拉能显示已选值 */
  private loadLineUnitsForExisting(lines: Array<{ product_id: number }>): void {
    const unitNames = new Map<number, string>();
    for (const u of this.unitCache()) unitNames.set(u.id, u.name);
    lines.forEach((l, i) => {
      if (!l.product_id) return;
      this.api.get<Array<{ unit_id: number; is_base: boolean; conversion: number;
                          purchase_price: number | null; sale_price: number | null }>>(
        `products/${l.product_id}/units`,
      ).subscribe((rows) => {
        const list: LineUnitOpt[] = (rows ?? []).map((r) => ({
          label: unitNames.get(r.unit_id) ?? `#${r.unit_id}`,
          value: r.unit_id,
          is_base: r.is_base,
          conversion: safeNum(r.conversion, 1),
          purchase_price: r.purchase_price ?? null,
          sale_price: r.sale_price ?? null,
        }));
        this.lineUnits.update((m) => ({ ...m, [i]: list }));
      });
    });
  }

  protected addLine(): void {
    this.linesArray.push(this.fb.group({
      product_id: [null, Validators.required],
      unit_id: [null],
      quantity: [1, [Validators.required, Validators.min(0.0001)]],
      original_price: [0, Validators.required],
      discount_rate: [100, [Validators.required, Validators.min(0), Validators.max(100)]],
      tax_rate: [0, [Validators.min(0)]],
      is_gift: [false],
      batch_no: [''],
      production_date: [null],
      expire_date: [null],
      remark: [''],
    }));
  }

  protected removeLine(i: number): void {
    this.linesArray.removeAt(i);
    // 同步收缩 lineUnits:删除该行,并把后续行的索引前移
    this.lineUnits.update((m) => {
      const next: Record<number, LineUnitOpt[]> = {};
      for (const k of Object.keys(m)) {
        const idx = Number(k);
        if (idx < i) next[idx] = m[idx];
        else if (idx > i) next[idx - 1] = m[idx];
      }
      return next;
    });
    this.recalc();
  }

  /** 给模板取某行的单位选项,空时返回空数组 */
  protected lineUnitOptions(i: number): LineUnitOpt[] {
    return this.lineUnits()[i] ?? [];
  }

  protected onProductChange(i: number): void {
    const line = this.linesArray.at(i);
    const pid = line.get('product_id')?.value;
    const p = this.products().find((x) => x.id === pid);
    if (!p) return;
    // 商品级默认单价 + 默认走基本单位
    const price = this.docType() === 'PO' || this.docType() === 'CT' ? p.purchase_price : p.sale_price;
    line.patchValue({
      original_price: price ?? 0,
      unit_id: p.base_unit_id,
    });
    // 拉该商品的多单位列表,失败/未配置则只用基本单位
    this.api.get<Array<{ unit_id: number; is_base: boolean; conversion: number;
                        purchase_price: number | null; sale_price: number | null }>>(
      `products/${p.id}/units`,
    ).subscribe((rows) => {
      const unitNames = new Map<number, string>(); // 单位名查表
      // 简化:直接用 unit_id 当显示;真要展示中文名,可在 fetchOptions 里 cache units/options。
      // 此处通过 units 选项 cache
      for (const u of this.unitCache()) unitNames.set(u.id, u.name);
      const list: LineUnitOpt[] = (rows ?? []).map((r) => ({
        label: unitNames.get(r.unit_id) ?? `#${r.unit_id}`,
        value: r.unit_id,
        is_base: r.is_base,
        conversion: safeNum(r.conversion, 1),
        purchase_price: r.purchase_price ?? null,
        sale_price: r.sale_price ?? null,
      }));
      // 老数据兜底:若服务端无 base 行,前端用商品的 base_unit_id 加一行
      if (!list.some((u) => u.is_base) && p.base_unit_id) {
        list.unshift({
          label: unitNames.get(p.base_unit_id) ?? `#${p.base_unit_id}`,
          value: p.base_unit_id,
          is_base: true,
          conversion: 1,
          purchase_price: null,
          sale_price: null,
        });
      }
      this.lineUnits.update((m) => ({ ...m, [i]: list }));
    });
    this.recalc();
  }

  /** 行级单位切换:回填该单位的参考单价 */
  protected onLineUnitChange(i: number): void {
    const line = this.linesArray.at(i);
    const uid = line.get('unit_id')?.value;
    const list = this.lineUnits()[i] ?? [];
    const u = list.find((x) => x.value === uid);
    if (u) {
      const isPurchase = this.docType() === 'PO' || this.docType() === 'CT';
      const unitPrice = isPurchase ? u.purchase_price : u.sale_price;
      if (unitPrice != null) {
        line.patchValue({ original_price: unitPrice });
      }
    }
    this.recalc();
  }

  protected onLineChange(i: number): void {
    this.recalc();
  }

  protected onDiscountChange(): void {
    this.docDiscount.set(this.headerForm.get('doc_discount')?.value ?? 100);
    this.recalc();
  }

  private recalc(): void {
    let tQty = 0, tAmt = 0, tTax = 0;
    for (let i = 0; i < this.linesArray.length; i++) {
      const l = this.linesArray.at(i);
      const qty = safeNum(l.get('quantity')?.value, 0);
      const op = safeNum(l.get('original_price')?.value, 0);
      const dr = safeNum(l.get('discount_rate')?.value, 100);
      const tr = safeNum(l.get('tax_rate')?.value, 0);
      const isGift = !!l.get('is_gift')?.value;
      const up = isGift ? 0 : (op * dr) / 100;
      const amt = up * qty;
      const tax = amt * tr / 100;
      tQty += qty;
      tAmt += amt;
      tTax += tax;
    }
    const disc = safeNum(this.headerForm.get('doc_discount')?.value, 100);
    this.totalQty.set(safeFixed(tQty, 4));
    this.totalAmount.set(safeFixed(tAmt, 2));
    this.totalTax.set(safeFixed((tTax * disc) / 100, 2));
    this.finalAmount.set(safeFixed(((tAmt + tTax) * disc) / 100, 2));
  }

  protected lineAmount(i: number): number {
    const l = this.linesArray.at(i);
    const qty = safeNum(l.get('quantity')?.value, 0);
    const op = safeNum(l.get('original_price')?.value, 0);
    const dr = safeNum(l.get('discount_rate')?.value, 100);
    const isGift = !!l.get('is_gift')?.value;
    const up = isGift ? 0 : (op * dr) / 100;
    return safeFixed(up * qty, 2);
  }

  protected lineUnitPrice(i: number): number {
    const l = this.linesArray.at(i);
    const op = safeNum(l.get('original_price')?.value, 0);
    const dr = safeNum(l.get('discount_rate')?.value, 100);
    const isGift = !!l.get('is_gift')?.value;
    return isGift ? 0 : safeFixed((op * dr) / 100, 4);
  }

  protected save(post: boolean): void {
    if (this.headerForm.invalid) {
      Object.values(this.headerForm.controls).forEach((c) => c.markAsDirty());
      this.message.warning('请填写完整表头');
      return;
    }
    if (this.linesArray.length === 0) {
      this.message.warning('请至少添加 1 条明细');
      return;
    }
    const h = this.headerForm.value;
    const body = {
      doc_type: this.docType(),
      header: {
        ...h,
        party_type: this.partyType(),
        biz_date: this.toDateStr(h.biz_date),
      },
      lines: this.linesArray.controls.map((ctrl, idx) => {
        const v = ctrl.value;
        return {
          line_no: idx + 1,
          product_id: Number(v.product_id),
          unit_id: v.unit_id ? Number(v.unit_id) : null,
          quantity: Number(v.quantity),
          original_price: Number(v.original_price),
          discount_rate: Number(v.discount_rate),
          tax_rate: Number(v.tax_rate ?? 0),
          is_gift: !!v.is_gift,
          batch_no: v.batch_no,
          production_date: this.toDateStr(v.production_date),
          expire_date: this.toDateStr(v.expire_date),
          is_return: this.isReturn(),
          remark: v.remark,
        };
      }),
    };
    this.api.post<unknown>('docs', body).subscribe({
      next: (r: any) => {
        this.message.success('已保存并过账');
        this.docNo.set(r?.header?.doc_no ?? '');
        this.status.set('POSTED');
        void this.router.navigate(['/docs', this.docType(), r?.header?.id ?? '']);
      },
    });
  }

  protected cancel(): void {
    void this.router.navigateByUrl('/docs');
  }

  private toDateStr(d: Date | null | undefined): string | null {
    if (!d) return null;
    const y = d.getFullYear();
    const m = (d.getMonth() + 1).toString().padStart(2, '0');
    const day = d.getDate().toString().padStart(2, '0');
    return `${y}-${m}-${day}`;
  }
}
