import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { NzMessageService } from 'ng-zorro-antd/message';
import { Auth } from '../auth';

/**
 * 统一错误处理：把后端业务错误 → 友好提示；401 → 跳登录页
 */
export const errorInterceptor: HttpInterceptorFn = (req, next) => {
  const msg = inject(NzMessageService);
  const auth = inject(Auth);
  const router = inject(Router);

  return next(req).pipe(
    catchError((err: HttpErrorResponse) => {
      if (err.status === 401) {
        auth.logout();
        void router.navigateByUrl('/login');
        return throwError(() => new Error('登录已过期'));
      }
      let detail = '请求失败';
      if (err.error && typeof err.error === 'object' && 'message' in err.error) {
        detail = (err.error as { message?: string }).message ?? detail;
      } else if (err.message) {
        detail = err.message;
      }
      msg.error(detail);
      return throwError(() => new Error(detail));
    }),
  );
};
