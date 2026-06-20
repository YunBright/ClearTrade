import { CommonModule } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  signal,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { NzButtonModule } from 'ng-zorro-antd/button';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzInputModule } from 'ng-zorro-antd/input';
import { NzMessageService } from 'ng-zorro-antd/message';
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal';
import { NzPopconfirmModule } from 'ng-zorro-antd/popconfirm';
import { NzSelectModule } from 'ng-zorro-antd/select';
import { NzTagModule } from 'ng-zorro-antd/tag';
import { NzTooltipModule } from 'ng-zorro-antd/tooltip';
import { ApiService, PageData } from '../../../core/http/api.service';
import { CATEGORY_LABELS, PROMPT_TEMPLATES } from './prompt-templates';
import {
  CategoryKey,
  PromptItem,
  PromptSetDto,
  PromptTemplate,
  SCENE_HINTS,
  SCENE_TAGS,
} from './prompt-organizer.types';

const SCENE_OPTIONS = [
  { label: '居家生活', value: '居家生活' },
  { label: '日常使用', value: '日常使用' },
  { label: '餐厅饭店', value: '餐厅饭店' },
  { label: '卧室宿舍', value: '卧室宿舍' },
  { label: '户外活动', value: '户外活动' },
  { label: '办公场景', value: '办公场景' },
  { label: '送礼场景', value: '送礼场景' },
  { label: '其他', value: '其他' },
];

const CATEGORY_OPTIONS: { label: string; value: CategoryKey }[] = [
  { label: '使用场景', value: 'SCENE' },
  { label: '产品图类型', value: 'PRODUCT_TYPE' },
];

function uuid(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID();
  }
  return 'id-' + Math.random().toString(36).slice(2) + Date.now().toString(36);
}

function autoGeneratePrompt(item: PromptItem): string {
  const style = item.style.trim() || '自然光、商业摄影、高清细节';
  const sceneHint = SCENE_HINTS[item.scene] ?? '';
  const parts: (string | null)[] = [
    `【商品图 ${item.index}】${item.title || '未命名'}`,
    `商品：${item.productName || '（未填）'}`,
    item.keyFeatures ? `核心卖点：${item.keyFeatures}` : null,
    sceneHint ? `场景：${sceneHint}` : null,
    `风格：${style}`,
    '画面：主体居中、突出质感、构图干净、1688 主图规范',
  ];
  return parts.filter((p): p is string => Boolean(p)).join('；');
}

function buildBlank(): PromptItem {
  return {
    id: uuid(),
    index: 1,
    title: '',
    scene: '其他',
    productName: '',
    keyFeatures: '',
    style: '',
    finalPrompt: '',
  };
}

