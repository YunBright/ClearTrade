import { CommonModule } from '@angular/common';
import {
  ChangeDetectionStrategy,
  ChangeDetectorRef,
  Component,
  Input,
  OnChanges,
  SimpleChanges,
  forwardRef,
  inject,
  Output,
  EventEmitter,
} from '@angular/core';
import { ControlValueAccessor, FormsModule, NG_VALUE_ACCESSOR } from '@angular/forms';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { toPinyin, toPinyinInitials } from '../../core/utils/pinyin.util';

/** 通用下拉项。doc-editor 中的 PartyOpt/WarehouseOpt/ProductOpt 都兼容此结构。 */
export interface RemoteSearchItem {
  id: number;
  code: string;
  name: string;
  /** 选填：附加显示片段（如商品规格）。 */
  spec?: string;
}

/**
 * 远程数据下拉 + 客户端三段搜索（编号 / 名称 / 拼音首字母）。
 *
 * 用法示例：
 *   <app-remote-search-select
 *     [options]="customers()"
 *     formControlName="party_id"
 *     [enablePinyin]="true"
 *     placeholder="请选择客户">
 *   </app-remote-search-select>
 *
 * 设计要点：
 * - 独立 standalone 组件，OnPush。
 * - 用 ngModel + NG_VALUE_ACCESSOR 桥接 ng-zorro nz-select，所以支持 formControlName。
 * - 用 nzServerSearch=true 关闭 ng-zorro 自带过滤，改用我们的三段过滤+排序。
 * - 显式 ngOnChanges + markForCheck 触发 CD，避免 OnPush + signal 在某些边缘情况下的反应性 bug。
 */
@Component({
  selector: 'app-remote-search-select',
  standalone: true,
  imports: [CommonModule, FormsModule, NzSelectModule],
  templateUrl: './remote-search-select.component.html',
  styleUrl: './remote-search-select.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
  providers: [
    {
      provide: NG_VALUE_ACCESSOR,
      useExisting: forwardRef(() => RemoteSearchSelectComponent),
      multi: true,
    },
  ],
})
export class RemoteSearchSelectComponent implements ControlValueAccessor, OnChanges {
  private readonly cdr = inject(ChangeDetectorRef);

  // ---- inputs ----
  private _options: RemoteSearchItem[] = [];
  @Input({ required: true })
  set options(v: RemoteSearchItem[] | null | undefined) {
    this._options = v ?? [];
  }
  get options(): RemoteSearchItem[] {
    return this._options;
  }

  @Input() placeholder = '请选择';
  @Input() disabled = false;
  @Input() allowClear = true;
  /** CSS width，传到 nz-select 的 style。 */
  @Input() width = '100%';
  /** 是否启用拼音首字母 / 全拼 搜索。仓库等无需拼音的字段传 false。 */
  @Input() enablePinyin = false;
  /** 过滤后最多展示多少条；超出会追加一条"请缩小范围"提示。 */
  @Input() maxResults = 200;
  /** 自定义 label 格式；默认 `${code} ${name}`。商品可传 `(o) => \`${o.code} ${o.name} / ${o.spec ?? ''}\``。 */
  @Input() formatter: ((o: RemoteSearchItem) => string) | null = null;
  /** 弹出层最小宽度。避免列宽太窄时下拉选项被截断。 */
  @Input() dropdownMinWidth: string | null = null;
  /** 弹出层是否对齐触发器宽度；默认 false，让弹出层可以更宽。 */
  @Input() dropdownMatchSelectWidth = false;

  // ---- outputs ----
  @Output() valueChange = new EventEmitter<RemoteSearchItem | null>();
  @Output() searchChange = new EventEmitter<string>();

  // ---- internal state ----
  /** 用户输入的搜索词。 */
  protected searchTerm = '';
  /** 当前展示给 nzOptions 的格式化数组。 */
  protected nzOptions: Array<{ label: string; value: number; disabled?: boolean }> = [];

  // ---- CVA ----
  protected innerValue: number | null = null;
  private onChange: (v: unknown) => void = () => {};
  private onTouched: () => void = () => {};

