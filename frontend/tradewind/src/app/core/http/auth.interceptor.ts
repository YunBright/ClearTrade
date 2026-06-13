import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Auth } from '../auth';

/**
 * 自动注入 Authorization: Bearer <token> 头（登录请求除外）
 */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(Auth);
  const isAuthFree = req.url.includes('/auth/login') || req.url.includes('/auth/logout');
  const token = auth.token();
  if (isAuthFree || !token) {
    return next(req);
  }
  const cloned = req.clone({
    setHeaders: { Authorization: `Bearer ${token}` },
  });
  return next(cloned);
};