@Component({
  selector: 'app-prompt-organizer',
  standalone: true,
  imports: [
    CommonModule,
    FormsModule,
    NzButtonModule,
    NzIconModule,
    NzInputModule,
    NzSelectModule,
    NzModalModule,
    NzPopconfirmModule,
    NzTagModule,
    NzTooltipModule,
  ],
  templateUrl: './prompt-organizer.component.html',
  styleUrl: './prompt-organizer.component.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PromptOrganizerComponent {
  private readonly api = inject(ApiService);
  private readonly message = inject(NzMessageService);
  // NzModalService 仅保留为可注入；当前未直接弹系统确认框（用 nz-popconfirm + 简单 confirm 即可）

  // ===== 状态 =====
  protected readonly slots = signal<PromptItem[]>([buildBlank()]);
  protected readonly selectedId = signal<string>(this.slots()[0].id);
  // slot.id -> 用户是否已手改过 finalPrompt。手改后再编辑其他字段不再覆盖。
  protected readonly dirtyFlags = signal<Record<string, boolean>>({});

  protected readonly savedSets = signal<PromptSetDto[]>([]);
  protected readonly currentSetId = signal<number | null>(null);
  protected readonly currentSetName = signal<string>('');
  protected readonly savingNameOpen = signal(false);
  protected readonly savingName = signal('');

  protected readonly templates = PROMPT_TEMPLATES;
  protected readonly sceneOptions = SCENE_OPTIONS;
  protected readonly categoryOptions = CATEGORY_OPTIONS;
  protected readonly categoryLabels = CATEGORY_LABELS;
  protected readonly sceneTags = SCENE_TAGS;

  protected readonly activeCategory = signal<CategoryKey>('SCENE');
  protected readonly visibleTemplates = computed<PromptTemplate[]>(() =>
    this.templates.filter((t) => t.category === this.activeCategory()),
  );

  protected readonly selected = computed<PromptItem | null>(() => {
    const id = this.selectedId();
    return this.slots().find((s) => s.id === id) ?? null;
  });

  protected readonly combinedOutput = computed<string>(() => {
    const list = this.slots();
    if (list.length === 0) return '';
    return list
      .map((s) => {
        const title = s.title?.trim() || `图 ${s.index}`;
        const body = s.finalPrompt?.trim() || autoGeneratePrompt(s);
        return `--- 图 ${s.index}（${title}） ---\n${body}`;
      })
      .join('\n\n');
  });

  constructor() {
    this.fetchSavedSets();
  }

  // ===== 槽位操作 =====
  protected addSlot(): void {
    const list = this.slots();
    const next: PromptItem = { ...buildBlank(), index: list.length + 1 };
    this.slots.set([...list, next]);
    this.selectedId.set(next.id);
  }

  protected selectSlot(id: string): void {
    this.selectedId.set(id);
  }

  protected removeSlot(id: string): void {
    const list = this.slots();
    if (list.length <= 1) {
      this.message.warning('至少保留 1 个槽位');
      return;
    }
    const next = list.filter((s) => s.id !== id).map((s, i) => ({ ...s, index: i + 1 }));
    this.slots.set(next);
    if (this.selectedId() === id) {
      this.selectedId.set(next[0].id);
    }
    const flags = { ...this.dirtyFlags() };
    delete flags[id];
    this.dirtyFlags.set(flags);
  }

  protected duplicateSlot(id: string): void {
    const list = this.slots();
    const src = list.find((s) => s.id === id);
    if (!src) return;
    const copy: PromptItem = {
      ...src,
      id: uuid(),
      index: list.length + 1,
      title: src.title ? `${src.title} 副本` : '',
    };
    this.slots.set([...list, copy]);
    this.dirtyFlags.set({ ...this.dirtyFlags(), [copy.id]: true });
    this.selectedId.set(copy.id);
    this.message.success('已复制槽位');
  }

  protected moveSlot(id: string, dir: -1 | 1): void {
    const list = [...this.slots()];
    const idx = list.findIndex((s) => s.id === id);
    const swap = idx + dir;
    if (idx < 0 || swap < 0 || swap >= list.length) return;
    [list[idx], list[swap]] = [list[swap], list[idx]];
    const renum = list.map((s, i) => ({ ...s, index: i + 1 }));
    this.slots.set(renum);
  }

  // ===== 编辑器字段更新 =====
  protected updateField<K extends keyof PromptItem>(key: K, value: PromptItem[K]): void {
    const id = this.selectedId();
    this.slots.update((list) =>
      list.map((s) => {
        if (s.id !== id) return s;
        const updated: PromptItem = { ...s, [key]: value };
        if (key !== 'finalPrompt' && key !== 'index') {
          const dirty = this.dirtyFlags()[id];
          if (!dirty) {
            updated.finalPrompt = autoGeneratePrompt(updated);
          }
        }
        return updated;
      }),
    );
  }

  protected onFinalPromptInput(value: string): void {
    const id = this.selectedId();
    this.slots.update((list) =>
      list.map((s) => (s.id === id ? { ...s, finalPrompt: value } : s)),
    );
    this.dirtyFlags.set({ ...this.dirtyFlags(), [id]: true });
  }

  protected resetFinalPrompt(): void {
    const id = this.selectedId();
    this.slots.update((list) =>
      list.map((s) => {
        if (s.id !== id) return s;
        return { ...s, finalPrompt: autoGeneratePrompt(s) };
      }),
    );
    const flags = { ...this.dirtyFlags() };
    delete flags[id];
    this.dirtyFlags.set(flags);
    this.message.success('已重置为自动生成');
  }

  // ===== 模板套用 =====
  protected applyTemplate(t: PromptTemplate): void {
    if (!this.selected()) {
      this.message.warning('请先在左侧选择一个槽位');
      return;
    }
    const id = this.selectedId();
    const rendered = this.renderTemplate(t.body);
    this.slots.update((list) =>
      list.map((s) => (s.id === id ? { ...s, finalPrompt: rendered } : s)),
    );
    this.dirtyFlags.set({ ...this.dirtyFlags(), [id]: true });
    this.message.success(`已套用模板「${t.name}」`);
  }

  private renderTemplate(body: string): string {
    const item = this.selected();
    if (!item) return body;
    const productName = item.productName.trim() || '该商品';
    const keyFeatures = item.keyFeatures.trim() || '主要卖点';
    const style = item.style.trim() || '自然光、商业摄影、高清细节';
    return body
      .replaceAll('{productName}', productName)
      .replaceAll('{keyFeatures}', keyFeatures)
      .replaceAll('{style}', style);
  }

  // ===== 集合：保存 / 加载 / 删除 =====
  private fetchSavedSets(): void {
    this.api
      .get<PageData<PromptSetDto>>('tools/prompt-sets', { page: 1, size: 100 })
      .subscribe({
        next: (d) => this.savedSets.set(d?.items ?? []),
        error: () => this.savedSets.set([]),
      });
  }

  protected onPickSavedSet(id: number | null): void {
    if (id == null) {
      this.currentSetId.set(null);
      this.currentSetName.set('');
      return;
    }
    const found = this.savedSets().find((s) => s.id === id);
    if (!found) return;
    this.api.get<PromptSetDto>(`tools/prompt-sets/${id}`).subscribe({
      next: (d) => {
        if (!d) return;
        // 后端 items 不含客户端 id，补一个；index 用后端值
        const items: PromptItem[] = (d.items ?? []).map((it) => ({
          ...it,
          id: uuid(),
        }));
        this.slots.set(items.length ? items : [buildBlank()]);
        this.dirtyFlags.set({});
        this.selectedId.set(items[0]?.id ?? this.slots()[0].id);
        this.currentSetId.set(d.id);
        this.currentSetName.set(d.name);
        this.message.success(`已加载「${d.name}」`);
      },
    });
  }

  protected openSaveDialog(): void {
    this.savingName.set(this.currentSetName() || '');
    this.savingNameOpen.set(true);
  }

  protected closeSaveDialog(): void {
    this.savingNameOpen.set(false);
  }

  protected confirmSave(): void {
    const name = this.savingName().trim();
    if (!name) {
      this.message.warning('请输入集合名称');
      return;
    }
    // 去掉客户端 id 字段以匹配后端模型
    const items = this.slots().map(({ id, ...rest }) => rest);
    const payload = { name, items };
    const currentId = this.currentSetId();
    const obs =
      currentId == null
        ? this.api.post<PromptSetDto>('tools/prompt-sets', payload)
        : this.api.put<PromptSetDto>(`tools/prompt-sets/${currentId}`, payload);
    obs.subscribe({
      next: (d) => {
        this.message.success(currentId == null ? '已保存' : '已更新');
        this.currentSetId.set(d.id);
        this.currentSetName.set(d.name);
        this.savingNameOpen.set(false);
        this.fetchSavedSets();
      },
    });
  }

  protected removeCurrentSet(): void {
    const id = this.currentSetId();
    if (id == null) {
      this.message.warning('当前未加载已保存的集合');
      return;
    }
    this.api.delete(`tools/prompt-sets/${id}`).subscribe({
      next: () => {
        this.message.success('已删除');
        this.currentSetId.set(null);
        this.currentSetName.set('');
        this.fetchSavedSets();
      },
    });
  }

  // ===== 复制 / 导出 =====
  protected async copyCurrentSlot(): Promise<void> {
    const sel = this.selected();
    if (!sel) return;
    const text = (sel.finalPrompt || autoGeneratePrompt(sel)).trim();
    if (!text) {
      this.message.warning('当前槽位提示词为空');
      return;
    }
    await this.copyToClipboard(text);
    this.message.success('已复制本槽');
  }

  protected async copyAll(): Promise<void> {
    const text = this.combinedOutput().trim();
    if (!text) {
      this.message.warning('没有可复制的内容');
      return;
    }
    await this.copyToClipboard(text);
    this.message.success('已复制全部');
  }

  protected exportTxt(): void {
    const text = this.combinedOutput();
    if (!text) {
      this.message.warning('没有可导出的内容');
      return;
    }
    const blob = new Blob([text], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    const stamp =
      now.getFullYear() +
      pad(now.getMonth() + 1) +
      pad(now.getDate()) +
      '-' +
      pad(now.getHours()) +
      pad(now.getMinutes());
    a.href = url;
    a.download = `prompts-${stamp}.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    this.message.success('已导出 TXT');
  }

  private async copyToClipboard(text: string): Promise<void> {
    try {
      if (navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(text);
        return;
      }
    } catch {
      // fall through to fallback
    }
    // Fallback for older browsers / iframes
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand('copy');
    } catch {
      this.message.error('复制失败，请手动复制');
    }
    document.body.removeChild(ta);
  }

  // ===== 模板分类切换 =====
  protected setCategory(c: CategoryKey): void {
    this.activeCategory.set(c);
  }

  // ===== 辅助 =====
  protected truncate(s: string | undefined, n: number): string {
    const v = (s ?? '').trim();
    return v.length > n ? v.slice(0, n) + '…' : v;
  }

  protected promptForSlot(item: PromptItem): string {
    if (item.finalPrompt?.trim()) return item.finalPrompt;
    return autoGeneratePrompt(item);
  }

  protected countOfCategory(c: CategoryKey): number {
    return this.templates.filter((t) => t.category === c).length;
  }
}
