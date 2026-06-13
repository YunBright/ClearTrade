import { Injectable, computed, inject, signal } from '@angular/core';
import { Router } from '@angular/router';
import { Observable, throwError } from 'rxjs';
import { catchError, map, tap } from 'rxjs/operators';
import { ApiService } from './http/api.service';

export interface LoginCredentials {
  readonly username: string;
  readonly password: string;
  readonly remember: boolean;
}

export interface AuthUser {
  readonly id: number;
  readonly username: string;
  readonly name: string;
  readonly role: string;
  readonly token: string;
}

interface LoginApiResponse {
  token: string;
  expires_at: string;
  user_id: number;
  username: string;
  role: string;
  name: string;
}

const STORAGE_KEY = 'cleartrade.auth.user';

/**
 * Authentication service. 真实接后端 /api/v1/auth/login。
 * 保留原 signal/computed/localStorage 模式，所有现有调用方无需改动。
 */
@Injectable({ providedIn: 'root' })
export class Auth {
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);

  private readonly _user = signal<AuthUser | null>(this.restoreSession());

  readonly user = this._user.asReadonly();
  readonly isAuthenticated = computed(() => this._user() !== null);
  readonly token = computed(() => this._user()?.token ?? null);

  login(credentials: LoginCredentials): Observable<AuthUser> {
    if (!credentials.username.trim() || !credentials.password) {
      return throwError(() => new Error('请输入用户名和密码'));
    }
    return this.api.post<LoginApiResponse>('auth/login', {
      username: credentials.username,
      password: credentials.password,
    }).pipe(
      map((r) => ({
        id: r.user_id,
        username: r.username,
        name: r.name,
        role: r.role,
        token: r.token,
      }) as AuthUser),
      catchError((err: Error) => throwError(() => err)),
    );
  }

  setSession(user: AuthUser, remember: boolean): void {
    this._user.set(user);
    try {
      if (remember) {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(user));
      } else {
        sessionStorage.setItem(STORAGE_KEY, JSON.stringify(user));
        localStorage.removeItem(STORAGE_KEY);
      }
    } catch {
      // 忽略存储失败（隐私模式）
    }
  }

  logout(): void {
    this._user.set(null);
    try {
      localStorage.removeItem(STORAGE_KEY);
      sessionStorage.removeItem(STORAGE_KEY);
    } catch {
      // ignore
    }
    void this.router.navigateByUrl('/login');
  }

  private restoreSession(): AuthUser | null {
    try {
      const raw = localStorage.getItem(STORAGE_KEY) ?? sessionStorage.getItem(STORAGE_KEY);
      return raw ? (JSON.parse(raw) as AuthUser) : null;
    } catch {
      return null;
    }
  }
}