  ngOnChanges(_changes: SimpleChanges): void {
    // options / enablePinyin / maxResults / formatter 任意变化都重算
    this.recompute();
  }

  writeValue(v: number | null | undefined): void {
    this.innerValue = v ?? null;
  }
  registerOnChange(fn: (v: unknown) => void): void {
    this.onChange = fn;
  }
  registerOnTouched(fn: () => void): void {
    this.onTouched = fn;
  }
  setDisabledState(isDisabled: boolean): void {
    this.disabled = isDisabled;
  }

  // ---- event handlers ----
  protected onSearch(q: string): void {
    this.searchTerm = q ?? '';
    this.recompute();
    this.searchChange.emit(q ?? '');
  }

  protected onPick(v: number): void {
    // 跳过"请缩小范围"的占位项
    if (v === -1) return;
    // 单向 [ngModel]：需要手动同步 innerValue 才能让 trigger 显示选中项的 label
    this.innerValue = v;
    this.onChange(v);
    this.onTouched();
    const picked = this._options.find((o) => o.id === v) ?? null;
    this.valueChange.emit(picked);
  }

  /**
   * 给 nz-select 的弹出层设最小宽度，避免列宽太窄时下拉选项被截断。
   * 调用方传 `dropdownMinWidth="280px"` 即可。
   */
  protected dropdownStyle(): { [k: string]: string } | null {
    if (!this.dropdownMinWidth) return null;
    return { 'min-width': this.dropdownMinWidth };
  }

  // ---- core logic ----
  /**
   * 重算 nzOptions。
   * 三段过滤 + 排序：
   *   优先级：编号精确 > 编号开头 > 名称开头 > 编号包含 > 名称包含 > 拼音首字母开头/包含 > 全拼开头/包含。
   */
  private recompute(): void {
    const src = this._options;
    const fmt = this.formatter ?? defaultFormat;
    const qRaw = this.searchTerm.trim().toLowerCase();

    let matched: RemoteSearchItem[];
    if (!qRaw) {
      matched = src;
    } else {
      const scored: Array<{ item: RemoteSearchItem; score: number }> = [];
      for (const o of src) {
        const codeLc = o.code.toLowerCase();
        const nameLc = o.name.toLowerCase();
        let score = 0;

        // 1) 编号精确
        if (codeLc === qRaw) score = Math.max(score, 1000);
        // 2) 编号开头
        if (codeLc.startsWith(qRaw)) score = Math.max(score, 800);
        // 3) 名称开头（中文、ASCII 都算）
        if (nameLc.startsWith(qRaw)) score = Math.max(score, 700);
        // 4) 编号包含（模糊）
        if (codeLc.includes(qRaw)) score = Math.max(score, 500);
        // 5) 名称包含（模糊）
        if (nameLc.includes(qRaw)) score = Math.max(score, 400);

        if (this.enablePinyin) {
          const initials = toPinyinInitials(o.name).toLowerCase();
          const full = toPinyin(o.name).toLowerCase();
          // 6) 拼音首字母开头 > 包含
          if (initials.startsWith(qRaw)) score = Math.max(score, 600);
          else if (initials.includes(qRaw)) score = Math.max(score, 300);
          // 7) 全拼开头 > 包含
          if (full.startsWith(qRaw)) score = Math.max(score, 550);
          else if (full.includes(qRaw)) score = Math.max(score, 250);
        }

        if (score > 0) scored.push({ item: o, score });
      }
      scored.sort(
        (a, b) =>
          b.score - a.score ||
          a.item.code.localeCompare(b.item.code, 'zh-Hans-CN'),
      );
      matched = scored.map((x) => x.item);
    }

    const out: Array<{ label: string; value: number; disabled?: boolean }> = matched.map((o) => ({
      label: fmt(o),
      value: o.id,
    }));
    if (matched.length > this.maxResults) {
      out.length = this.maxResults;
      out.push({
        label: `已显示前 ${this.maxResults} 条，请缩小搜索范围`,
        value: -1,
        disabled: true,
      });
    }
    this.nzOptions = out;
    this.cdr.markForCheck();
  }
}

function defaultFormat(o: RemoteSearchItem): string {
  return o.code ? `${o.code} ${o.name}` : o.name;
}