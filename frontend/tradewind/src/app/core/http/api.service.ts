import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

interface Envelope<T> {
  code: number;
  message: string;
  data?: T;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
}

export interface PageData<T> {
  items: T[];
  total: number;
  page: number;
  size: number;
}

/**
 * 统一 HTTP 客户端。所有 API 调用都走这里。
 * base URL：'/api/v1'（开发时通过 Angular dev server 代理到后端 :8080）
 * 后端统一返回 { code, message, data } 包装，这里在出口处解包 data，
 * 让所有调用方拿到的是真实业务对象。
 */
@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);
  private readonly base = '/api/v1';

  get<T>(path: string, params?: Record<string, unknown>): Observable<T> {
    return this.http
      .get<Envelope<T> | T>(`${this.base}/${path}`, { params: this.toParams(params) })
      .pipe(map((r) => this.unwrap(r)));
  }

  post<T>(path: string, body: unknown): Observable<T> {
    return this.http
      .post<Envelope<T> | T>(`${this.base}/${path}`, body)
      .pipe(map((r) => this.unwrap(r)));
  }

  put<T>(path: string, body: unknown): Observable<T> {
    return this.http
      .put<Envelope<T> | T>(`${this.base}/${path}`, body)
      .pipe(map((r) => this.unwrap(r)));
  }

  delete<T>(path: string): Observable<T> {
    return this.http
      .delete<Envelope<T> | T>(`${this.base}/${path}`)
      .pipe(map((r) => this.unwrap(r)));
  }

  /**
   * 解包后端的 { code, message, data } 包装。
   * 如果已经是业务对象（登录等少数接口可能直接返回），原样返回。
   */
  private unwrap<T>(r: Envelope<T> | T): T {
    if (r && typeof r === 'object' && 'data' in r && 'code' in r) {
      return (r as Envelope<T>).data as T;
    }
    return r as T;
  }

  private toParams(params?: Record<string, unknown>): HttpParams {
    let p = new HttpParams();
    if (!params) return p;
    for (const [k, v] of Object.entries(params)) {
      if (v === undefined || v === null || v === '') continue;
      p = p.set(k, String(v));
    }
    return p;
  }
}
