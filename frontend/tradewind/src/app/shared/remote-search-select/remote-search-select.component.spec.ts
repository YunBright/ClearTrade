import { describe, expect, it, beforeEach } from 'vitest';
import { TestBed, ComponentFixture } from '@angular/core/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  RemoteSearchItem,
  RemoteSearchSelectComponent,
} from './remote-search-select.component';

const PRODUCTS: RemoteSearchItem[] = [
  { id: 1, code: 'SP001', name: '王宝' },
  { id: 2, code: 'SP002', name: '王宝文具' },
  { id: 3, code: 'SP003', name: '王小' },
  { id: 4, code: 'K001', name: '可口可乐' },
  { id: 5, code: 'K002', name: '百事可乐' },
];

function mount(opts: Partial<RemoteSearchSelectComponent> = {}): ComponentFixture<RemoteSearchSelectComponent> {
  TestBed.configureTestingModule({
    imports: [RemoteSearchSelectComponent, FormsModule],
    providers: [provideZonelessChangeDetection()],
  });
  const fixture = TestBed.createComponent(RemoteSearchSelectComponent);
  // Use setInput so Angular's input binding path runs (triggers ngOnChanges)
  fixture.componentRef.setInput('options', PRODUCTS);
  for (const [k, v] of Object.entries(opts)) {
    fixture.componentRef.setInput(k, v);
  }
  fixture.detectChanges();
  return fixture;
}

describe('RemoteSearchSelectComponent', () => {
  beforeEach(() => {
    TestBed.resetTestingModule();
  });

  describe('with enablePinyin=true', () => {
    const ci = (fx: ComponentFixture<RemoteSearchSelectComponent>) => fx.componentInstance as any;

    it('returns all options when search term is empty', () => {
      const fx = mount({ enablePinyin: true });
      expect(ci(fx).nzOptions.length).toBe(5);
      expect(ci(fx).nzOptions.map((o: any) => o.value)).toEqual([1, 2, 3, 4, 5]);
    });

    it('formats default label as "code name"', () => {
      const fx = mount({ enablePinyin: true });
      const labels = ci(fx).nzOptions.map((o: any) => o.label);
      expect(labels).toContain('SP001 王宝');
    });

    it('uses custom formatter when provided', () => {
      const fx = mount({
        enablePinyin: true,
        formatter: (o: RemoteSearchItem) => `[${o.code}] ${o.name}${o.spec ? ' / ' + o.spec : ''}`,
      });
      const labels = ci(fx).nzOptions.map((o: any) => o.label);
      expect(labels).toContain('[SP001] 王宝');
    });

    it('filters by code substring', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onSearch('SP00');
      const opts = ci(fx).nzOptions;
      expect(opts.length).toBe(3);
      expect(opts.map((o: any) => o.value).sort()).toEqual([1, 2, 3]);
    });

    it('filters by pinyin initials "wb"', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onSearch('wb');
      const ids = ci(fx).nzOptions.map((o: any) => o.value);
      expect(ids).toContain(1);
      expect(ids).toContain(2);
      expect(ids).not.toContain(4);
      expect(ids).not.toContain(5);
    });

    it('filters by Chinese name "王宝"', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onSearch('王宝');
      const ids = ci(fx).nzOptions.map((o: any) => o.value);
      expect(ids).toContain(1);
      expect(ids).toContain(2);
    });

    it('returns empty when nothing matches', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onSearch('zzzzzz');
      expect(ci(fx).nzOptions.length).toBe(0);
    });

    it('onPick updates innerValue and emits valueChange', () => {
      const fx = mount({ enablePinyin: true });
      let picked: RemoteSearchItem | null = '__init' as any;
      fx.componentInstance.valueChange.subscribe((v) => (picked = v));
      // 在生产环境 [(ngModel)] 会在 ngModelChange 时自动写 innerValue；测试里手动模拟
      ci(fx).innerValue = 2;
      ci(fx).onPick(2);
      expect(ci(fx).innerValue).toBe(2);
      expect(picked).toEqual({ id: 2, code: 'SP002', name: '王宝文具' });
    });

    it('onPick skips the -1 placeholder', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onPick(-1);
      // 不写 innerValue（[(ngModel)] 也不写，因为 onPick 直接 return）
      expect(ci(fx).innerValue).toBeNull();
    });
  });

  describe('with enablePinyin=false (warehouse)', () => {
    const ci = (fx: ComponentFixture<RemoteSearchSelectComponent>) => fx.componentInstance as any;

    it('still filters by code and name', () => {
      const fx = mount({ enablePinyin: false });
      ci(fx).onSearch('K00');
      const ids = ci(fx).nzOptions.map((o: any) => o.value);
      expect(ids).toContain(4);
      expect(ids).toContain(5);
    });

    it('does not match by pinyin (initials)', () => {
      const fx = mount({ enablePinyin: false });
      ci(fx).onSearch('wb');
      expect(ci(fx).nzOptions.length).toBe(0);
    });
  });

  describe('reacts to options input change', () => {
    const ci = (fx: ComponentFixture<RemoteSearchSelectComponent>) => fx.componentInstance as any;

    it('recomputes when options are replaced', () => {
      const fx = mount({ enablePinyin: true });
      ci(fx).onSearch('SP00');
      expect(ci(fx).nzOptions.length).toBe(3);
      fx.componentRef.setInput('options', [{ id: 99, code: 'NEW', name: '新品' }]);
      fx.detectChanges();
      expect(ci(fx).nzOptions.length).toBe(0);
    });
  });
});