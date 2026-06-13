import { CommonModule } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { forkJoin } from 'rxjs';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzInputNumberModule } from 'ng-zorro-antd/input-number';
import { NzMessageService } from 'ng-zorro-antd/message';
import { NzModalModule } from 'ng-zorro-antd/modal';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzSwitchModule } from 'ng-zorro-antd/switch';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzTagModule } from 'ng-zorro-antd/tag';
import { ApiService } from '../../../core/http/api.service';

interface UnitOpt {
  /** ng-zorro nz-select 通过 label/value 渲染 */
  label: string;
  value: number;
  code: string;
}

interface ProductUnitRow {
  /** server 返回时可能有,新行没有 */
  id?: number;
  product_id?: number;
  unit_id: number | null;
  is_base: boolean;
  /** 1 此单位 = conversion 个基本单位 */
  conversion: number | null;
  purchase_price: number | null;
  sale_price: number | null;
  is_default: boolean;
}

/**
 * 商品多单位配置弹窗。在商品列表行点“多单位”触发 open()。
 *
 * 数据语义:`conversion` = 1 此单位包含多少基本单位
 *   - 基本单位行 is_base=true、conversion=1(不可改)
 *   - 1 箱 = 144 支 → 箱行 conversion=144
 */
@Component({
  selector: 'app-product-units-modal',
  imports: [
    CommonModule,
    FormsModule,
    NzModalModule,
    NzTableModule,
    NzButtonModule,
    NzIconModule,
    NzSelectModule,
    NzInputNumberModule,
    NzSwitchModule,
    NzTagModule,
  ],
  template: `
    <nz-modal
      [nzVisible]="visible()"
      [nzTitle]="title()"
      nzWidth="900px"
      [nzFooter]="null"
      (nzOnCancel)="close()"
    >
      <ng-container *nzModalContent>
        <div class="hint">
          <nz-tag nzColor="blue">语义</nz-tag>
          <span>
            <code>换算率</code> = 1 此单位包含多少基本单位。例:基本单位是“支”,1 箱
            = 144 支 → 箱的换算率填 144。基本单位行固定 1,且不可删。
          </span>
        </div>

        <nz-table [nzData]="rows()" [nzShowPagination]="false" nzSize="small">
          <thead>
            <tr>
              <th style="width: 200px">单位</th>
              <th style="width: 100px">是否基本</th>
              <th style="width: 120px">换算率</th>
              <th style="width: 140px">参考进价</th>
              <th style="width: 140px">参考售价</th>
              <th style="width: 110px">默认开单</th>
              <th style="width: 80px">操作</th>
            </tr>
          </thead>
          <tbody>
            @for (r of rows(); track $index; let i = $index) {
              <tr>
                <td>
                  <nz-select
                    [(ngModel)]="r.unit_id"
                    [nzOptions]="unitOptions()"
                    nzShowSearch
                    style="width: 100%"
                    [nzDisabled]="r.is_base"
                  ></nz-select>
                </td>
                <td>
                  <nz-tag [nzColor]="r.is_base ? 'green' : 'default'">
                    {{ r.is_base ? '基本' : '辅' }}
                  </nz-tag>
                </td>
                <td>
                  <nz-input-number
                    [(ngModel)]="r.conversion"
                    [nzMin]="0.0001"
                    [nzPrecision]="4"
                    [nzDisabled]="r.is_base"
                    style="width: 100%"
                  ></nz-input-number>
                </td>
                <td>
                  <nz-input-number
                    [(ngModel)]="r.purchase_price"
                    [nzMin]="0"
                    [nzPrecision]="4"
                    style="width: 100%"
                  ></nz-input-number>
                </td>
                <td>
                  <nz-input-number
                    [(ngModel)]="r.sale_price"
                    [nzMin]="0"
                    [nzPrecision]="4"
                    style="width: 100%"
                  ></nz-input-number>
                </td>
                <td>
                  <nz-switch [(ngModel)]="r.is_default"></nz-switch>
                </td>
                <td>
                  <button
                    nz-button
                    nzType="text"
                    nzDanger
                    [disabled]="r.is_base"
                    (click)="removeRow(i)"
                  >
                    <span nz-icon nzType="delete"></span>
                  </button>
                </td>
              </tr>
            }
          </tbody>
        </nz-table>

        <div class="actions">
          <button nz-button nzType="dashed" (click)="addRow()">
            <span nz-icon nzType="plus"></span>
            添加单位
          </button>
          <div class="actions-right">
            <button nz-button (click)="close()">取消</button>
            <button nz-button nzType="primary" [nzLoading]="saving()" (click)="save()">保存</button>
          </div>
        </div>
      </ng-container>
    </nz-modal>
  `,
  styles: `
    .hint {
      margin-bottom: 12px;
      font-size: 13px;
      color: rgba(0, 0, 0, 0.65);
    }
    .hint code {
      background: #f5f5f5;
      padding: 0 4px;
      border-radius: 2px;
    }
    .actions {
      display: flex;
      justify-content: space-between;
      margin-top: 16px;
    }
    .actions-right > button {
      margin-left: 8px;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProductUnitsModalComponent {
  private readonly api = inject(ApiService);
  private readonly message = inject(NzMessageService);

  protected readonly visible = signal(false);
  protected readonly saving = signal(false);
  protected readonly productId = signal<number | null>(null);
  protected readonly productName = signal<string>('');
  protected readonly baseUnitId = signal<number | null>(null);
  protected readonly unitOptions = signal<UnitOpt[]>([]);
  protected readonly rows = signal<ProductUnitRow[]>([]);

  protected readonly title = computed(() =>
    `多单位配置 — ${this.productName() || '商品 #' + this.productId()}`,
  );

  /** 由 product-list 调用。row 是商品行,需要含 id/name/base_unit_id */
  open(row: Record<string, unknown>): void {
    const pid = Number(row['id']);
    const baseId = row['base_unit_id'] != null ? Number(row['base_unit_id']) : null;
    if (!pid || !baseId) {
      this.message.error('商品信息缺少 id 或基本单位');
      return;
    }
    this.productId.set(pid);
    this.productName.set(String(row['name'] ?? row['code'] ?? ''));
    this.baseUnitId.set(baseId);
    this.visible.set(true);
    this.load();
  }

  close(): void {
    this.visible.set(false);
    this.rows.set([]);
  }

  private load(): void {
    const pid = this.productId();
    if (!pid) return;
    forkJoin({
      units: this.api.get<{ id: number; code: string; name: string }[]>('units/options'),
      rows: this.api.get<ProductUnitRow[]>(`products/${pid}/units`),
    }).subscribe(({ units, rows }) => {
      this.unitOptions.set(
        (units ?? []).map((u) => ({ label: u.name, value: u.id, code: u.code })),
      );
      // 1) 服务端 product_unit 的事实先映射出来。
      const list: ProductUnitRow[] = (rows ?? []).map((r) => ({
        id: r.id,
        product_id: r.product_id,
        unit_id: r.unit_id,
        is_base: r.is_base,
        conversion: this.safeNum(r.conversion, 1),
        purchase_price: r.purchase_price ?? null,
        sale_price: r.sale_price ?? null,
        is_default: r.is_default,
      }));

      // 2) 基本单位是商品档案层的概念(product.base_unit_id 才是单一事实
      // 源),多单位配置只是它的镜像视图。把模态框里 is_base=true 那一行
      // 的 unit_id 强制对齐到商品列表传来的 base_unit_id:
      //   - 模态框打开永远显示"商品档案当前的基本单位",与编辑页一致;
      //   - 用户提交时,payload 的 is_base 行 unit_id = product.base_unit_id,
      //     后端 validateUnits 一定过;
      //   - 后端 ReplaceUnits 整表替换 product_unit 行,is_base 那一行被
      //     同步成 product.base_unit_id,DB 永远一致;
      //   - 用户在编辑页改基本单位 → 后端 Update 同步 product_unit →
      //     下次再开模态框,行 unit_id 跟着变,不需要用户在多单位面板里
      //     手动改任何东西。
      // 这是"基本单位不可改 + 多单位跟着商品档案走"的真正实现。
      const baseRow = list.find((r) => r.is_base);
      const productBase = this.baseUnitId();
      if (baseRow && productBase != null) {
        baseRow.unit_id = productBase;
      }

      if (!list.some((r) => r.is_base)) {
        // 服务端 product_unit 里根本没有 is_base 行——按商品档案的
        // base_unit_id 合成一行,让用户有起点可改。
        list.unshift({
          unit_id: this.baseUnitId(),
          is_base: true,
          conversion: 1,
          purchase_price: null,
          sale_price: null,
          is_default: true,
        });
      }
      this.rows.set(list);
    });
  }

  protected addRow(): void {
    this.rows.update((rs) => [
      ...rs,
      {
        unit_id: null,
        is_base: false,
        conversion: null,
        purchase_price: null,
        sale_price: null,
        is_default: false,
      },
    ]);
  }

  protected removeRow(i: number): void {
    this.rows.update((rs) => {
      const next = [...rs];
      next.splice(i, 1);
      return next;
    });
  }

  protected save(): void {
    const list = this.rows();
    const err = this.validate(list);
    if (err) {
      this.message.warning(err);
      return;
    }
    const pid = this.productId();
    if (!pid) return;
    const payload = list.map((r) => ({
      unit_id: r.unit_id,
      is_base: r.is_base,
      conversion: this.safeNum(r.conversion, 1),
      purchase_price: r.purchase_price,
      sale_price: r.sale_price,
      is_default: r.is_default,
    }));
    this.saving.set(true);
    this.api.put(`products/${pid}/units`, payload).subscribe({
      next: () => {
        this.saving.set(false);
        this.message.success('已保存');
        this.close();
      },
      error: () => this.saving.set(false),
    });
  }

  /** 客户端校验,与后端 validateUnits 对齐 */
  private validate(list: ProductUnitRow[]): string | null {
    if (list.length === 0) return '至少需要 1 行单位';
    const seen = new Set<number>();
    let baseCount = 0;
    for (let i = 0; i < list.length; i++) {
      const r = list[i];
      const idx = i + 1;
      if (r.unit_id == null) return `第 ${idx} 行: 请选择单位`;
      if (seen.has(r.unit_id)) return `第 ${idx} 行: 单位重复`;
      seen.add(r.unit_id);
      const c = this.safeNum(r.conversion, 0);
      if (!(c > 0)) return `第 ${idx} 行: 换算率必须大于 0`;
      if (r.is_base) {
        baseCount++;
        if (c !== 1) return `第 ${idx} 行: 基本单位换算率必须 = 1`;
        if (r.unit_id !== this.baseUnitId())
          return `第 ${idx} 行: 基本单位必须与商品档案 base_unit_id 一致`;
      }
    }
    if (baseCount !== 1) return '必须恰好有 1 行标记为基本单位';
    return null;
  }

  /** 容错数值转换,与 doc-editor 的 safeNum 同思路 */
  private safeNum(v: unknown, fallback: number): number {
    const n = Number(v);
    return Number.isFinite(n) ? n : fallback;
  }
}
