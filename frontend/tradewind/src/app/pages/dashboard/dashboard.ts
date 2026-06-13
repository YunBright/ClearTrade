import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { CommonModule, DecimalPipe } from '@angular/common';
import { Router } from '@angular/router';
import { NzCardModule } from 'ng-zorro-antd/card';
import { NzIconModule } from 'ng-zorro-antd/icon';
import { NzStatisticModule } from 'ng-zorro-antd/statistic';
import { NzGridModule } from 'ng-zorro-antd/grid';
import { Auth } from '../../core/auth';
import { ApiService } from '../../core/http/api.service';
import { catchError, of } from 'rxjs';

interface DashboardSummary {
  today_sales: number;
  today_purchases: number;
  total_ar: number;
  total_ap: number;
  low_stock_products: number;
  open_docs: number;
}

@Component({
  selector: 'app-dashboard',
  imports: [
    CommonModule,
    DecimalPipe,
    NzCardModule,
    NzIconModule,
    NzStatisticModule,
    NzGridModule,
  ],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Dashboard {
  private readonly auth = inject(Auth);
  private readonly api = inject(ApiService);
  private readonly router = inject(Router);

  protected readonly user = this.auth.user;
  protected readonly summary = signal<DashboardSummary | null>(null);

  constructor() {
    this.api.get<DashboardSummary>('dashboard/summary').pipe(
      catchError(() => of(null)),
    ).subscribe((s) => this.summary.set(s));
  }

  protected logout(): void {
    this.auth.logout();
    void this.router.navigateByUrl('/login');
  }
}
