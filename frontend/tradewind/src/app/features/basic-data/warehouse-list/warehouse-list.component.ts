import { ChangeDetectionStrategy, Component } from '@angular/core';
import { EntityCrudComponent } from '../../shared/entity-crud.component';
import { WAREHOUSE_CONFIG } from '../entity-configs';

@Component({
  selector: 'app-warehouse-list',
  imports: [EntityCrudComponent],
  template: '<app-entity-crud [config]="config" />',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class WarehouseListComponent {
  protected readonly config = WAREHOUSE_CONFIG;
}
