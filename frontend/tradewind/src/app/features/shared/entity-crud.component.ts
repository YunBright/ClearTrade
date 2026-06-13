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
import { FormBuilder, FormGroup, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { NzTableModule } from 'ng-zorro-antd/table';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzInputModule } from 'ng-zorro-antd/input';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzTagModule } from 'ng-zorro-antd/tag';
import { NzFormModule } from 'ng-zorro-antd/form';
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzInputNumberModule } from 'ng-zorro-antd/input-number';
import { NzSwitchModule } from 'ng-zorro-antd/switch';
import { NzMessageService } from 'ng-zorro-antd/message';
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker';
import { NzPopconfirmModule } from 'ng-zorro-antd/popconfirm';
import { ApiService, PageData } from '../../core/http/api.service';

export interface ColumnDef {
  key: string;
  label: string;
  type?: 'text' | 'number' | 'boolean' | 'date' | 'tag';
  width?: string;
  tagColors?: { [value: string]: string };
}

export interface FormFieldDef {
  key: string;
  label: string;
  type: 'text' | 'number' | 'switch' | 'select' | 'select-remote' | 'date' | 'textarea';
  required?: boolean;
  /** 'select' 类型的静态选项 */
  options?: { label: string; value: unknown }[];
  /** 'select-remote' 类型的 API 路径（不含 /api/v1/），返回 {id, code, name}[] */
  optionPath?: string;
  defaultValue?: unknown;
}

/** 后端 /options 接口的统一返回项 */
export interface OptionItem {
  id: number;
  code: string;
  name: string;
}

export interface EntityConfig {
  /** 资源路径（不含 /api/v1/） */
  path: string;
  /** 列表页面标题 */
  title: string;
  /** 表格列定义 */
  columns: ColumnDef[];
  /** 表单字段定义（按顺序） */
  formFields: FormFieldDef[];
  /** 是否支持软删按钮（默认 true） */
  softDelete?: boolean;
  /** 创建时是否跳过一些字段（仅显示部分） */
  excludeOnCreate?: string[];
}

/** 行内可选额外操作（如商品行的“多单位”按钮） */
export interface RowAction {
  label: string;
  onClick: () => void;
}

/**
 * 通用实体 CRUD 页面。所有基础资料页（商品/客户/供应商/仓库/单位/分类/员工/部门）都用它。
 */
