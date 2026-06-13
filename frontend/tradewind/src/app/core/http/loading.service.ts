import { Injectable, signal } from '@angular/core';

/**
 * 全局 loading 计数器。每个 HTTP 请求开始 +1、结束 -1；
 * 计数 > 0 时显示全局 NzSpin。
 */
@Injectable({ providedIn: 'root' })
export class LoadingService {
  private readonly _count = signal(0);
  readonly count = this._count.asReadonly();
  readonly isLoading = signal(false);

  begin(): void {
    const n = this._count() + 1;
    this._count.set(n);
    this.isLoading.set(true);
  }

  end(): void {
    const n = Math.max(0, this._count() - 1);
    this._count.set(n);
    if (n === 0) this.isLoading.set(false);
  }
}
