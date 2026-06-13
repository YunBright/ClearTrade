import { ChangeDetectionStrategy, Component, ViewChild } from '@angular/core';
import { EntityCrudComponent, RowAction } from '../../shared/entity-crud.component';
import { PRODUCT_CONFIG } from '../entity-configs';
import { ProductUnitsModalComponent } from './product-units-modal.component';

@Component({
  selector: 'app-product-list',
  imports: [EntityCrudComponent, ProductUnitsModalComponent],
  template: `
    <app-entity-crud [config]="config" [extraRowActions]="rowActions" />
    <app-product-units-modal #unitsModal />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProductListComponent {
  protected readonly config = PRODUCT_CONFIG;
  @ViewChild('unitsModal') private unitsModal?: ProductUnitsModalComponent;

  /**
   * 给 EntityCrudComponent 加一个“多单位”行操作。
   * 用箭头函数保持 `this` 绑定;同一 row 引用每次都返回新数组,但内部 `track act.label`
   * 让 @for 复用 DOM,不会重渲。
   */
  protected readonly rowActions = (row: Record<string, unknown>): RowAction[] => [
    {
      label: '多单位',
      onClick: () => this.unitsModal?.open(row),
    },
  ];
}