@Component({
  selector: 'app-entity-crud',
  imports: [
    CommonModule,
    FormsModule,
    ReactiveFormsModule,
    NzTableModule,
    NzButtonModule,
    NzInputModule,
    NzIconModule,
    NzTagModule,
    NzFormModule,
    NzModalModule,
    NzSelectModule,
    NzInputNumberModule,
    NzSwitchModule,
    NzDatePickerModule,
    NzPopconfirmModule,
  ],
  templateUrl: './entity-crud.component.html',
  styleUrl: './entity-crud.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class EntityCrudComponent implements OnInit {
  @Input({ required: true }) config!: EntityConfig;
  /**
   * 可选:行级额外操作(渲染在“编辑/删除”之后)。
   * 用函数返回数组,而不是数组直接传,这样调用方可以根据 row 内容计算,
   * 同时避免 OnPush 因数组引用变化而触发不必要的重渲染。
   */
  @Input() extraRowActions?: (row: Record<string, unknown>) => RowAction[];

  private readonly api = inject(ApiService);
  private readonly fb = inject(FormBuilder);
  private readonly modal = inject(NzModalService);
  private readonly message = inject(NzMessageService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly items = signal<Record<string, unknown>[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly size = signal(20);
  protected readonly loading = signal(false);
  protected readonly keyword = signal('');
  protected readonly modalOpen = signal(false);
  protected readonly editing = signal<Record<string, unknown> | null>(null);
  protected readonly form: FormGroup = this.fb.group({});

  /**
   * 远程下拉选项缓存：以 field.key 为 key，存对应的 signal。
   * 用 Map + signal 包裹，既能按需懒加载，又能让模板用 [nzOptions] 拿到响应式数组。
   */
  private readonly remoteOptions = new Map<string, ReturnType<typeof signal<OptionItem[]>>>();
  /** 标记某个远程字段是否已加载完成（成功或空返回都算"完成"，避免重复请求） */
  private readonly remoteLoaded = new Set<string>();
  /** 标记某个远程字段当前正在请求中（避免并发） */
  private readonly remoteLoading = new Set<string>();

  protected readonly showColumns = computed(() => this.config.columns);
  protected readonly showFormFields = computed(() => {
    const editing = this.editing();
    if (editing || !this.config.excludeOnCreate) return this.config.formFields;
    return this.config.formFields.filter((f) => !this.config.excludeOnCreate!.includes(f.key));
  });

  ngOnInit(): void {
    this.buildForm();
    this.fetch();
  }

  /**
   * 类型对应的初始/兜底值。number 必须是 number，绝不能回退到 ''，否则
   * 绑到 nz-input-number 的 FormControl 在 writeValue 时会调 .toFixed 抛 TypeError。
   */
  private defaultFor(f: FormFieldDef): unknown {
    if (f.defaultValue !== undefined) return f.defaultValue;
    switch (f.type) {
      case 'switch': return false;
      case 'number': return null;
      default: return '';
    }
  }

  private buildForm(): void {
    // form 在 ngOnInit 重建；旧 form 替换
    Object.keys(this.form.controls).forEach((k) => this.form.removeControl(k));
    this.form.setControl('dyn', this.fb.group(
      this.config.formFields.reduce((acc, f) => {
        const validators = f.required ? [Validators.required] : [];
        acc[f.key] = [this.defaultFor(f), validators];
        return acc;
      }, {} as Record<string, unknown[]>),
    ));
  }

  protected fetch(): void {
    this.loading.set(true);
    this.api.get<PageData<Record<string, unknown>>>(this.config.path, {
      page: this.page(),
      size: this.size(),
      q: this.keyword() || undefined,
    }).subscribe({
      next: (data) => {
        this.items.set(data.items ?? []);
        this.total.set(data.total ?? 0);
        this.loading.set(false);
      },
      error: () => this.loading.set(false),
    });
  }

  protected onSearch(): void {
    this.page.set(1);
    this.fetch();
  }

  protected onPageChange(p: number, s: number): void {
    this.page.set(p);
    this.size.set(s);
    this.fetch();
  }

  protected openCreate(): void {
    this.editing.set(null);
    this.resetForm();
    this.ensureRemoteOptions();
    this.modalOpen.set(true);
  }

  protected openEdit(row: Record<string, unknown>): void {
    this.editing.set(row);
    const group = this.form.get('dyn') as FormGroup;
    for (const f of this.config.formFields) {
      // 数值字段缺失时保 null（绝不能塞 ''，否则 nz-input-number.writeValue 会炸）
      const raw = row[f.key];
      const value = f.type === 'number' && (raw === null || raw === undefined || raw === '')
        ? null
        : raw ?? this.defaultFor(f);
      group.get(f.key)?.setValue(value);
    }
    this.ensureRemoteOptions();
    this.modalOpen.set(true);
  }

  /**
   * 取得（或懒创建）某个远程下拉字段的选项 signal。
   * 模板用这个方法拿数据，避免把 Map 本身暴露出去。
   */
  protected remoteOptionsFor(key: string): OptionItem[] {
    let s = this.remoteOptions.get(key);
    if (!s) {
      s = signal<OptionItem[]>([]);
      this.remoteOptions.set(key, s);
    }
    return s();
  }

  /**
   * 把后端 {id, code, name}[] 格式化成 nz-select 需要的 {label, value}[]。
   * 缓存与 remoteOptionsFor 共享，调用方传 key 即可。
   */
  protected remoteSelectOptions(key: string): { label: string; value: number }[] {
    return this.remoteOptionsFor(key).map((o) => ({
      label: o.code ? `${o.code} ${o.name}` : o.name,
      value: o.id,
    }));
  }

  /**
   * 拉取表单里所有 type === 'select-remote' 字段的选项。
   * 已加载或正在加载的跳过；请求完成后写回对应的 signal。
   */
  private ensureRemoteOptions(): void {
    for (const f of this.config.formFields) {
      if (f.type !== 'select-remote' || !f.optionPath) continue;
      if (this.remoteLoaded.has(f.key) || this.remoteLoading.has(f.key)) continue;
      this.loadRemoteOptions(f);
    }
  }

  private loadRemoteOptions(f: FormFieldDef): void {
    this.remoteLoading.add(f.key);
    let target = this.remoteOptions.get(f.key);
    if (!target) {
      target = signal<OptionItem[]>([]);
      this.remoteOptions.set(f.key, target);
    }
    this.api.get<OptionItem[]>(f.optionPath!).pipe(
      takeUntilDestroyed(this.destroyRef),
    ).subscribe({
      next: (items) => {
        target!.set(items ?? []);
        this.remoteLoaded.add(f.key);
        this.remoteLoading.delete(f.key);
      },
      error: () => {
        this.remoteLoaded.add(f.key);
        this.remoteLoading.delete(f.key);
        this.message.warning(`加载「${f.label}」选项失败`);
      },
    });
  }

  protected closeModal(): void {
    this.modalOpen.set(false);
    this.editing.set(null);
  }

  private resetForm(): void {
    const group = this.form.get('dyn') as FormGroup;
    for (const f of this.config.formFields) {
      group.get(f.key)?.setValue(this.defaultFor(f));
    }
  }

  protected save(): void {
    const group = this.form.get('dyn') as FormGroup;
    if (group.invalid) {
      Object.values(group.controls).forEach((c) => c.markAsDirty());
      this.message.warning('请检查表单');
      return;
    }
    const body = group.value;
    const editing = this.editing();
    const req$ = editing
      ? this.api.put(`${this.config.path}/${editing['id']}`, body)
      : this.api.post(this.config.path, body);
    req$.subscribe({
      next: () => {
        this.message.success('保存成功');
        this.closeModal();
        this.fetch();
      },
    });
  }

  protected remove(row: Record<string, unknown>): void {
    this.modal.confirm({
      nzTitle: `确认删除「${row['name'] ?? row['code']}」?`,
      nzContent: '删除后不可恢复',
      nzOkText: '确定',
      nzOkType: 'primary',
      nzCancelText: '取消',
      nzOnOk: () => {
        this.api.delete(`${this.config.path}/${row['id']}`).subscribe({
          next: () => {
            this.message.success('已删除');
            this.fetch();
          },
          error: (err) => {
            // 后端 Fail(c, errs.XXX) 形如 {code, message, data};兜底给出通用提示
            const msg = err?.error?.message ?? '删除失败';
            this.message.error(msg);
          },
        });
      },
    });
  }

  protected getValue(row: Record<string, unknown>, key: string): unknown {
    return row[key];
  }

  protected tagColor(col: ColumnDef, row: Record<string, unknown>): string {
    if (!col.tagColors) return 'default';
    const v = row[col.key];
    return col.tagColors[String(v)] ?? 'default';
  }
}
